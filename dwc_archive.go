package main

import (
	"io"
	"os"
)

type DwcArchive struct{ path string }

func NewDwcArchive(path string) *DwcArchive { return &DwcArchive{path: path} }

func (d *DwcArchive) Search(pattern string) *SearchResult {
	f, err := os.Open(d.path)
	if err != nil {
		return archiveError(d.path, err)
	}
	defer f.Close()

	size, err := fileSize(f)
	if err != nil {
		return archiveError(d.path, err)
	}

	var header dwcArchive
	if _, err = f.Seek(size-int64(binarySize(header)), io.SeekStart); err != nil {
		return archiveError(d.path, err)
	}
	if err = readStruct(f, &header); err != nil {
		return archiveError(d.path, err)
	}
	if string(header.ID[:]) != "DWC" {
		return archiveErrorString(d.path, "bad DWC trailer")
	}

	offset := int64(header.Size) + int64(header.Entries)*int64(header.EntrySize)
	if _, err = f.Seek(size-offset, io.SeekStart); err != nil {
		return archiveError(d.path, err)
	}

	result := &SearchResult{}
	for i := int32(0); i < header.Entries; i++ {
		var entry dwcEntry
		if err = readStruct(f, &entry); err != nil {
			return archiveError(d.path, err)
		}
		name := cString(entry.Name[:])
		if Match(pattern, name) {
			result.Add(d.path, FileStuff{Name: name, Size: uint32(entry.Size), Type: fsArchive})
		}
	}

	if result.Empty() {
		return nil
	}
	return result
}
