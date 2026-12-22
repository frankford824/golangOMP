package assetworkbench

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os/exec"
	"time"

	"github.com/disintegration/imaging"
)

const (
	archiveThumbEdge          = 320
	archiveThumbMaxBytes      = 2 << 20
	archiveThumbMaxPixels     = 8_000_000
	archiveLargeJPEGMaxBytes  = 48 << 20
	archiveLargeJPEGMaxPixels = 40_000_000
)

// PrepareThumbnail selects a smaller representation for directory tiles. The
// archive reader's concurrency slot remains held while decoding untrusted input.
func (s *ArchiveEntryStream) PrepareThumbnail(ctx context.Context) error {
	if s.FileSize <= 4096 || s.FileSize > archiveThumbMaxBytes || (s.MimeType != "image/jpeg" && s.MimeType != "image/png") {
		return nil
	}
	_, err := s.resizeArchiveImage(ctx, archiveThumbMaxPixels)
	return err
}

// Only one large raster is decoded at a time across archive browsers.
var largeArchiveJPEGSlot = make(chan struct{}, 1)

func (s *ArchiveEntryStream) PrepareLargeJPEGThumbnail(ctx context.Context) (bool, error) {
	if s.MimeType != "image/jpeg" || s.FileSize <= archiveThumbMaxBytes || s.FileSize > archiveLargeJPEGMaxBytes {
		return false, nil
	}
	select {
	case largeArchiveJPEGSlot <- struct{}{}:
		defer func() { <-largeArchiveJPEGSlot }()
	case <-ctx.Done():
		return false, ctx.Err()
	}
	if s.cache != nil {
		s.cache.indexMu.Lock()
		tile := s.cache.jpegTiles[s.memberPath]
		s.cache.indexMu.Unlock()
		if tile != nil {
			s.replaceImage(tile)
			return true, nil
		}
	}
	return s.resizeArchiveImage(ctx, archiveLargeJPEGMaxPixels)
}

// PrepareDisplayJPEG keeps the original for ordinary JPEGs and produces a
// screen-sized rendition for rasters too large to reliably decode in browsers.
func (s *ArchiveEntryStream) PrepareDisplayJPEG(ctx context.Context) (bool, error) {
	if s.MimeType != "image/jpeg" || s.FileSize <= 0 || s.FileSize > archiveLargeJPEGMaxBytes {
		return false, nil
	}
	select {
	case largeArchiveJPEGSlot <- struct{}{}:
		defer func() { <-largeArchiveJPEGSlot }()
	case <-ctx.Done():
		return false, ctx.Err()
	}
	raw, err := s.bufferImage()
	if err != nil {
		return false, err
	}
	config, err := jpeg.DecodeConfig(bytes.NewReader(raw))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return false, nil
	}
	if max(config.Width, config.Height) <= 16384 && config.Width <= archiveLargeJPEGMaxPixels/config.Height {
		return true, nil
	}
	return s.scaleJPEG(ctx, raw, config, 2560)
}

func (s *ArchiveEntryStream) bufferImage() ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(s.Body, s.FileSize+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) != s.FileSize {
		return nil, errors.New("archive member size mismatch")
	}
	_ = s.Body.Close()
	s.Body = io.NopCloser(bytes.NewReader(raw))
	return raw, nil
}

func (s *ArchiveEntryStream) scaleJPEG(ctx context.Context, raw []byte, config image.Config, edge int) (bool, error) {
	if config.Width > 256_000_000/config.Height {
		return false, nil
	}
	// libjpeg reduces during DCT decoding, before allocating the pixel canvas.
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	longest := max(config.Width, config.Height)
	geometry := fmt.Sprintf("%dx%d", max(1, edge*config.Width/longest), max(1, edge*config.Height/longest))
	cmd := exec.CommandContext(ctx, "convert", "-limit", "thread", "1", "-limit", "memory", "128MiB", "-limit", "map", "192MiB", "-limit", "disk", "0",
		"-define", "jpeg:size="+geometry, "jpeg:-[0]", "-auto-orient", "-thumbnail", fmt.Sprintf("%dx%d>", edge, edge), "-strip", "-quality", "82", "jpeg:-")
	cmd.Stdin = bytes.NewReader(raw)
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	if err != nil || len(out) == 0 {
		return false, nil
	}
	if edge == archiveThumbEdge {
		s.storeThumbnail(out)
	} else {
		s.replaceImage(out)
	}
	return true, nil
}

func (s *ArchiveEntryStream) resizeArchiveImage(ctx context.Context, maxPixels int) (bool, error) {
	raw, err := s.bufferImage()
	if err != nil {
		return false, err
	}
	var config image.Config
	if s.MimeType == "image/jpeg" {
		config, err = jpeg.DecodeConfig(bytes.NewReader(raw))
	} else {
		config, err = png.DecodeConfig(bytes.NewReader(raw))
	}
	if err != nil || config.Height <= 0 || config.Width <= 0 {
		return false, nil
	}
	if max(config.Width, config.Height) > 16384 || config.Width > maxPixels/config.Height {
		if s.MimeType != "image/jpeg" {
			return false, nil
		}
		// libjpeg performs reduced DCT decoding before ImageMagick allocates
		// its pixel canvas. Never fully decode the oversized raster in Go.
		if s.FileSize <= archiveThumbMaxBytes {
			select {
			case largeArchiveJPEGSlot <- struct{}{}:
				defer func() { <-largeArchiveJPEGSlot }()
			case <-ctx.Done():
				return false, ctx.Err()
			}
		}
		return s.scaleJPEG(ctx, raw, config, archiveThumbEdge)
	}
	if s.FileSize <= archiveThumbMaxBytes && max(config.Width, config.Height) <= archiveThumbEdge {
		return false, nil
	}
	im, err := imaging.Decode(bytes.NewReader(raw), imaging.AutoOrientation(true))
	if err != nil {
		return false, nil
	}
	thumb := imaging.Fit(im, archiveThumbEdge, archiveThumbEdge, imaging.Box)
	var out bytes.Buffer
	if s.MimeType == "image/jpeg" {
		err = jpeg.Encode(&out, thumb, &jpeg.Options{Quality: 75})
	} else {
		err = png.Encode(&out, thumb)
	}
	if err == nil && out.Len() < len(raw) {
		s.storeThumbnail(out.Bytes())
		return true, nil
	}
	return false, nil
}

// Cache small renditions with the archive's existing TTL and ownership checks.
func (s *ArchiveEntryStream) storeThumbnail(tile []byte) {
	if s.cache != nil && s.MimeType == "image/jpeg" && s.FileSize > archiveThumbMaxBytes && len(tile) <= 128<<10 {
		s.cache.indexMu.Lock()
		if s.cache.jpegTiles == nil {
			s.cache.jpegTiles = make(map[string][]byte)
		}
		if len(s.cache.jpegTiles) < 32 {
			s.cache.jpegTiles[s.memberPath] = tile
		}
		s.cache.indexMu.Unlock()
	}
	s.replaceImage(tile)
}

func (s *ArchiveEntryStream) replaceImage(tile []byte) {
	_ = s.Body.Close()
	s.FileSize = int64(len(tile))
	s.Body = io.NopCloser(bytes.NewReader(tile))
}
