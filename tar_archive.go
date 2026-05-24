package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type TarArchive struct{ path string }

func NewTarArchive(path string) *TarArchive { return &TarArchive{path: path} }

func (t *TarArchive) Search(pattern string) *SearchResult {
	f, err := os.Open(t.path)
	if err != nil {
		return archiveError(t.path, err)
	}
	defer f.Close()

	result := &SearchResult{}
	for {
		header := make([]byte, 512)
		_, err := io.ReadFull(f, header)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return archiveError(t.path, err)
		}
		if allZero(header) {
			break
		}

		name := tarString(header[0:100])
		prefix := tarString(header[345:500])
		if prefix != "" {
			name = prefix + "/" + name
		}
		size := parseTarOctal(header[124:136])
		mtime := parseTarOctal(header[136:148])
		typeFlag := header[156]
		if name == "" {
			return archiveErrorString(t.path, "bad tar header: empty filename")
		}

		entryName := getFileName(name)
		if Match(pattern, entryName) || Match(pattern, name) {
			fs := FileStuff{Name: name, Size: uint32(size), Type: fsArchive}
			if typeFlag == '5' || strings.HasSuffix(name, "/") {
				fs.Type |= fsDirectory
			}
			if mtime != 0 {
				fs.When = time.Unix(mtime, 0)
				fs.Date, fs.Time = dosDateTime(fs.When)
			}
			result.Add(t.path, fs)
		}

		skipBytes := ((size + 511) / 512) * 512
		if skipBytes > 0 {
			if _, err := f.Seek(skipBytes, io.SeekCurrent); err != nil {
				return archiveError(t.path, err)
			}
		}
	}

	if result.Empty() {
		return nil
	}
	return result
}

func tarString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return strings.TrimSpace(string(b))
}

func parseTarOctal(b []byte) int64 {
	s := strings.Trim(string(b), " \x00")
	if s == "" {
		return 0
	}
	v, _ := strconv.ParseInt(s, 8, 64)
	return v
}

func allZero(b []byte) bool {
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}

func _tarKeepFilepathImported() { _ = filepath.Separator }
