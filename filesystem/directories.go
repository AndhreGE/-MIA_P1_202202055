package filesystem

import (
	"fmt"
	"os"
	pathpkg "path"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

func CreateDirectoryPath(
	file *os.File,
	partitionStart int64,
	sb structs.SuperBlock,
	route string,
	uid int32,
	gid int32,
	username string,
	recursive bool,
) (structs.SuperBlock, error) {
	route = strings.TrimSpace(route)

	if route == "" {
		return sb, fmt.Errorf("la ruta no puede estar vacía")
	}

	if !strings.HasPrefix(route, "/") {
		return sb, fmt.Errorf("la ruta debe iniciar con /")
	}

	cleanRoute := pathpkg.Clean(route)

	if cleanRoute == "/" {
		return sb, fmt.Errorf("la carpeta raíz ya existe")
	}

	parts := strings.Split(strings.Trim(cleanRoute, "/"), "/")

	currentInodeIndex := int32(0)

	for i, part := range parts {
		if part == "" {
			continue
		}

		if len([]byte(part)) > 12 {
			return sb, fmt.Errorf("el nombre de carpeta %s excede 12 bytes", part)
		}

		currentInode, err := ReadInode(file, sb, currentInodeIndex)
		if err != nil {
			return sb, err
		}

		if currentInode.IType != '0' {
			return sb, fmt.Errorf("un componente de la ruta no es carpeta: %s", part)
		}

		nextInodeIndex, found, err := findEntryInFolder(file, sb, currentInode, part)
		if err != nil {
			return sb, err
		}

		isLast := i == len(parts)-1

		if found {
			existingInode, err := ReadInode(file, sb, nextInodeIndex)
			if err != nil {
				return sb, err
			}

			if existingInode.IType != '0' {
				return sb, fmt.Errorf("ya existe un archivo con el nombre: %s", part)
			}

			if isLast && !recursive {
				return sb, fmt.Errorf("la carpeta ya existe: %s", cleanRoute)
			}

			currentInodeIndex = nextInodeIndex
			continue
		}

		if !recursive && !isLast {
			return sb, fmt.Errorf("no existe la carpeta padre: %s", part)
		}

		if !HasWritePermission(currentInode, username, uid, gid) {
			return sb, fmt.Errorf("no tiene permiso de escritura sobre la carpeta padre")
		}

		sb, nextInodeIndex, err = createSingleDirectory(
			file,
			partitionStart,
			sb,
			currentInodeIndex,
			currentInode,
			part,
			uid,
			gid,
		)

		if err != nil {
			return sb, err
		}

		currentInodeIndex = nextInodeIndex
	}

	return sb, nil
}

func createSingleDirectory(
	file *os.File,
	partitionStart int64,
	sb structs.SuperBlock,
	parentInodeIndex int32,
	parentInode structs.Inode,
	name string,
	uid int32,
	gid int32,
) (structs.SuperBlock, int32, error) {
	inodeBitmap, err := readBitmap(file, int64(sb.SBmInodeStart), int(sb.SInodesCount))
	if err != nil {
		return sb, -1, fmt.Errorf("no se pudo leer el bitmap de inodos: %w", err)
	}

	blockBitmap, err := readBitmap(file, int64(sb.SBmBlockStart), int(sb.SBlocksCount))
	if err != nil {
		return sb, -1, fmt.Errorf("no se pudo leer el bitmap de bloques: %w", err)
	}

	newInodeIndex, err := allocateBlock(inodeBitmap)
	if err != nil {
		return sb, -1, fmt.Errorf("no hay inodos libres disponibles")
	}

	newBlockIndex, err := allocateBlock(blockBitmap)
	if err != nil {
		return sb, -1, fmt.Errorf("no hay bloques libres disponibles")
	}

	parentInode, err = addEntryToFolder(file, sb, parentInode, name, newInodeIndex, blockBitmap)
	if err != nil {
		return sb, -1, err
	}

	now := currentDateBytesFS()

	parentInode.IMtime = now
	parentInode.IAtime = now

	newFolderInode := structs.NewEmptyInode()
	newFolderInode.IUid = uid
	newFolderInode.IGid = gid
	newFolderInode.ISize = 0
	newFolderInode.IAtime = now
	newFolderInode.ICtime = now
	newFolderInode.IMtime = now
	newFolderInode.IBlock[0] = newBlockIndex
	newFolderInode.IType = '0'
	newFolderInode.IPerm = permissionBytesFS("664")

	newFolderBlock := structs.NewFolderBlock()

	dotName, err := stringToFixed12FS(".")
	if err != nil {
		return sb, -1, err
	}

	dotDotName, err := stringToFixed12FS("..")
	if err != nil {
		return sb, -1, err
	}

	newFolderBlock.BContent[0].BName = dotName
	newFolderBlock.BContent[0].BInodo = newInodeIndex

	newFolderBlock.BContent[1].BName = dotDotName
	newFolderBlock.BContent[1].BInodo = parentInodeIndex

	if err := WriteInode(file, sb, parentInodeIndex, parentInode); err != nil {
		return sb, -1, err
	}

	if err := WriteInode(file, sb, newInodeIndex, newFolderInode); err != nil {
		return sb, -1, err
	}

	newFolderBlockOffset := int64(sb.SBlockStart) + int64(newBlockIndex)*int64(sb.SBlockSize)

	if err := utils.WriteStruct(file, newFolderBlockOffset, &newFolderBlock); err != nil {
		return sb, -1, fmt.Errorf("no se pudo escribir el bloque de carpeta: %w", err)
	}

	sb.SFreeInodesCount = int32(countFreeBitmap(inodeBitmap))
	sb.SFreeBlocksCount = int32(countFreeBitmap(blockBitmap))
	sb.SFirstIno = firstFreeBitmapIndex(inodeBitmap)
	sb.SFirstBlo = firstFreeBitmapIndex(blockBitmap)

	if err := writeBitmap(file, int64(sb.SBmInodeStart), inodeBitmap); err != nil {
		return sb, -1, fmt.Errorf("no se pudo escribir el bitmap de inodos: %w", err)
	}

	if err := writeBitmap(file, int64(sb.SBmBlockStart), blockBitmap); err != nil {
		return sb, -1, fmt.Errorf("no se pudo escribir el bitmap de bloques: %w", err)
	}

	if err := utils.WriteStruct(file, partitionStart, &sb); err != nil {
		return sb, -1, fmt.Errorf("no se pudo actualizar el SuperBloque: %w", err)
	}

	return sb, newInodeIndex, nil
}

func addEntryToFolder(
	file *os.File,
	sb structs.SuperBlock,
	parentInode structs.Inode,
	name string,
	childInodeIndex int32,
	blockBitmap []byte,
) (structs.Inode, error) {
	entryName, err := stringToFixed12FS(name)
	if err != nil {
		return parentInode, err
	}

	for i := 0; i < 12; i++ {
		blockIndex := parentInode.IBlock[i]

		if blockIndex == -1 {
			newBlockIndex, err := allocateBlock(blockBitmap)
			if err != nil {
				return parentInode, fmt.Errorf("no hay bloques libres para expandir la carpeta padre")
			}

			parentInode.IBlock[i] = newBlockIndex
			blockIndex = newBlockIndex

			newFolderBlock := structs.NewFolderBlock()
			newFolderBlock.BContent[0].BName = entryName
			newFolderBlock.BContent[0].BInodo = childInodeIndex

			blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

			if err := utils.WriteStruct(file, blockOffset, &newFolderBlock); err != nil {
				return parentInode, fmt.Errorf("no se pudo escribir nuevo bloque de carpeta padre: %w", err)
			}

			return parentInode, nil
		}

		if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
			return parentInode, fmt.Errorf("bloque de carpeta fuera de rango: %d", blockIndex)
		}

		var folderBlock structs.FolderBlock

		blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

		if err := utils.ReadStruct(file, blockOffset, &folderBlock); err != nil {
			return parentInode, fmt.Errorf("no se pudo leer bloque de carpeta padre: %w", err)
		}

		for j := 0; j < 4; j++ {
			if folderBlock.BContent[j].BInodo == -1 || fixed12ToString(folderBlock.BContent[j].BName) == "" {
				folderBlock.BContent[j].BName = entryName
				folderBlock.BContent[j].BInodo = childInodeIndex

				if err := utils.WriteStruct(file, blockOffset, &folderBlock); err != nil {
					return parentInode, fmt.Errorf("no se pudo actualizar bloque de carpeta padre: %w", err)
				}

				return parentInode, nil
			}
		}
	}

	return parentInode, fmt.Errorf("la carpeta padre no tiene espacio para más entradas directas")
}

func stringToFixed12FS(text string) ([12]byte, error) {
	var result [12]byte

	if len([]byte(text)) > 12 {
		return result, fmt.Errorf("el nombre %s excede 12 bytes", text)
	}

	copy(result[:], []byte(text))

	return result, nil
}

func permissionBytesFS(text string) [3]byte {
	var result [3]byte
	copy(result[:], []byte(text))
	return result
}
