package structs

import (
	"math/rand"
	"time"
)

type MBR struct {
	MbrTamano        int32
	MbrFechaCreacion [20]byte
	MbrDskSignature  int32
	DskFit           byte
	MbrPartitions    [4]Partition
}

func NewMBR(sizeBytes int32, fit byte) MBR {
	var creationDate [20]byte

	dateText := time.Now().Format("2006-01-02 15:04:05")
	copy(creationDate[:], dateText)

	mbr := MBR{
		MbrTamano:        sizeBytes,
		MbrFechaCreacion: creationDate,
		MbrDskSignature:  rand.New(rand.NewSource(time.Now().UnixNano())).Int31(),
		DskFit:           fit,
	}

	for i := 0; i < 4; i++ {
		mbr.MbrPartitions[i] = NewEmptyPartition()
	}

	return mbr
}
