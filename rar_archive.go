package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type RarArchive struct{ path string }

func NewRarArchive(path string) *RarArchive { return &RarArchive{path: path} }

func (r *RarArchive) Search(pattern string) *SearchResult {
	f, err := os.Open(r.path)
	if err != nil {
		return archiveError(r.path, err)
	}
	defer f.Close()

	marker := make([]byte, 8)
	n, err := io.ReadFull(f, marker[:7])
	if err != nil || n != 7 {
		return archiveErrorString(r.path, "bad RAR marker")
	}
	if string(marker[:7]) != "Rar!\x1a\x07\x00" {
		if string(marker[:7]) == "Rar!\x1a\x07\x01" {
			return archiveErrorString(r.path, "RAR5 metadata parser not implemented")
		}
		return archiveErrorString(r.path, "bad RAR marker")
	}

	result := &SearchResult{}
	for {
		var crc uint16
		var typ uint8
		var flags uint16
		var size uint16
		if err := binary.Read(f, binary.LittleEndian, &crc); err != nil {
			break
		}
		if err := binary.Read(f, binary.LittleEndian, &typ); err != nil {
			return archiveError(r.path, err)
		}
		if err := binary.Read(f, binary.LittleEndian, &flags); err != nil {
			return archiveError(r.path, err)
		}
		if err := binary.Read(f, binary.LittleEndian, &size); err != nil {
			return archiveError(r.path, err)
		}

		headerStart, _ := f.Seek(0, io.SeekCurrent)
		headerStart -= 7
		addSize := int64(0)
		if flags&0x8000 != 0 {
			var as uint32
			if err := binary.Read(f, binary.LittleEndian, &as); err != nil {
				return archiveError(r.path, err)
			}
			addSize = int64(as)
		}

		if typ == 0x74 {
			var packSize, unpSize, fileCRC, fileTime uint32
			var hostOS, unpVer, method uint8
			var nameSize uint16
			var attr uint32
			binary.Read(f, binary.LittleEndian, &packSize)
			binary.Read(f, binary.LittleEndian, &unpSize)
			binary.Read(f, binary.LittleEndian, &hostOS)
			binary.Read(f, binary.LittleEndian, &fileCRC)
			binary.Read(f, binary.LittleEndian, &fileTime)
			binary.Read(f, binary.LittleEndian, &unpVer)
			binary.Read(f, binary.LittleEndian, &method)
			binary.Read(f, binary.LittleEndian, &nameSize)
			binary.Read(f, binary.LittleEndian, &attr)
			if flags&0x100 != 0 {
				var hi1, hi2 uint32
				binary.Read(f, binary.LittleEndian, &hi1)
				binary.Read(f, binary.LittleEndian, &hi2)
			}
			nameBytes := make([]byte, nameSize)
			if _, err := io.ReadFull(f, nameBytes); err != nil {
				return archiveError(r.path, err)
			}
			name := string(nameBytes)
			if Match(pattern, getFileName(name)) || Match(pattern, name) {
				fs := FileStuff{Name: name, Size: unpSize, Date: uint16(fileTime >> 16), Time: uint16(fileTime), Type: fsArchive}
				result.Add(r.path, fs)
			}
		}

		next := headerStart + int64(size) + addSize
		if _, err := f.Seek(next, io.SeekStart); err != nil {
			return archiveError(r.path, err)
		}
		if typ == 0x7b {
			break
		}
		_ = fmt.Sprintf
	}
	if result.Empty() {
		return nil
	}
	return result
}
