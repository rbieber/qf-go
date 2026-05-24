package main

import (
	"io"
	"os"
)

type ArcArchive struct{ path string }

func NewArcArchive(path string) *ArcArchive { return &ArcArchive{path: path} }

func (a *ArcArchive) Search(pattern string) *SearchResult {
	f, err := os.Open(a.path)
	if err != nil {
		return archiveError(a.path, err)
	}
	defer f.Close()

	result := &SearchResult{}

	for {
		var entry archiveHeader
		err = readStruct(f, &entry)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return archiveError(a.path, err)
		}

		if entry.ArchiveMark != arcMark {
			return archiveErrorString(a.path, "bad ARC marker")
		}
		if entry.HeaderVersion < 0 {
			return archiveErrorString(a.path, "bad ARC header version")
		}
		if entry.HeaderVersion == 0 {
			break
		}

		sizeToSkip := entry.Size
		length := entry.Length
		if entry.HeaderVersion == 1 {
			// Old ARC header is shorter. Original C backs up sizeof(LONG),
			// treats Size as Length, then skips Size.
			f.Seek(-4, io.SeekCurrent)
			length = entry.Size
			sizeToSkip = entry.Size
		}

		name := cString(entry.Name[:])
		if Match(pattern, name) {
			result.Add(a.path, FileStuff{Name: name, Size: length, Date: entry.Date, Time: entry.Time, Type: fsArchive})
		}

		if _, err := f.Seek(int64(sizeToSkip), io.SeekCurrent); err != nil {
			return archiveError(a.path, err)
		}
	}

	if result.Empty() {
		return nil
	}
	return result
}
