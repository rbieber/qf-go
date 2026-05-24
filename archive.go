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
	case "TAR":
		return NewTarArchive(path)
	case "CAB":
		return NewCabArchive(path)
	case "RAR":
		return NewRarArchive(path)
	case "ARJ":
		return NewArjArchive(path)
	case "7Z":
		return NewSevenZArchive(path)
	case "ZOO":
		return NewZooArchive(path)
	case "DWC":
		return NewDwcArchive(path)
	case "LZH", "LHA", "LZS":
		return NewLzhArchive(path)
	default:
		return nil
	}
}
