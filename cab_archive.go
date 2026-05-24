package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type CabArchive struct{ path string }

func NewCabArchive(path string) *CabArchive { return &CabArchive{path: path} }

type cabHeader struct {
	Sig       [4]byte
	Reserved1 uint32
	Size      uint32
	Reserved2 uint32
	FilesOff  uint32
	Reserved3 uint32
	VerMinor  uint8
	VerMajor  uint8
	Folders   uint16
	Files     uint16
	Flags     uint16
	SetID     uint16
	CabinetNo uint16
}

type cabFile struct {
	Size        uint32
	FolderStart uint32
	Folder      uint16
	Date        uint16
	Time        uint16
	Attribs     uint16
}

func (c *CabArchive) Search(pattern string) *SearchResult {
	f, err := os.Open(c.path)
	if err != nil {
		return archiveError(c.path, err)
	}
	defer f.Close()

	var h cabHeader
	if err := readStruct(f, &h); err != nil {
		return archiveError(c.path, err)
	}
	if string(h.Sig[:]) != "MSCF" {
		return archiveErrorString(c.path, "bad CAB signature")
	}

	if _, err := f.Seek(int64(h.FilesOff), io.SeekStart); err != nil {
		return archiveError(c.path, err)
	}

	result := &SearchResult{}
	for i := 0; i < int(h.Files); i++ {
		var cf cabFile
		if err := binary.Read(f, binary.LittleEndian, &cf); err != nil {
			return archiveError(c.path, err)
		}
		name, err := readNullString(f)
		if err != nil {
			return archiveError(c.path, err)
		}
		if name == "" {
			return archiveErrorString(c.path, fmt.Sprintf("bad CAB file entry %d: empty filename", i))
		}
		if Match(pattern, getFileName(name)) || Match(pattern, name) {
			fs := FileStuff{Name: name, Size: cf.Size, Date: cf.Date, Time: cf.Time, Type: fsArchive}
			result.Add(c.path, fs)
		}
	}
	if result.Empty() {
		return nil
	}
	return result
}
