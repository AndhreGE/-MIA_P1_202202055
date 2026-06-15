package filesystem

import (
	"fmt"
	"os"
	pathpkg "path"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

func FindInodeByPath(file *os.File, sb structs.SuperBlock, route string) (int32, structs.Inode, error) {
	route = strings.TrimSpace(route)

	if route == "" {
		return -1, structs.Inode{}, fmt.Errorf("la ruta no puede estar vacía")
	}

	if !strings.HasPrefix(route, "/") {
		return -1, structs.Inode{}, fmt.Errorf("la ruta debe iniciar con /")
	}

	cleanRoute := pathpkg.Clean(route)

	if cleanRoute == "/" {
		rootInode, err := ReadInode(file, sb, 0)
		if err != nil {
			return -1, structs.Inode{}, err
		}

		return 0, rootInode, nil
	}

	parts := strings.Split(strings.Trim(cleanRoute, "/"), "/")

	currentInodeIndex := int32(0)

	for _, part := range parts {
		currentInode, err := ReadInode(file, sb, currentInodeIndex)
		if err != nil {
			return -1, structs.Inode{}, err
		}

		if currentInode.IType != '0' {
			return -1, structs.Inode{}, fmt.Errorf("la ruta contiene un archivo antes del final: %s", part)
		}

		nextInodeIndex, found, err := findEntryInFolder(file, sb, currentInode, part)
		if err != nil {
			return -1, structs.Inode{}, err
		}

		if !found {
			return -1, structs.Inode{}, fmt.Errorf("no existe la ruta: %s", route)
		}

		currentInodeIndex = nextInodeIndex
	}

	finalInode, err := ReadInode(file, sb, currentInodeIndex)
	if err != nil {
		return -1, structs.Inode{}, err
	}

	return currentInodeIndex, finalInode, nil
}

func findEntryInFolder(file *os.File, sb structs.SuperBlock, folderInode structs.Inode, name string) (int32, bool, error) {
	for i := 0; i < 12; i++ {
		blockIndex := folderInode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
			return -1, false, fmt.Errorf("bloque de carpeta fuera de rango: %d", blockIndex)
		}

		var folderBlock structs.FolderBlock

		blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

		if err := utils.ReadStruct(file, blockOffset, &folderBlock); err != nil {
			return -1, false, fmt.Errorf("no se pudo leer el bloque de carpeta %d: %w", blockIndex, err)
		}

		for _, content := range folderBlock.BContent {
			entryName := fixed12ToString(content.BName)

			if entryName == "" {
				continue
			}

			if content.BInodo == -1 {
				continue
			}

			if entryName == name {
				return content.BInodo, true, nil
			}
		}
	}

	return -1, false, nil
}

func fixed12ToString(data [12]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}
