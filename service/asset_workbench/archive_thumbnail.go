package assetworkbench

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"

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
func (s *ArchiveEntryStream) PrepareThumbnail() error {
	if s.FileSize <= 4096 || s.FileSize > archiveThumbMaxBytes || (s.MimeType != "image/jpeg" && s.MimeType != "image/png") {
		return nil
	}
	_, err := s.resizeArchiveImage(archiveThumbMaxPixels)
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
	return s.resizeArchiveImage(archiveLargeJPEGMaxPixels)
}

func (s *ArchiveEntryStream) resizeArchiveImage(maxPixels int) (bool, error) {
	raw, err := io.ReadAll(io.LimitReader(s.Body, s.FileSize+1))
	if err != nil {
		return false, err
	}
	if int64(len(raw)) != s.FileSize {
		return false, errors.New("archive member size mismatch")
	}
	_ = s.Body.Close()
	s.Body = io.NopCloser(bytes.NewReader(raw))
	var config image.Config
	if s.MimeType == "image/jpeg" {
		config, err = jpeg.DecodeConfig(bytes.NewReader(raw))
	} else {
		config, err = png.DecodeConfig(bytes.NewReader(raw))
	}
	if err != nil || config.Height <= 0 || config.Width <= 0 ||
		max(config.Width, config.Height) > 16384 || config.Width > maxPixels/config.Height || (s.FileSize <= archiveThumbMaxBytes && max(config.Width, config.Height) <= archiveThumbEdge) {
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
		s.FileSize = int64(out.Len())
		s.Body = io.NopCloser(bytes.NewReader(out.Bytes()))
		return true, nil
	}
	return false, nil
}
