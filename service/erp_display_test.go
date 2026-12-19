package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type displayFixture struct {
	tag    string
	stored map[string]string
}

func (f *displayFixture) StatObject(context.Context, string) (*OSSObjectInfo, bool, error) {
	return &OSSObjectInfo{ETag: f.tag, ContentLength: 105 << 20, ContentType: "image/jpeg"}, true, nil
}
func (f *displayFixture) HeadObject(_ context.Context, key string) (bool, error) {
	_, found := f.stored[key]
	return found, nil
}
func (f *displayFixture) OpenObject(_ context.Context, key string) (io.ReadCloser, error) {
	if key != "tasks/production.jpg" {
		return nil, errors.New("wrong source")
	}
	return io.NopCloser(strings.NewReader("original")), nil
}
func (f *displayFixture) UploadDerivedPreviewObject(_ context.Context, k, m string, b []byte) error {
	if !strings.HasPrefix(k, "erp-product-images/display/v1/") || m != "image/jpeg" {
		return errors.New("unexpected write")
	}
	f.stored[k] = string(b)
	return nil
}
func TestERPDisplayIsolatedCache(t *testing.T) {
	const source = "tasks/production.jpg"
	oss := erpSetMockStore(nil)
	d := NewERPDisplayImages(oss)
	f := &displayFixture{tag: "one", stored: map[string]string{}}
	d.store = f
	var calls atomic.Int32
	d.render = func(ctx context.Context, r io.Reader, n int) ([]byte, error) {
		calls.Add(1)
		time.Sleep(time.Millisecond * 10)
		return []byte(fmt.Sprint(n)), nil
	}
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := d.Resolve(ctx, source, false); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	large, err := d.Resolve(ctx, source, false)
	if err != nil || calls.Load() != 1 || f.stored[large] != "1200" {
		t.Fatalf("large=%q, calls=%d, err=%v", large, calls.Load(), err)
	}
	small, err := d.Resolve(ctx, source, true)
	if err != nil || f.stored[small] != "480" || small == large {
		t.Fatal("small cache collision")
	}
	f.tag = "two"
	replaced, err := d.Resolve(ctx, source, false)
	if err != nil || replaced == large || len(f.stored) != 3 {
		t.Fatal("stale rendition")
	}
	f.tag = "three"
	d.render = func(context.Context, io.Reader, int) ([]byte, error) { f.tag = "changed"; return []byte("stale"), nil }
	if _, err := d.Resolve(ctx, source, false); err == nil || len(f.stored) != 3 {
		t.Fatal("published raced source")
	}
	original, _ := url.Parse(oss.PresignDownloadURL(source).DownloadURL)
	display, _ := url.Parse(oss.PresignERPDisplayURL(large).DownloadURL)
	if original.Path != "/"+source || original.Query().Get("response-content-disposition") != "attachment" || display.Path != "/"+large || display.Query().Get("response-content-disposition") != "inline" || oss.PresignERPDisplayURL(source) != nil {
		t.Fatal("display and production signing crossed")
	}
}

func TestERPDisplayPairAndReadback(t *testing.T) {
	signer := NewERPImageProxySigner(ERPImageProxyConfig{PublicBaseURL: "https://image.test", SigningSecret: "test"})
	original := *signer.BuildLegacyImageURL(3, "tasks/a.jpg")
	pair := signer.displayPair(original)
	if pair.PicBig != original || pair.Pic == original || !strings.Contains(pair.Pic, "size=small") || signer.displayPair(pair.Pic) != pair || erpImageSlotMatches(pair.Pic, pair.PicBig) {
		t.Fatal("image slots collapsed")
	}
	q, _ := url.Parse(pair.Pic)
	if !signer.VerifyLegacyImage(3, "tasks/a.jpg", q.Query().Get("exp"), q.Query().Get("sig")) {
		t.Fatal("signed URL no longer valid")
	}
	external := "https://other.test/i?sig=x&exp=1"
	if signer.displayPair(external).Pic != external {
		t.Fatal("external URL changed")
	}
}

func TestERPDisplayRenderInvalid(t *testing.T) {
	if _, err := renderERPDisplay(context.Background(), strings.NewReader("invalid"), 480); err == nil {
		t.Fatal("invalid input accepted")
	}
}

func TestERPDisplayRealVips(t *testing.T) {
	if _, err := exec.LookPath("vips"); err != nil {
		t.Skip("requires vips")
	}
	var data bytes.Buffer
	if err := jpeg.Encode(&data, image.NewRGBA(image.Rect(0, 0, 2400, 1200)), nil); err != nil {
		t.Fatal(err)
	}
	for _, edge := range []int{480, 1200} {
		out, err := renderERPDisplay(context.Background(), bytes.NewReader(data.Bytes()), edge)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(out))
		if err != nil || cfg.Width != edge || cfg.Height != edge/2 {
			t.Fatal(cfg, err)
		}
	}
}
