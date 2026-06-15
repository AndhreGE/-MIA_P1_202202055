package structs

type SuperBlock struct {
	SFilesystemType  int32
	SInodesCount     int32
	SBlocksCount     int32
	SFreeBlocksCount int32
	SFreeInodesCount int32
	SMTime           [20]byte
	SUMTime          [20]byte
	SMntCount        int32
	SMagic           int32
	SInodeSize       int32
	SBlockSize       int32
	SFirstIno        int32
	SFirstBlo        int32
	SBmInodeStart    int32
	SBmBlockStart    int32
	SInodeStart      int32
	SBlockStart      int32
}
