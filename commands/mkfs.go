package commands

import (
	"fmt"
	"os"
	"strings"
	"time"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/structs"
	"proyecto1/utils"
)

func MKFS(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"id":   true,
		"type": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("mkfs no recibe banderas sin valor")
	}

	id, ok := cmd.Params["id"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -id")
	}

	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("-id no puede estar vacío")
	}

	formatType := strings.ToUpper(strings.TrimSpace(cmd.Params["type"]))
	if formatType == "" {
		formatType = "FULL"
	}

	if formatType != "FULL" {
		return fmt.Errorf("-type inválido: por ahora solo se permite FULL")
	}

	mounted, exists := disk.GetMountedPartitionByID(id)
	if !exists {
		return fmt.Errorf("no existe una partición montada con el id: %s", id)
	}

	file, err := os.OpenFile(mounted.Path, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el disco montado: %w", err)
	}
	defer file.Close()

	if err := formatEXT2(file, mounted); err != nil {
		return err
	}

	fmt.Println("Sistema de archivos EXT2 creado correctamente")
	fmt.Println("ID:", mounted.ID)
	fmt.Println("Partición:", mounted.Name)
	fmt.Println("Ruta:", mounted.Path)

	return nil
}

func formatEXT2(file *os.File, mounted disk.MountedPartition) error {
	partitionStart := int64(mounted.Start)
	partitionSize := int64(mounted.Size)

	superBlockSize := int64(utils.SizeOf(structs.SuperBlock{}))
	inodeSize := int64(utils.SizeOf(structs.Inode{}))
	blockSize := int64(utils.SizeOf(structs.FileBlock{}))

	if blockSize != 64 {
		return fmt.Errorf("el tamaño del bloque debe ser 64 bytes, tamaño actual: %d", blockSize)
	}

	numerator := partitionSize - superBlockSize
	denominator := int64(4) + inodeSize + int64(3)*blockSize

	if numerator <= 0 {
		return fmt.Errorf("la partición es demasiado pequeña para EXT2")
	}

	inodesCount := numerator / denominator
	blocksCount := int64(3) * inodesCount

	if inodesCount < 2 {
		return fmt.Errorf("la partición es demasiado pequeña; se necesitan al menos 2 inodos")
	}

	bmInodeStart := partitionStart + superBlockSize
	bmBlockStart := bmInodeStart + inodesCount
	inodeStart := bmBlockStart + blocksCount
	blockStart := inodeStart + inodesCount*inodeSize

	requiredEnd := blockStart + blocksCount*blockSize
	partitionEnd := partitionStart + partitionSize

	if requiredEnd > partitionEnd {
		return fmt.Errorf("las estructuras calculadas exceden el tamaño de la partición")
	}

	if err := zeroPartition(file, partitionStart, partitionSize); err != nil {
		return fmt.Errorf("no se pudo limpiar la partición: %w", err)
	}

	now := currentDateBytes()

	superBlock := structs.SuperBlock{
		SFilesystemType:  2,
		SInodesCount:     int32(inodesCount),
		SBlocksCount:     int32(blocksCount),
		SFreeBlocksCount: int32(blocksCount - 2),
		SFreeInodesCount: int32(inodesCount - 2),
		SMTime:           now,
		SUMTime:          [20]byte{},
		SMntCount:        1,
		SMagic:           0xEF53,
		SInodeSize:       int32(inodeSize),
		SBlockSize:       int32(blockSize),
		SFirstIno:        2,
		SFirstBlo:        2,
		SBmInodeStart:    int32(bmInodeStart),
		SBmBlockStart:    int32(bmBlockStart),
		SInodeStart:      int32(inodeStart),
		SBlockStart:      int32(blockStart),
	}

	if err := utils.WriteStruct(file, partitionStart, &superBlock); err != nil {
		return fmt.Errorf("no se pudo escribir el SuperBloque: %w", err)
	}

	if err := writeInitialBitmaps(file, superBlock, inodesCount, blocksCount); err != nil {
		return err
	}

	if err := initializeInodeTable(file, superBlock, inodesCount); err != nil {
		return err
	}

	if err := createRootAndUsers(file, superBlock, now); err != nil {
		return err
	}

	fmt.Println("Formato FULL aplicado correctamente")
	fmt.Println("Inicio partición:", partitionStart)
	fmt.Println("Tamaño partición:", partitionSize, "bytes")
	fmt.Println("Cantidad de inodos:", inodesCount)
	fmt.Println("Cantidad de bloques:", blocksCount)
	fmt.Println("Inicio bitmap inodos:", bmInodeStart)
	fmt.Println("Inicio bitmap bloques:", bmBlockStart)
	fmt.Println("Inicio tabla inodos:", inodeStart)
	fmt.Println("Inicio tabla bloques:", blockStart)

	return nil
}

func writeInitialBitmaps(file *os.File, sb structs.SuperBlock, inodesCount int64, blocksCount int64) error {
	inodeBitmap := make([]byte, inodesCount)
	blockBitmap := make([]byte, blocksCount)

	for i := range inodeBitmap {
		inodeBitmap[i] = '0'
	}

	for i := range blockBitmap {
		blockBitmap[i] = '0'
	}

	// Inodo 0 = carpeta raíz /
	// Inodo 1 = archivo users.txt
	inodeBitmap[0] = '1'
	inodeBitmap[1] = '1'

	// Bloque 0 = bloque carpeta raíz
	// Bloque 1 = bloque archivo users.txt
	blockBitmap[0] = '1'
	blockBitmap[1] = '1'

	if err := writeBytesAt(file, int64(sb.SBmInodeStart), inodeBitmap); err != nil {
		return fmt.Errorf("no se pudo escribir el bitmap de inodos: %w", err)
	}

	if err := writeBytesAt(file, int64(sb.SBmBlockStart), blockBitmap); err != nil {
		return fmt.Errorf("no se pudo escribir el bitmap de bloques: %w", err)
	}

	return nil
}

func initializeInodeTable(file *os.File, sb structs.SuperBlock, inodesCount int64) error {
	emptyInode := structs.NewEmptyInode()
	inodeSize := int64(sb.SInodeSize)

	for i := int64(0); i < inodesCount; i++ {
		offset := int64(sb.SInodeStart) + i*inodeSize

		if err := utils.WriteStruct(file, offset, &emptyInode); err != nil {
			return fmt.Errorf("no se pudo inicializar el inodo %d: %w", i, err)
		}
	}

	return nil
}

func createRootAndUsers(file *os.File, sb structs.SuperBlock, now [20]byte) error {
	usersContent := "1,G,root\n1,U,root,root,123\n"

	rootInode := structs.NewEmptyInode()
	rootInode.IUid = 1
	rootInode.IGid = 1
	rootInode.ISize = 0
	rootInode.IAtime = now
	rootInode.ICtime = now
	rootInode.IMtime = now
	rootInode.IBlock[0] = 0
	rootInode.IType = '0'
	rootInode.IPerm = permissionBytes("777")

	usersInode := structs.NewEmptyInode()
	usersInode.IUid = 1
	usersInode.IGid = 1
	usersInode.ISize = int32(len(usersContent))
	usersInode.IAtime = now
	usersInode.ICtime = now
	usersInode.IMtime = now
	usersInode.IBlock[0] = 1
	usersInode.IType = '1'
	usersInode.IPerm = permissionBytes("664")

	rootBlock := structs.NewFolderBlock()

	dotName, err := stringToFixed12(".")
	if err != nil {
		return err
	}

	dotDotName, err := stringToFixed12("..")
	if err != nil {
		return err
	}

	usersName, err := stringToFixed12("users.txt")
	if err != nil {
		return err
	}

	rootBlock.BContent[0].BName = dotName
	rootBlock.BContent[0].BInodo = 0

	rootBlock.BContent[1].BName = dotDotName
	rootBlock.BContent[1].BInodo = 0

	rootBlock.BContent[2].BName = usersName
	rootBlock.BContent[2].BInodo = 1

	usersBlock := structs.FileBlock{}
	copy(usersBlock.BContent[:], []byte(usersContent))

	inodeSize := int64(sb.SInodeSize)
	blockSize := int64(sb.SBlockSize)

	rootInodeOffset := int64(sb.SInodeStart)
	usersInodeOffset := int64(sb.SInodeStart) + inodeSize

	rootBlockOffset := int64(sb.SBlockStart)
	usersBlockOffset := int64(sb.SBlockStart) + blockSize

	if err := utils.WriteStruct(file, rootInodeOffset, &rootInode); err != nil {
		return fmt.Errorf("no se pudo escribir el inodo raíz: %w", err)
	}

	if err := utils.WriteStruct(file, usersInodeOffset, &usersInode); err != nil {
		return fmt.Errorf("no se pudo escribir el inodo de users.txt: %w", err)
	}

	if err := utils.WriteStruct(file, rootBlockOffset, &rootBlock); err != nil {
		return fmt.Errorf("no se pudo escribir el bloque raíz: %w", err)
	}

	if err := utils.WriteStruct(file, usersBlockOffset, &usersBlock); err != nil {
		return fmt.Errorf("no se pudo escribir el bloque de users.txt: %w", err)
	}

	return nil
}

func zeroPartition(file *os.File, start int64, size int64) error {
	buffer := make([]byte, 1024)
	remaining := size
	current := start

	for remaining > 0 {
		writeSize := int64(len(buffer))

		if remaining < writeSize {
			writeSize = remaining
		}

		if _, err := file.Seek(current, 0); err != nil {
			return err
		}

		if _, err := file.Write(buffer[:writeSize]); err != nil {
			return err
		}

		current += writeSize
		remaining -= writeSize
	}

	return nil
}

func writeBytesAt(file *os.File, offset int64, data []byte) error {
	if _, err := file.Seek(offset, 0); err != nil {
		return err
	}

	_, err := file.Write(data)
	return err
}

func currentDateBytes() [20]byte {
	var result [20]byte
	text := time.Now().Format("2006-01-02 15:04:05")
	copy(result[:], []byte(text))
	return result
}

func permissionBytes(text string) [3]byte {
	var result [3]byte
	copy(result[:], []byte(text))
	return result
}

func stringToFixed12(text string) ([12]byte, error) {
	var result [12]byte

	if len([]byte(text)) > 12 {
		return result, fmt.Errorf("el nombre %s excede 12 bytes", text)
	}

	copy(result[:], []byte(text))

	return result, nil
}
