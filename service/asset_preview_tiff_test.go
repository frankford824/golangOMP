package service

import (
	"bytes"
	"context"
	_ "golang.org/x/image/webp"
	"image"
	"os"
	"testing"
)

func TestPrintTIFFExtraSamples(t *testing.T) {
	f, err := os.Open("testdata/cmyk-extra-7.tif")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	bands, err := tiffPrintBands(f)
	if err != nil || bands != 5 {
		t.Fatalf("bands=%d err=%v", bands, err)
	}
	if _, err := tiffPrintBands(bytes.NewReader([]byte("II*"))); err == nil {
		t.Fatal("expected truncated header error")
	}
}
func TestRealPrintTIFFChannelAlignment(t *testing.T) {
	if os.Getenv("ASSET_MEDIA_REAL_RENDER_TEST") != "1" {
		t.Skip("requires media worker tools")
	}
	for _, width := range []int{40, 1600} {
		b, err := NewExternalAssetPreviewRenderer().Render(context.Background(), "testdata/cmyk-extra-7.tif", AssetPreviewSourceMeta{Filename: "print.tif"}, AssetPreviewRenderSpec{MaxWidth: width, MaxHeight: width})
		if err != nil {
			t.Fatal(err)
		}
		im, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		size := im.Bounds().Size()
		if size.X != min(width, 80) {
			t.Fatal(size)
		}
		r, g, bl, a := im.At(size.X/4, size.Y/2).RGBA()
		if r < 40000 || g > 30000 || bl > 30000 || a < 60000 {
			t.Fatalf("expected red region, got %d %d %d %d", r, g, bl, a)
		}
		r, g, bl, a = im.At(size.X*3/4, size.Y/2).RGBA()
		if min(r, g, bl, a) < 55000 {
			t.Fatalf("expected white region, got %d %d %d %d", r, g, bl, a)
		}
	}
}
