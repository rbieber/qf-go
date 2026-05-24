package main

import (
	"path/filepath"
	"strings"
)

type Archive interface {
	Search(pattern string) *SearchResult
}

func NewArchive(path string) Archive {
	ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(path), "."))

	switch ext {
	case "ARC", "PAK":
		return NewArcArchive(path)
	case "ZIP":
		return NewZipArchive(path)
	case "ZOO":
		return NewZooArchive(path)
	case "DWC":
		return NewDwcArchive(path)
	case "LZH", "LZS":
		return NewLzhArchive(path)
	default:
		return nil
	}
}
