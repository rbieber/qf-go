package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
)

const eocdSearchBuffer = 8192

type ZipArchive struct{ path string }

func NewZipArchive(path string) *ZipArchive { return &ZipArchive{path: path} }

func (z *ZipArchive) Search(pattern string) *SearchResult {
	f, err := os.Open(z.path)
	if err != nil {
		return archiveError(z.path, err)
	}
	defer f.Close()

	eocd, err := z.findEndOfCentralDirectory(f)
	if err != nil {
		return archiveError(z.path, err)
	}
	if eocd.Sig != endSig {
		return archiveErrorString(z.path, "bad ZIP end-of-central-directory")
	}

	if _, err = f.Seek(int64(eocd.OffsetOfCentralDir), io.SeekStart); err != nil {
		return archiveError(z.path, err)
	}

	result := &SearchResult{}

	for i := 0; i < int(eocd.TotalEntries); i++ {
		var cd zipEntry
		if err = readStruct(f, &cd); err != nil {
			return archiveError(z.path, err)
		}
		if cd.Sig != centralSig {
			return archiveErrorString(z.path, "bad ZIP central directory signature")
		}

		nameBytes := make([]byte, cd.FilenameLength)
		if _, err = io.ReadFull(f, nameBytes); err != nil {
			return archiveError(z.path, err)
		}
		name := getFileName(string(nameBytes))

		if Match(pattern, name) {
			result.Add(z.path, FileStuff{Name: name, Size: cd.UncompressedSize, Date: cd.Date, Time: cd.Time, Type: fsArchive})
		}

		if err = skip(f, int64(cd.ExtraFieldLength+cd.FileCommentLength)); err != nil {
			return archiveError(z.path, err)
		}
	}

	if result.Empty() {
		return nil
	}
	return result
}

func (z *ZipArchive) findEndOfCentralDirectory(f *os.File) (*zipArchive, error) {
	size, err := fileSize(f)
	if err != nil {
		return nil, err
	}

	readSize := int64(eocdSearchBuffer)
	if size-1 < readSize {
		readSize = size - 1
	}
	if readSize < 0 {
		readSize = size
	}

	buf := make([]byte, readSize)
	if _, err = f.Seek(-readSize, io.SeekEnd); err != nil {
		return nil, err
	}
	if _, err = io.ReadFull(f, buf); err != nil {
		return nil, err
	}

	sig := make([]byte, 4)
	binary.LittleEndian.PutUint32(sig, endSig)
	idx := bytes.LastIndex(buf, sig)
	if idx < 0 {
		return nil, io.ErrUnexpectedEOF
	}

	if _, err = f.Seek(size-readSize+int64(idx), io.SeekStart); err != nil {
		return nil, err
	}
	var eocd zipArchive
	if err = readStruct(f, &eocd); err != nil {
		return nil, err
	}
	return &eocd, nil
}
