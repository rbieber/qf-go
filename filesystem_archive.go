package main

import (
	"os"
	"path/filepath"
)

type FileSystemArchive struct {
	root           string
	searchArchives bool
	compressedOnly bool
}

func NewFileSystemArchive(root string, searchArchives bool, compressedOnly bool) *FileSystemArchive {
	return &FileSystemArchive{root: root, searchArchives: searchArchives, compressedOnly: compressedOnly}
}

func (a *FileSystemArchive) Search(pattern string) *SearchResult {
	result := &SearchResult{}

	filepath.WalkDir(a.root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if d.IsDir() {
			if !a.compressedOnly && Match(pattern, d.Name()) {
				info, statErr := d.Info()
				entry := FileStuff{Name: d.Name(), Type: fsDirectory}
				if statErr == nil {
					entry.Size = uint32(info.Size())
					entry.Date, entry.Time = dosDateTime(info.ModTime())
					entry.When = info.ModTime()
				}
				result.Add(filepath.Dir(path), entry)
			}
			return nil
		}

		// Archives are containers.  When archive searching is enabled, a
		// recognized archive file is handled here and is not also emitted as a
		// normal filesystem file.  This keeps the filesystem and archive cases
		// on the same abstraction boundary: both are searchable containers.
		if a.searchArchives || a.compressedOnly {
			if archive := NewArchive(path); archive != nil {
				result.Merge(archive.Search(pattern))
				return nil
			}
		}

		if !a.compressedOnly && Match(pattern, d.Name()) {
			info, statErr := d.Info()
			entry := FileStuff{Name: d.Name()}
			if statErr == nil {
				entry.Size = uint32(info.Size())
				entry.Date, entry.Time = dosDateTime(info.ModTime())
				entry.When = info.ModTime()
			}
			result.Add(filepath.Dir(path), entry)
		}

		return nil
	})

	if result.Empty() {
		return nil
	}
	return result
}
