package main

import "time"

const (
	fsArchive     = 0x01
	fsMainArchive = 0x02
	fsDirectory   = 0x04
)

type FileStuff struct {
	Name        string
	Size        uint32
	Date        uint16
	Time        uint16
	When        time.Time
	Type        byte
	ArchiveName string
}

type ResultGroup struct {
	Container string
	Entries   []FileStuff
}

type SearchResult struct {
	Groups []ResultGroup
}

func (r *SearchResult) Add(container string, entry FileStuff) {
	for i := range r.Groups {
		if r.Groups[i].Container == container {
			r.Groups[i].Entries = append(r.Groups[i].Entries, entry)
			return
		}
	}

	r.Groups = append(r.Groups, ResultGroup{Container: container, Entries: []FileStuff{entry}})
}

func (r *SearchResult) Merge(other *SearchResult) {
	if other == nil {
		return
	}
	for _, group := range other.Groups {
		for _, entry := range group.Entries {
			r.Add(group.Container, entry)
		}
	}
}

func (r *SearchResult) Empty() bool {
	return r == nil || len(r.Groups) == 0
}
