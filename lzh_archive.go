package main

import (
	"io"
	"os"
)

type LzhArchive struct{ path string }

func NewLzhArchive(path string) *LzhArchive { return &LzhArchive{path: path} }

func (l *LzhArchive) Search(pattern string) *SearchResult {
	f, err := os.Open(l.path)
	if err != nil {
		return archiveError(l.path, err)
	}
	defer f.Close()

	result := &SearchResult{}

	for {
		start, _ := f.Seek(0, io.SeekCurrent)

		var header lzhEntry
		if err = readStruct(f, &header); err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return archiveError(l.path, err)
		}
		if header.NoBytes == 0 {
			break
		}
		if header.Type[0] != '-' || header.Type[1] != 'l' || header.Type[4] != '-' {
			return archiveErrorString(l.path, "bad LZH header")
		}

		nameBytes := make([]byte, header.NameLen)
		if _, err = io.ReadFull(f, nameBytes); err != nil {
			return archiveError(l.path, err)
		}
		name := getFileName(string(nameBytes))

		// CRC follows the name. Original code reads it as a struct value.
		var crc uint16
		if err = readStruct(f, &crc); err != nil {
			return archiveError(l.path, err)
		}

		if Match(pattern, name) {
			result.Add(l.path, FileStuff{Name: name, Size: uint32(header.OrigSize), Date: header.Date, Time: header.Time, Type: fsArchive})
		}

		next := start + int64(header.NoBytes) + int64(header.SizeNow) + int64(binarySize(crc))
		if _, err = f.Seek(next, io.SeekStart); err != nil {
			return archiveError(l.path, err)
		}
	}

	if result.Empty() {
		return nil
	}
	return result
}
