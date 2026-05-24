package main

import (
	"bufio"
	"errors"
	"io"
)

func archiveError(path string, err error) *SearchResult {
	if err == nil {
		return nil
	}
	r := &SearchResult{}
	r.AddError(path, err)
	return r
}

func archiveErrorString(path, msg string) *SearchResult {
	return archiveError(path, errors.New(msg))
}

func readNullString(r io.Reader) (string, error) {
	br, ok := r.(*bufio.Reader)
	if ok {
		return br.ReadString(0)
	}
	var b []byte
	buf := make([]byte, 1)
	for {
		_, err := r.Read(buf)
		if err != nil {
			return "", err
		}
		if buf[0] == 0 {
			break
		}
		b = append(b, buf[0])
	}
	return string(b), nil
}
