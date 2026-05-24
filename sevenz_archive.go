package main

type SevenZArchive struct{ path string }

func NewSevenZArchive(path string) *SevenZArchive { return &SevenZArchive{path: path} }

func (s *SevenZArchive) Search(pattern string) *SearchResult {
	return archiveErrorString(s.path, "7Z metadata parser not implemented yet")
}
