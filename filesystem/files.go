package filesystem

import (
	"fmt"
	"os"
	pathpkg "path"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

func CreateFilePath(
	file *os.File,
	partitionStart int64,
	sb structs.SuperBlock,
	route string,
	content string,
	uid int32,
	gid int32,
	username string,
	recursive bool,
	overwrite bool,
) (structs.SuperBlock, bool, error) {
	route = strings.TrimSpace(route)

	if route == "" {
		return sb, false, fmt.Errorf("la ruta no puede estar vacía")
	}

	if !strings.HasPrefix(route, "/") {
		return sb, false, fmt.Errorf("la ruta debe iniciar con /")
	}

	cleanRoute := pathpkg.Clean(route)

	if cleanRoute == "/" {
		return sb, false, fmt.Errorf("no se puede crear un archivo con ruta raíz")
	}

	fileName := pathpkg.Base(cleanRoute)
	parentRoute := pathpkg.Dir(cleanRoute)

	if parentRoute == "." {
		parentRoute = "/"
	}

	if len([]byte(fileName)) > 12 {
		return sb, false, fmt.Errorf("el nombre del archivo %s excede 12 bytes", fileName)
	}

	if recursive && parentRoute != "/" {
		var err error

		sb, err = CreateDirectoryPath(
			file,
			partitionStart,
			sb,
			parentRoute,
			uid,
			gid,
			username,
			true,
		)

		if err != nil {
			return sb, false, err
		}
	}

	parentInodeIndex, parentInode, err := FindInodeByPath(file, sb, parentRoute)
	if err != nil {
		return sb, false, fmt.Errorf("no existe la carpeta padre: %s", parentRoute)
	}

	if parentInode.IType != '0' {
		return sb, false, fmt.Errorf("la ruta padre no corresponde a una carpeta")
	}

	existingInodeIndex, found, err := findEntryInFolder(file, sb, parentInode, fileName)
	if err != nil {
		return sb, false, err
	}

	if found {
		existingInode, err := ReadInode(file, sb, existingInodeIndex)
		if err != nil {
			return sb, false, err
		}

		if existingInode.IType != '1' {
			return sb, false, fmt.Errorf("ya existe una carpeta con el nombre: %s", fileName)
		}

		if !overwrite {
			return sb, false, fmt.Errorf("el archivo ya existe: %s", cleanRoute)
		}

		if !HasWritePermission(existingInode, username, uid, gid) {
			return sb, false, fmt.Errorf("no tiene permiso de escritura sobre el archivo: %s", cleanRoute)
		}

		updatedSB, err := WriteFileContentByInode(file, partitionStart, sb, existingInodeIndex, content)
		if err != nil {
			return sb, false, err
		}

		return updatedSB, false, nil
	}

	if !HasWritePermission(parentInode, username, uid, gid) {
		return sb, false, fmt.Errorf("no tiene permiso de escritura sobre la carpeta padre")
	}

	inodeBitmap, err := readBitmap(file, int64(sb.SBmInodeStart), int(sb.SInodesCount))
	if err != nil {
		return sb, false, fmt.Errorf("no se pudo leer el bitmap de inodos: %w", err)
	}

	blockBitmap, err := readBitmap(file, int64(sb.SBmBlockStart), int(sb.SBlocksCount))
	if err != nil {
		return sb, false, fmt.Errorf("no se pudo leer el bitmap de bloques: %w", err)
	}

	newInodeIndex, err := allocateBlock(inodeBitmap)
	if err != nil {
		return sb, false, fmt.Errorf("no hay inodos libres disponibles")
	}

	parentInode, err = addEntryToFolder(file, sb, parentInode, fileName, newInodeIndex, blockBitmap)
	if err != nil {
		return sb, false, err
	}

	now := currentDateBytesFS()

	parentInode.IMtime = now
	parentInode.IAtime = now

	newFileInode := structs.NewEmptyInode()
	newFileInode.IUid = uid
	newFileInode.IGid = gid
	newFileInode.ISize = 0
	newFileInode.IAtime = now
	newFileInode.ICtime = now
	newFileInode.IMtime = now
	newFileInode.IType = '1'
	newFileInode.IPerm = permissionBytesFS("664")

	if err := WriteInode(file, sb, parentInodeIndex, parentInode); err != nil {
		return sb, false, err
	}

	if err := WriteInode(file, sb, newInodeIndex, newFileInode); err != nil {
		return sb, false, err
	}

	sb.SFreeInodesCount = int32(countFreeBitmap(inodeBitmap))
	sb.SFreeBlocksCount = int32(countFreeBitmap(blockBitmap))
	sb.SFirstIno = firstFreeBitmapIndex(inodeBitmap)
	sb.SFirstBlo = firstFreeBitmapIndex(blockBitmap)

	if err := writeBitmap(file, int64(sb.SBmInodeStart), inodeBitmap); err != nil {
		return sb, false, fmt.Errorf("no se pudo escribir el bitmap de inodos: %w", err)
	}

	if err := writeBitmap(file, int64(sb.SBmBlockStart), blockBitmap); err != nil {
		return sb, false, fmt.Errorf("no se pudo escribir el bitmap de bloques: %w", err)
	}

	if err := utils.WriteStruct(file, partitionStart, &sb); err != nil {
		return sb, false, fmt.Errorf("no se pudo actualizar el SuperBloque: %w", err)
	}

	updatedSB, err := WriteFileContentByInode(file, partitionStart, sb, newInodeIndex, content)
	if err != nil {
		return sb, false, err
	}

	return updatedSB, true, nil
}
