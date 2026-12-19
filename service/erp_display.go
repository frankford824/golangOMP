package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"
)

// Only the two signed ERP image handlers use this cache. Nothing here changes
// the storage reference, original download URLs, or the production manifest.
type ERPDisplayImages struct {
	store   erpDisplayStore
	render  func(context.Context, io.Reader, int) ([]byte, error)
	jobs    singleflight.Group
	queue   chan struct{}
	workers chan struct{}
}

type erpDisplayStore interface {
	StatObject(context.Context, string) (*OSSObjectInfo, bool, error)
	HeadObject(context.Context, string) (bool, error)
	OpenObject(context.Context, string) (io.ReadCloser, error)
	UploadDerivedPreviewObject(context.Context, string, string, []byte) error
}

func NewERPDisplayImages(store *OSSDirectService) *ERPDisplayImages {
	if store == nil || !store.Enabled() {
		return nil
	}
	return &ERPDisplayImages{store: store, render: renderERPDisplay, queue: make(chan struct{}, 32), workers: make(chan struct{}, 2)}
}

const erpDisplayMaxSource = 256 << 20

// Keep generating after the first browser has timed out, within a bounded
// queue. Singleflight coalesces a whole ERP order list requesting one SKU.
func (d *ERPDisplayImages) Resolve(ctx context.Context, key string, small bool) (string, error) {
	edge := 1200
	if small {
		edge = 480
	}
	job := d.jobs.DoChan(strconv.Itoa(edge)+":"+key, func() (any, error) {
		select {
		case d.queue <- struct{}{}:
			defer func() { <-d.queue }()
		default:
			return "", errors.New("ERP display queue full")
		}
		work, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		return d.build(work, key, edge)
	})
	wait, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	select {
	case r := <-job:
		if r.Err != nil {
			return "", r.Err
		}
		return r.Val.(string), nil
	case <-wait.Done():
		return "", wait.Err()
	}
}

func (d *ERPDisplayImages) build(ctx context.Context, key string, edge int) (string, error) {
	meta, found, err := d.store.StatObject(ctx, key)
	if err != nil || !found || meta == nil || meta.ETag == "" || meta.ContentLength <= 0 || meta.ContentLength > erpDisplayMaxSource {
		return "", errors.New("ERP display source unavailable or out of bounds")
	}
	if (meta.ContentLength <= 48<<10 && meta.ContentType == "image/jpeg") || meta.ContentType == "image/gif" {
		return key, nil
	}
	// A repaired object at an existing key must invalidate its old rendition.
	digest := sha256.Sum256([]byte(key + "\x00" + meta.ETag))
	dst := fmt.Sprintf("erp-product-images/display/v1/%d/%x.jpg", edge, digest)
	if exists, err := d.store.HeadObject(ctx, dst); err != nil {
		return "", errors.New("ERP display lookup failed")
	} else if exists {
		return dst, nil
	}
	select {
	case d.workers <- struct{}{}:
		defer func() { <-d.workers }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	src, err := d.store.OpenObject(ctx, key)
	if err != nil {
		return "", errors.New("ERP display source read failed")
	}
	defer src.Close()
	content, err := d.render(ctx, src, edge)
	if err != nil {
		return "", err
	}

	current, ok, err := d.store.StatObject(ctx, key)
	if err != nil || !ok || current == nil || current.ETag != meta.ETag {
		return "", errors.New("ERP display source changed")
	}
	if err := d.store.UploadDerivedPreviewObject(ctx, dst, "image/jpeg", content); err != nil {
		return "", errors.New("ERP display upload failed")
	}
	return dst, nil
}

// libvips shrinks JPEG during decode, including large print files beyond
// OSS IMG limits. Use a private temp directory, no user-controlled filenames.
func renderERPDisplay(ctx context.Context, src io.Reader, edge int) ([]byte, error) {
	dir, err := os.MkdirTemp("", "erp-display-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in := filepath.Join(dir, "input")
	out := filepath.Join(dir, "display.jpg")
	f, err := os.Create(in)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	n, err := io.Copy(f, io.LimitReader(src, erpDisplayMaxSource+1))
	if err != nil || n > erpDisplayMaxSource {
		return nil, errors.New("ERP display source size invalid")
	}
	var header [12]byte
	if _, err := f.ReadAt(header[:], 0); err != nil || !erpImageHeader(header[:]) {
		return nil, errors.New("invalid ERP display header")
	}
	cfg, format, err := image.DecodeConfig(io.NewSectionReader(f, 0, n))
	maxPixels := int64(100_000_000)
	// libvips can shrink JPEG at load time. PNG/WebP lack the same
	// guarantee, so keep a separate lower ceiling for these inputs.
	if format == "jpeg" {
		maxPixels = 1_500_000_000
	}
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width) > maxPixels/int64(cfg.Height) ||
		(format != "jpeg" && format != "png" && format != "webp") {
		return nil, errors.New("unsupported ERP display input")
	}
	size := strconv.Itoa(edge)
	cmd := exec.CommandContext(ctx, "vips", "thumbnail", in, out+"[Q=80,strip,optimize_coding,background=255]", size, "--height", size, "--size", "down", "--export-profile", "srgb", "--vips-concurrency=1")
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ERP display thumbnail: %w", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return nil, err
	}
	thumb, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || thumb.Width > edge || thumb.Height > edge {
		return nil, errors.New("ERP display output invalid")
	}
	return data, nil
}

// The derivative is private and immutable. Keep the usual short-lived
// signature but let the browser reuse its bytes via the object's cache policy.
func (s *OSSDirectService) PresignERPDisplayURL(key string) *OSSDirectDownloadInfo {
	if !strings.HasPrefix(key, "erp-product-images/display/v1/") {
		return nil
	}
	return s.presignGetURLWithQuery(key, map[string]string{"response-content-disposition": "inline"}, true)
}
