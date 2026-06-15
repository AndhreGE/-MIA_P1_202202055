package structs

type EBR struct {
	PartMount byte
	PartFit   byte
	PartStart int32
	PartSize  int32
	PartNext  int32
	PartName  [16]byte
}

func NewEmptyEBR() EBR {
	return EBR{
		PartMount: '0',
		PartFit:   '0',
		PartStart: -1,
		PartSize:  0,
		PartNext:  -1,
		PartName:  [16]byte{},
	}
}
