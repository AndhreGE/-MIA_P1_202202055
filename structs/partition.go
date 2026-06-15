package structs

type Partition struct {
	PartStatus      byte
	PartType        byte
	PartFit         byte
	PartStart       int32
	PartSize        int32
	PartName        [16]byte
	PartCorrelative int32
	PartID          [4]byte
}

func NewEmptyPartition() Partition {
	return Partition{
		PartStatus:      '0',
		PartType:        '0',
		PartFit:         '0',
		PartStart:       -1,
		PartSize:        0,
		PartName:        [16]byte{},
		PartCorrelative: -1,
		PartID:          [4]byte{},
	}
}
