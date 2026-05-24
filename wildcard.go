package main

import (
	"path/filepath"
	"strings"
)

const (
	anyChar = '?'
	rest    = '*'
)

type filenameBlock struct {
	fname string
	ext   string
}

func parseName(s string) filenameBlock {
	base := filepath.Base(strings.ReplaceAll(s, "\\", string(filepath.Separator)))
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	if strings.HasPrefix(ext, ".") {
		ext = ext[1:]
	}
	return filenameBlock{fname: name, ext: ext}
}

// splitFileSpec preserves the old QF command-line contract:
// a missing filename means "*" and a missing extension means ".*".
func splitFileSpec(filespec string) string {
	nb := parseName(filespec)
	if nb.fname == "" {
		nb.fname = "*"
	}
	if nb.ext == "" {
		nb.ext = "*"
	}
	return nb.fname + "." + nb.ext
}

func Match(pattern string, candidate string) bool {
	p := parseName(pattern)
	c := parseName(candidate)

	return MatchWildcards(p.fname, c.fname) && MatchWildcards(p.ext, c.ext)
}

func MatchWildcards(pattern string, candidate string) bool {
	p := strings.ToUpper(pattern)
	c := strings.ToUpper(candidate)

	return matchWildcardsAt(p, c, 0, 0)
}

func matchWildcardsAt(pattern, candidate string, pi, ci int) bool {
	for pi < len(pattern) {
		switch pattern[pi] {
		case rest:
			// Collapse runs of '*'.  They mean the same thing and avoiding
			// repeated recursion keeps the common case quick.
			for pi+1 < len(pattern) && pattern[pi+1] == rest {
				pi++
			}
			if pi+1 == len(pattern) {
				return true
			}
			pi++
			for ci <= len(candidate) {
				if matchWildcardsAt(pattern, candidate, pi, ci) {
					return true
				}
				if ci == len(candidate) {
					break
				}
				ci++
			}
			return false

		case anyChar:
			if ci >= len(candidate) {
				return false
			}
			pi++
			ci++

		default:
			if ci >= len(candidate) || pattern[pi] != candidate[ci] {
				return false
			}
			pi++
			ci++
		}
	}

	return ci == len(candidate)
}
