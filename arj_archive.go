package main

import (
	"encoding/binary"
	"io"
	"os"
)

type ArjArchive struct{ path string }

func NewArjArchive(path string) *ArjArchive { return &ArjArchive{path: path} }

func (a *ArjArchive) Search(pattern string) *SearchResult {
	f, err := os.Open(a.path)
	if err != nil {
		return archiveError(a.path, err)
	}
	defer f.Close()

	result := &SearchResult{}
	mainSeen := false
	for {
		ok, err := seekARJHeader(f)
		if err != nil {
			return archiveError(a.path, err)
		}
		if !ok {
			break
		}
		var headerSize uint16
		if err := binary.Read(f, binary.LittleEndian, &headerSize); err != nil {
			return archiveError(a.path, err)
		}
		if headerSize == 0 {
			break
		}
		header := make([]byte, headerSize)
		if _, err := io.ReadFull(f, header); err != nil {
			return archiveError(a.path, err)
		}
		if len(header) < 30 {
			return archiveErrorString(a.path, "short ARJ header")
		}

		firstHeaderSize := int(header[0])
		fileType := header[6]
		dateTime := binary.LittleEndian.Uint32(header[10:14])
		compSize := binary.LittleEndian.Uint32(header[14:18])
		origSize := binary.LittleEndian.Uint32(header[18:22])
		_ = compSize
		nameStart := firstHeaderSize
		if nameStart < 0 || nameStart >= len(header) {
			nameStart = 30
		}
		name := cString(header[nameStart:])
		if mainSeen && fileType != 2 && name != "" {
			if Match(pattern, getFileName(name)) || Match(pattern, name) {
				result.Add(a.path, FileStuff{Name: name, Size: origSize, Date: uint16(dateTime >> 16), Time: uint16(dateTime), Type: fsArchive})
			}
		}
		mainSeen = true
		// header CRC follows
		if _, err := f.Seek(4, io.SeekCurrent); err != nil {
			return archiveError(a.path, err)
		}
		if mainSeen && fileType != 2 {
			if _, err := f.Seek(int64(compSize), io.SeekCurrent); err != nil {
				return archiveError(a.path, err)
			}
		}
	}
	if result.Empty() {
		return nil
	}
	return result
}

func seekARJHeader(f *os.File) (bool, error) {
	buf := make([]byte, 1)
	for {
		_, err := f.Read(buf)
		if err == io.EOF {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if buf[0] != 0x60 {
			continue
		}
		_, err = f.Read(buf)
		if err == io.EOF {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if buf[0] == 0xea {
			return true, nil
		}
		if _, err := f.Seek(-1, io.SeekCurrent); err != nil {
			return false, err
		}
	}
}
