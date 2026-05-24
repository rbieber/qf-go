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
		if !a.compressedOnly && Match(pattern, d.Name()) {
			info, statErr := d.Info()
			entry := FileStuff{Name: d.Name()}
			if statErr == nil {
				entry.Size = uint32(info.Size())
				entry.Date, entry.Time = dosDateTime(info.ModTime())
				entry.When = info.ModTime()
			}
			if d.IsDir() {
				entry.Type |= fsDirectory
			}
			dir := filepath.Dir(path)
			result.Add(dir, entry)
		}

		if d.IsDir() || (!a.searchArchives && !a.compressedOnly) {
			return nil
		}

		archive := NewArchive(path)
		if archive == nil {
			return nil
		}

		result.Merge(archive.Search(pattern))
		return nil
	})

	if result.Empty() {
		return nil
	}
	return result
}
