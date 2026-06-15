package filesystem

import (
	"fmt"
	"io"
	"os"
	"time"

	"proyecto1/structs"
	"proyecto1/utils"
)

func WriteInode(file *os.File, sb structs.SuperBlock, inodeIndex int32, inode structs.Inode) error {
	if inodeIndex < 0 || inodeIndex >= sb.SInodesCount {
		return fmt.Errorf("índice de inodo fuera de rango: %d", inodeIndex)
	}

	offset := int64(sb.SInodeStart) + int64(inodeIndex)*int64(sb.SInodeSize)

	if err := utils.WriteStruct(file, offset, &inode); err != nil {
		return fmt.Errorf("no se pudo escribir el inodo %d: %w", inodeIndex, err)
	}

	return nil
}

func WriteFileContentByInode(file *os.File, partitionStart int64, sb structs.SuperBlock, inodeIndex int32, content string) (structs.SuperBlock, error) {
	inode, err := ReadInode(file, sb, inodeIndex)
	if err != nil {
		return sb, err
	}

	if inode.IType != '1' {
		return sb, fmt.Errorf("el inodo %d no corresponde a un archivo", inodeIndex)
	}

	blockSize := int(sb.SBlockSize)
	if blockSize <= 0 {
		return sb, fmt.Errorf("tamaño de bloque inválido")
	}

	data := []byte(content)

	neededBlocks := 0
	if len(data) > 0 {
		neededBlocks = (len(data) + blockSize - 1) / blockSize
	}

	if neededBlocks > 12 {
		return sb, fmt.Errorf("el archivo excede los 12 bloques directos soportados por ahora")
	}

	blockBitmap, err := readBitmap(file, int64(sb.SBmBlockStart), int(sb.SBlocksCount))
	if err != nil {
		return sb, fmt.Errorf("no se pudo leer el bitmap de bloques: %w", err)
	}

	for i := 0; i < neededBlocks; i++ {
		if inode.IBlock[i] == -1 {
			newBlockIndex, err := allocateBlock(blockBitmap)
			if err != nil {
				return sb, err
			}

			inode.IBlock[i] = newBlockIndex
		}
	}

	for i := neededBlocks; i < 12; i++ {
		if inode.IBlock[i] != -1 {
			if err := freeBlock(file, sb, blockBitmap, inode.IBlock[i]); err != nil {
				return sb, err
			}

			inode.IBlock[i] = -1
		}
	}

	for i := 0; i < neededBlocks; i++ {
		blockIndex := inode.IBlock[i]

		if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
			return sb, fmt.Errorf("bloque fuera de rango: %d", blockIndex)
		}

		start := i * blockSize
		end := start + blockSize

		if end > len(data) {
			end = len(data)
		}

		fileBlock := structs.FileBlock{}
		copy(fileBlock.BContent[:], data[start:end])

		blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

		if err := utils.WriteStruct(file, blockOffset, &fileBlock); err != nil {
			return sb, fmt.Errorf("no se pudo escribir el bloque %d: %w", blockIndex, err)
		}
	}

	inode.ISize = int32(len(data))
	inode.IMtime = currentDateBytesFS()
	inode.IAtime = currentDateBytesFS()

	if err := WriteInode(file, sb, inodeIndex, inode); err != nil {
		return sb, err
	}

	sb.SFreeBlocksCount = int32(countFreeBitmap(blockBitmap))
	sb.SFirstBlo = firstFreeBitmapIndex(blockBitmap)

	if err := writeBitmap(file, int64(sb.SBmBlockStart), blockBitmap); err != nil {
		return sb, fmt.Errorf("no se pudo escribir el bitmap de bloques: %w", err)
	}

	if err := utils.WriteStruct(file, partitionStart, &sb); err != nil {
		return sb, fmt.Errorf("no se pudo actualizar el SuperBloque: %w", err)
	}

	return sb, nil
}

func readBitmap(file *os.File, offset int64, size int) ([]byte, error) {
	bitmap := make([]byte, size)

	if _, err := file.Seek(offset, 0); err != nil {
		return nil, err
	}

	if _, err := io.ReadFull(file, bitmap); err != nil {
		return nil, err
	}

	return bitmap, nil
}

func writeBitmap(file *os.File, offset int64, bitmap []byte) error {
	if _, err := file.Seek(offset, 0); err != nil {
		return err
	}

	_, err := file.Write(bitmap)
	return err
}

func allocateBlock(bitmap []byte) (int32, error) {
	for i := 0; i < len(bitmap); i++ {
		if bitmap[i] == '0' || bitmap[i] == 0 {
			bitmap[i] = '1'
			return int32(i), nil
		}
	}

	return -1, fmt.Errorf("no hay bloques libres disponibles")
}

func freeBlock(file *os.File, sb structs.SuperBlock, bitmap []byte, blockIndex int32) error {
	if blockIndex < 0 || int(blockIndex) >= len(bitmap) {
		return fmt.Errorf("bloque fuera de rango al liberar: %d", blockIndex)
	}

	bitmap[blockIndex] = '0'

	zeroBlock := make([]byte, sb.SBlockSize)
	offset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if _, err := file.Seek(offset, 0); err != nil {
		return err
	}

	if _, err := file.Write(zeroBlock); err != nil {
		return err
	}

	return nil
}

func countFreeBitmap(bitmap []byte) int {
	count := 0

	for _, value := range bitmap {
		if value == '0' || value == 0 {
			count++
		}
	}

	return count
}

func firstFreeBitmapIndex(bitmap []byte) int32 {
	for i, value := range bitmap {
		if value == '0' || value == 0 {
			return int32(i)
		}
	}

	return -1
}

func currentDateBytesFS() [20]byte {
	var result [20]byte
	text := time.Now().Format("2006-01-02 15:04:05")
	copy(result[:], []byte(text))
	return result
}
