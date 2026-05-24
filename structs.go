package main

// These mirror COMPRESS.H packed structures.
// They are read with binary.Read in little endian order.
// Do not replace these with byte-at-a-time parsers.

const (
	arcMark       uint8  = 26
	localSig      uint32 = 0x04034b50
	centralSig    uint32 = 0x02014b50
	endSig        uint32 = 0x06054b50
	zooHeaderType uint8  = 1
	zooTag        uint32 = 0xFDC4A7DC
)

type archiveHeader struct {
	ArchiveMark   uint8
	HeaderVersion int8
	Name          [13]byte
	Size          uint32
	Date          uint16
	Time          uint16
	CRC           uint16
	Length        uint32
}

type dwcEntry struct {
	Name        [13]byte
	Size        int32
	FileTime    int32
	NewSize     int32
	Offset      int32
	Method      int8
	CommentSize int8
	DirSize     int8
	CRC         uint16
}

type dwcArchive struct {
	Size      uint16
	EntrySize int8
	Header    [13]byte
	FileTime  int32
	Entries   int32
	ID        [3]byte
}

type zipEntry struct {
	Sig               uint32
	VerMadeBy         uint16
	VerToExtract      uint16
	GenPurp           uint16
	Method            uint16
	Time              uint16
	Date              uint16
	CRC32             uint32
	CompressedSize    uint32
	UncompressedSize  uint32
	FilenameLength    uint16
	ExtraFieldLength  uint16
	FileCommentLength uint16
	DiskStart         uint16
	InternalAttr      uint16
	ExternalAttr      uint32
	LocalHeaderOffset uint32
}

type zipArchive struct {
	Sig                  uint32
	DiskNo               uint16
	DiskWithCD           uint16
	TotalEntriesThisDisk uint16
	TotalEntries         uint16
	CentralDirSize       uint32
	OffsetOfCentralDir   uint32
	CommentLength        uint16
}

type zooArchive struct {
	Text     [20]byte
	ZooTag   uint32
	ZooStart int32
	ZooMinus int32
	MajorVer uint8
	MinorVer uint8
	Type     uint8
	AcmtPos  int32
	AcmtLen  uint16
	Vdata    uint16
}

type zooEntry struct {
	ZooTag        uint32
	Type          uint8
	PackingMethod uint8
	Next          int32
	Offset        int32
	Date          uint16
	Time          uint16
	FileCRC       uint16
	OrgSize       int32
	SizeNow       int32
	MajorVer      uint8
	MinorVer      uint8
	Deleted       uint8
	Struc         uint8
	Comment       int32
	CmtSize       uint16
	FName         [13]byte
	VarDirLen     int16
	TZ            uint8
	DirCRC        uint16
	NameLen       uint8
	DirLen        uint8
	LName         [256]byte
	DirName       [256]byte
	SystemID      uint16
	FAttr         uint32
	VFlag         uint16
	VersionNo     uint16
}

type lzhEntry struct {
	NoBytes  int8
	Checksum int8
	Type     [5]byte
	SizeNow  int32
	OrigSize int32
	Time     uint16
	Date     uint16
	Attr     uint16
	NameLen  uint8
}
