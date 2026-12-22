package assetworkbench

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"io"
	"os"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
	"workflow/domain"
)

func TestLegacyZIPPathSurvivesDirectoryJSONAndOpen(t *testing.T) {
	s := archiveFixtureService(t)
	actor := domain.RequestActor{ID: 7, Roles: []domain.Role{domain.RoleAssetSubmitter}}
	f, _ := s.repo.GetSubmissionFile(context.Background(), 1)
	dst, err := os.Create(s.archiveCache[archiveTempCacheKey(f)].tmpPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(dst)
	decoded := "成品/海报设计.jpg"
	name, err := simplifiedchinese.GBK.NewEncoder().String(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal([]byte(name), []byte(decoded)) {
		t.Fatal("fixture must use a legacy encoding")
	}
	zwFile, err := zw.CreateHeader(&zip.FileHeader{Name: name, NonUTF8: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(zwFile, "poster"); err != nil {
		t.Fatal(err)
	}
	if err = zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err = dst.Close(); err != nil {
		t.Fatal(err)
	}
	root, ae := s.BrowseArchiveFile(context.Background(), actor, 1, "")
	if ae != nil || len(root.Folders) != 1 || root.Folders[0].Path != "成品" {
		t.Fatalf("root=%+v error=%v", root, ae)
	}
	level, ae := s.BrowseArchiveFile(context.Background(), actor, 1, root.Folders[0].Path)
	if ae != nil {
		t.Fatal(ae)
	}
	b, err := json.Marshal(level)
	if err != nil {
		t.Fatal(err)
	}
	var client ArchiveBrowseResult
	if err = json.Unmarshal(b, &client); err != nil || len(client.Files) != 1 || client.Files[0].Path != decoded {
		t.Fatalf("json=%s err=%v", b, err)
	}
	stream, ae := s.OpenArchiveEntry(context.Background(), actor, 1, client.Files[0].Path)
	if ae != nil {
		t.Fatal(ae)
	}
	defer stream.Close()
	body, err := io.ReadAll(stream.Body)
	if err != nil || string(body) != "poster" {
		t.Fatalf("bytes=%q err=%v", body, err)
	}
}

func TestZIPUnicodePathExtraChecksCRC(t *testing.T) {
	f := &zip.File{FileHeader: zip.FileHeader{Name: "legacy.jpg"}}
	name := []byte("印刷海报.jpg")
	extra := make([]byte, 9+len(name))
	binary.LittleEndian.PutUint16(extra, 0x7075)
	binary.LittleEndian.PutUint16(extra[2:], uint16(len(name)+5))
	extra[4] = 1
	binary.LittleEndian.PutUint32(extra[5:], crc32.ChecksumIEEE([]byte(f.Name)))
	copy(extra[9:], name)
	f.Extra = extra
	if archiveZIPMemberName(f) != string(name) {
		t.Fatal("valid Unicode path ignored")
	}
	extra[5] ^= 1
	if archiveZIPMemberName(f) != f.Name {
		t.Fatal("used mismatched Unicode path")
	}
}
