package assetworkbench

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"io"
	"testing"
)

func TestTIFFEmbeddedPreview(t *testing.T) {
	var jpegData bytes.Buffer
	if err := jpeg.Encode(&jpegData, image.NewGray(image.Rect(0, 0, 30, 15)), nil); err != nil {
		t.Fatal(err)
	}
	for _, ps := range []bool{false, true} {
		var header bytes.Buffer
		add := func(v any) {
			if err := binary.Write(&header, binary.LittleEndian, v); err != nil {
				t.Fatal(err)
			}
		}
		header.WriteString("II")
		add(uint16(42))
		add(uint32(8))
		if ps {
			var resource bytes.Buffer
			resource.WriteString("8BIM")
			resource.Write([]byte{4, 12, 0, 0})
			binary.Write(&resource, binary.BigEndian, uint32(28+jpegData.Len()))
			resource.Write([]byte{0, 0, 0, 1})
			resource.Write(make([]byte, 24))
			resource.Write(jpegData.Bytes())
			add(uint16(1))
			add([]uint16{34377, 1})
			add([]uint32{uint32(resource.Len()), 26, 0})
			header.Write(resource.Bytes())
		} else {
			add(uint16(2))
			add([]uint16{513, 4})
			add([]uint32{1, 38})
			add([]uint16{514, 4})
			add([]uint32{1, uint32(jpegData.Len()), 0})
			header.Write(jpegData.Bytes())
		}
		stream := ArchiveEntryStream{Body: io.NopCloser(bytes.NewReader(header.Bytes())), FileSize: 1 << 30, MimeType: "image/tiff"}
		ready, err := stream.PrepareEmbeddedTIFFPreview()
		if err != nil || !ready || stream.MimeType != "image/jpeg" {
			t.Fatalf("photoshop=%v ready=%v err=%v", ps, ready, err)
		}
		got, _ := io.ReadAll(stream.Body)
		stream.Close()
		if !bytes.Equal(got, jpegData.Bytes()) {
			t.Fatal("incorrect embedded JPEG")
		}
	}
	for _, raw := range [][]byte{nil, []byte("MM\x00*\xff\xff\xff\xf0"), []byte("II*\x00\x08\x00\x00\x00\xff\xff")} {
		if got := tiffPreviewJPEG(raw); got != nil {
			t.Fatalf("decoded invalid TIFF %x", raw)
		}
	}
}

func TestLargeJPEGThumbnailNeverReturnsOriginalAsTile(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 640, 320))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	raw := append(buf.Bytes(), make([]byte, archiveThumbMaxBytes)...)
	for _, valid := range []bool{true, false} {
		if !valid {
			raw[0] = 0
		}
		stream := ArchiveEntryStream{Body: io.NopCloser(bytes.NewReader(raw)), FileSize: int64(len(raw)), MimeType: "image/jpeg"}
		ready, err := stream.PrepareLargeJPEGThumbnail(t.Context())
		if err != nil || ready != valid {
			t.Fatalf("ready=%v err=%v", ready, err)
		}
		if valid && stream.FileSize > 100_000 {
			t.Fatal("returned original for tile")
		}
		stream.Close()
	}
}
