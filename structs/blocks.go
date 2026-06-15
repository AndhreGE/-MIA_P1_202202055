package structs

type Content struct {
	BName  [12]byte
	BInodo int32
}

type FolderBlock struct {
	BContent [4]Content
}

type FileBlock struct {
	BContent [64]byte
}

type PointerBlock struct {
	BPointers [16]int32
}

func NewFolderBlock() FolderBlock {
	block := FolderBlock{}

	for i := 0; i < 4; i++ {
		block.BContent[i].BInodo = -1
	}

	return block
}

func NewPointerBlock() PointerBlock {
	block := PointerBlock{}

	for i := 0; i < 16; i++ {
		block.BPointers[i] = -1
	}

	return block
}
