package assetworkbench

import (
	"bytes"
	"encoding/binary"
	"image/jpeg"
	"io"
)

// Some design TIFFs contain a separate JPEG. Inspect only the header region;
// a missing or distant preview must not trigger decoding the original raster.
func (s *ArchiveEntryStream) PrepareEmbeddedTIFFPreview() (bool, error) {
	if s.MimeType != "image/tiff" {
		return false, nil
	}
	header, err := io.ReadAll(io.LimitReader(s.Body, 2<<20))
	if err != nil {
		return false, err
	}
	img := tiffPreviewJPEG(header)
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(img))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > archiveThumbMaxPixels/cfg.Height {
		return false, nil
	}
	_ = s.Body.Close()
	s.Body = io.NopCloser(bytes.NewReader(img))
	s.FileSize = int64(len(img))
	s.MimeType = "image/jpeg"
	return true, nil
}

func tiffPreviewJPEG(data []byte) []byte {
	if len(data) < 8 {
		return nil
	}
	var order binary.ByteOrder
	switch string(data[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return nil
	}
	if order.Uint16(data[2:]) != 42 {
		return nil
	}
	offset := int64(order.Uint32(data[4:]))
	// Check the primary IFD and its first few alternate resolutions.
	for range 4 {
		if offset < 8 || offset+2 > int64(len(data)) {
			break
		}
		n := int64(order.Uint16(data[offset:]))
		end := offset + 2 + n*12
		if end+4 > int64(len(data)) {
			break
		}
		var start, length int64
		for pos := offset + 2; pos < end; pos += 12 {
			tag := order.Uint16(data[pos:])
			typ := order.Uint16(data[pos+2:])
			count := int64(order.Uint32(data[pos+4:]))
			val := int64(order.Uint32(data[pos+8:]))
			switch tag {
			case 513, 514:
				if typ == 4 && count == 1 {
					if tag == 513 {
						start = val
					} else {
						length = val
					}
				}
			case 34377: // Photoshop Image Resources
				if (typ == 1 || typ == 7) && count > 4 && val+count <= int64(len(data)) {
					if img := photoshopPreviewJPEG(data[val : val+count]); img != nil {
						return img
					}
				}
			}
		}
		if start > 0 && length > 0 && start+length <= int64(len(data)) {
			return data[start : start+length]
		}
		offset = int64(order.Uint32(data[end:]))
	}
	return nil
}

func photoshopPreviewJPEG(resources []byte) []byte {
	for len(resources) >= 12 && string(resources[:4]) == "8BIM" {
		id := binary.BigEndian.Uint16(resources[4:])
		// Pascal string including its length byte is padded to an even size.
		paddedName := (int(resources[6]) + 2) &^ 1
		pos := 6 + paddedName
		if pos+4 > len(resources) {
			break
		}
		n := int64(binary.BigEndian.Uint32(resources[pos:]))
		body := resources[pos+4:]
		if n > int64(len(body)) {
			break
		}
		if id == 1036 && n > 28 && binary.BigEndian.Uint32(body) == 1 {
			return body[28:n]
		}
		padded := n + (n % 2)
		if padded > int64(len(body)) {
			break
		}
		resources = body[padded:]
	}
	return nil
}
