package assetworkbench

import (
	"archive/zip"
	"encoding/binary"
	"hash/crc32"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/simplifiedchinese"
)

// archive/zip preserves legacy filename bytes. Decode before constructing a
// directory or looking up a member so JSON and the reader use the same path.
func archiveZIPMemberName(f *zip.File) string {
	if f.Flags&0x800 != 0 && utf8.ValidString(f.Name) {
		return f.Name
	}
	for extra := f.Extra; len(extra) >= 4; {
		tag, size := binary.LittleEndian.Uint16(extra), int(binary.LittleEndian.Uint16(extra[2:]))
		extra = extra[4:]
		if size > len(extra) {
			break
		}
		data := extra[:size]
		if tag == 0x7075 && size > 5 && data[0] == 1 &&
			binary.LittleEndian.Uint32(data[1:]) == crc32.ChecksumIEEE([]byte(f.Name)) && utf8.Valid(data[5:]) {
			return string(data[5:])
		}
		extra = extra[size:]
	}
	if utf8.ValidString(f.Name) {
		return f.Name
	}
	name, err := simplifiedchinese.GB18030.NewDecoder().String(f.Name)
	if err == nil && !strings.ContainsRune(name, utf8.RuneError) {
		return name
	}
	name, _ = charmap.CodePage437.NewDecoder().String(f.Name)
	return name
}
