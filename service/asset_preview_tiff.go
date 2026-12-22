package service

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

func hasTIFFSignature(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var magic [4]byte
	if _, err = io.ReadFull(f, magic[:]); err != nil {
		return false
	}
	switch string(magic[:]) {
	case "II*\x00", "MM\x00*", "II+\x00", "MM\x00+":
		return true
	}
	return false
}

// Inspect the first image directory. ImageMagick can return a successful but
// horizontally shifted image when a separated TIFF has extra print channels.
func tiffPrintBands(r io.ReaderAt) (int, error) {
	var head [16]byte
	if _, err := r.ReadAt(head[:], 0); err != nil {
		return 0, err
	}
	var order binary.ByteOrder
	switch string(head[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0, fmt.Errorf("invalid TIFF byte order")
	}
	offset := uint64(order.Uint32(head[4:8]))
	countBytes, entryBytes, valueAt := 2, 12, 8
	switch order.Uint16(head[2:4]) {
	case 42:
	case 43:
		if order.Uint16(head[4:6]) != 8 || order.Uint16(head[6:8]) != 0 {
			return 0, fmt.Errorf("invalid BigTIFF header")
		}
		offset = order.Uint64(head[8:])
		countBytes, entryBytes, valueAt = 8, 20, 12
	default:
		return 0, fmt.Errorf("invalid TIFF header")
	}
	if offset > 1<<50 {
		return 0, fmt.Errorf("invalid TIFF directory offset")
	}
	if _, err := r.ReadAt(head[:countBytes], int64(offset)); err != nil {
		return 0, err
	}
	count := uint64(order.Uint16(head[:2]))
	if countBytes == 8 {
		count = order.Uint64(head[:8])
	}
	if count > 65535 {
		return 0, fmt.Errorf("unsupported TIFF directory length")
	}
	entries := make([]byte, int(count)*entryBytes)
	if _, err := r.ReadAt(entries, int64(offset)+int64(countBytes)); err != nil {
		return 0, err
	}
	var width, height uint64
	var bits uint16 = 1
	var photo, samples uint16
	ink := uint16(1)
	var extras []byte
	for len(entries) > 0 {
		e := entries[:entryBytes]
		entries = entries[entryBytes:]
		tag := order.Uint16(e)
		if tag != 256 && tag != 257 && tag != 258 && tag != 262 && tag != 277 && tag != 332 && tag != 338 {
			continue
		}
		n := uint64(order.Uint32(e[4:]))
		if countBytes == 8 {
			n = order.Uint64(e[4:])
		}
		if tag == 256 || tag == 257 {
			var dim uint64
			switch order.Uint16(e[2:]) {
			case 3:
				dim = uint64(order.Uint16(e[valueAt:]))
			case 4:
				dim = uint64(order.Uint32(e[valueAt:]))
			case 16:
				if countBytes == 8 {
					dim = order.Uint64(e[valueAt:])
				}
			}
			if tag == 256 {
				width = dim
			} else {
				height = dim
			}
			continue
		}
		if order.Uint16(e[2:]) != 3 || n == 0 || n > 65535 || (tag != 338 && tag != 258 && n != 1) {
			return 0, fmt.Errorf("invalid TIFF channel tag %d", tag)
		}
		v := e[valueAt:]
		if n*2 > uint64(len(v)) {
			pos := uint64(order.Uint32(v))
			if countBytes == 8 {
				pos = order.Uint64(v)
			}
			if pos > 1<<50 {
				return 0, fmt.Errorf("invalid TIFF channel offset")
			}
			v = make([]byte, 2*n)
			if _, err := r.ReadAt(v, int64(pos)); err != nil {
				return 0, err
			}
		}
		switch tag {
		case 258:
			bits = order.Uint16(v)
		case 262:
			photo = order.Uint16(v)
		case 277:
			samples = order.Uint16(v)
		case 332:
			ink = order.Uint16(v)
		case 338:
			extras = v[:2*n]
		}
	}
	if photo != 5 {
		return 0, nil
	}
	if ink != 1 || samples < 4 {
		return 0, fmt.Errorf("unsupported separated TIFF ink set")
	}
	if samples == 4 {
		return 0, nil
	}
	if len(extras) != 2*(int(samples)-4) {
		return 0, fmt.Errorf("unsupported TIFF with unlabelled extra channels")
	}
	bands := 4
	for i := 0; i < len(extras); i += 2 {
		switch order.Uint16(extras[i:]) {
		case 0: // unspecified print channel
		case 1, 2:
			if i != 0 {
				return 0, fmt.Errorf("unsupported TIFF alpha channel position")
			}
			bands = 5
		default:
			return 0, fmt.Errorf("unsupported TIFF extra channel type")
		}
	}
	// libvips materializes the selected bands once in its bounded workspace.
	bytesPerPixel := uint64(bands) * ((uint64(bits) + 7) / 8)
	if width == 0 || height == 0 || bytesPerPixel == 0 || width > (8<<30)/bytesPerPixel/height {
		return 0, fmt.Errorf("TIFF preview_exceeds_limit")
	}
	return bands, nil
}

func prepareTIFFPreview(ctx context.Context, source string, spec AssetPreviewRenderSpec) (string, func(), error) {
	f, err := os.Open(source)
	if err != nil {
		return "", nil, err
	}
	bands, err := tiffPrintBands(f)
	f.Close()
	if err != nil {
		return "", nil, err
	}
	if bands == 0 {
		return source + "[0]", func() {}, nil
	}
	dir, err := os.MkdirTemp("", "asset-preview-tiff-*")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	ctx, cancel := context.WithTimeout(ctx, 600*time.Second)
	defer cancel()
	// Keep C,M,Y,K and the declared opacity band, when present. Resize and
	// colour-manage only after removing spot channels. Use only the first page.
	normalized := filepath.Join(dir, "print.v")
	out := filepath.Join(dir, "preview.png")
	steps := [][]string{
		{"extract_band", source + "[page=0,n=1,fail-on=error]", normalized, "0", "--n", strconv.Itoa(bands)},
		{"thumbnail", normalized, out, strconv.Itoa(spec.MaxWidth), "--height", strconv.Itoa(spec.MaxHeight), "--size", "down", "--export-profile", "srgb"},
	}
	for _, args := range steps {
		cmd := exec.CommandContext(ctx, "vips", args...)
		cmd.Env = append(os.Environ(), "VIPS_CONCURRENCY=1")
		if msg, err := cmd.CombinedOutput(); err != nil {
			cleanup()
			return "", nil, fmt.Errorf("TIFF print preview: %w: %.600s", err, msg)
		}
	}
	return out, cleanup, nil
}
