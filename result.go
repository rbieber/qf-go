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

type SearchError struct {
	Archive string
	Reason  string
}

type SearchResult struct {
	Groups []ResultGroup
	Errors []SearchError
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

func (r *SearchResult) AddError(archive string, err error) {
	if err == nil {
		return
	}
	r.Errors = append(r.Errors, SearchError{Archive: archive, Reason: err.Error()})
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
	r.Errors = append(r.Errors, other.Errors...)
}

func (r *SearchResult) Empty() bool {
	return r == nil || (len(r.Groups) == 0 && len(r.Errors) == 0)
}
