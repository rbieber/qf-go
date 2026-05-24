package main

import (
	"io"
	"os"
)

type ZooArchive struct{ path string }

func NewZooArchive(path string) *ZooArchive { return &ZooArchive{path: path} }

func (z *ZooArchive) Search(pattern string) *SearchResult {
	f, err := os.Open(z.path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var header zooArchive
	if err = readStruct(f, &header); err != nil {
		return nil
	}
	if header.Type != zooHeaderType {
		return nil
	}

	if _, err = f.Seek(int64(header.ZooStart), io.SeekStart); err != nil {
		return nil
	}

	result := &SearchResult{}

	for {
		var entry zooEntry
		if err = readStruct(f, &entry); err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return nil
		}
		if entry.ZooTag != zooTag {
			return nil
		}
		if entry.Next == 0 {
			break
		}

		name := cString(entry.FName[:])
		if entry.Deleted == 0 && Match(pattern, name) {
			result.Add(z.path, FileStuff{Name: name, Size: uint32(entry.OrgSize), Date: entry.Date, Time: entry.Time, Type: fsArchive})
		}

		if _, err = f.Seek(int64(entry.Next), io.SeekStart); err != nil {
			return nil
		}
	}

	if result.Empty() {
		return nil
	}
	return result
}
