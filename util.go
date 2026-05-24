package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func cString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return strings.TrimRight(string(b), " \x00")
}

func getFileName(path string) string {
	path = strings.ReplaceAll(path, "\\", string(filepath.Separator))
	return filepath.Base(path)
}

func readStruct(r io.Reader, data any) error {
	return binary.Read(r, binary.LittleEndian, data)
}

func fileSize(f *os.File) (int64, error) {
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}

func skip(f *os.File, n int64) error {
	_, err := f.Seek(n, io.SeekCurrent)
	return err
}

func isArchivePath(path string) bool {
	return NewArchive(path) != nil
}
