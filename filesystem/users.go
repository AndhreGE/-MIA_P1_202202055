package filesystem

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

type UserRecord struct {
	ID       int32
	Type     byte
	Group    string
	Username string
	Password string
	GID      int32
}

func ReadSuperBlock(file *os.File, partitionStart int64) (structs.SuperBlock, error) {
	var sb structs.SuperBlock

	if err := utils.ReadStruct(file, partitionStart, &sb); err != nil {
		return sb, fmt.Errorf("no se pudo leer el SuperBloque: %w", err)
	}

	if sb.SMagic != 0xEF53 {
		return sb, fmt.Errorf("la partición no está formateada como EXT2")
	}

	if sb.SFilesystemType != 2 {
		return sb, fmt.Errorf("el sistema de archivos no es EXT2")
	}

	return sb, nil
}

func ReadInode(file *os.File, sb structs.SuperBlock, inodeIndex int32) (structs.Inode, error) {
	var inode structs.Inode

	if inodeIndex < 0 || inodeIndex >= sb.SInodesCount {
		return inode, fmt.Errorf("índice de inodo fuera de rango: %d", inodeIndex)
	}

	offset := int64(sb.SInodeStart) + int64(inodeIndex)*int64(sb.SInodeSize)

	if err := utils.ReadStruct(file, offset, &inode); err != nil {
		return inode, fmt.Errorf("no se pudo leer el inodo %d: %w", inodeIndex, err)
	}

	return inode, nil
}

func ReadFileContentByInode(file *os.File, sb structs.SuperBlock, inodeIndex int32) (string, error) {
	inode, err := ReadInode(file, sb, inodeIndex)
	if err != nil {
		return "", err
	}

	if inode.IType != '1' {
		return "", fmt.Errorf("el inodo %d no corresponde a un archivo", inodeIndex)
	}

	remaining := int(inode.ISize)
	if remaining <= 0 {
		return "", nil
	}

	var content []byte

	// Por ahora leemos bloques directos.
	// El proyecto usa 12 apuntadores directos antes de los indirectos.
	for i := 0; i < 12 && remaining > 0; i++ {
		blockIndex := inode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
			return "", fmt.Errorf("bloque fuera de rango: %d", blockIndex)
		}

		var block structs.FileBlock

		offset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

		if err := utils.ReadStruct(file, offset, &block); err != nil {
			return "", fmt.Errorf("no se pudo leer el bloque %d: %w", blockIndex, err)
		}

		take := remaining
		if take > len(block.BContent) {
			take = len(block.BContent)
		}

		content = append(content, block.BContent[:take]...)
		remaining -= take
	}

	return string(content), nil
}

func ParseUsers(content string) ([]UserRecord, error) {
	lines := strings.Split(content, "\n")

	groups := make(map[string]int32)
	var users []UserRecord

	// Primera pasada: grupos.
	for _, line := range lines {
		parts := splitUserLine(line)

		if len(parts) == 0 {
			continue
		}

		if len(parts) < 3 {
			return nil, fmt.Errorf("registro inválido en users.txt: %s", line)
		}

		id, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("id inválido en users.txt: %s", parts[0])
		}

		if id == 0 {
			continue
		}

		recordType := strings.ToUpper(parts[1])

		if recordType == "G" {
			if len(parts) != 3 {
				return nil, fmt.Errorf("registro de grupo inválido: %s", line)
			}

			groupName := parts[2]
			groups[groupName] = int32(id)
		}
	}

	// Segunda pasada: usuarios.
	for _, line := range lines {
		parts := splitUserLine(line)

		if len(parts) == 0 {
			continue
		}

		if len(parts) < 3 {
			return nil, fmt.Errorf("registro inválido en users.txt: %s", line)
		}

		id, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("id inválido en users.txt: %s", parts[0])
		}

		if id == 0 {
			continue
		}

		recordType := strings.ToUpper(parts[1])

		if recordType == "U" {
			if len(parts) != 5 {
				return nil, fmt.Errorf("registro de usuario inválido: %s", line)
			}

			groupName := parts[2]
			username := parts[3]
			password := parts[4]

			users = append(users, UserRecord{
				ID:       int32(id),
				Type:     'U',
				Group:    groupName,
				Username: username,
				Password: password,
				GID:      groups[groupName],
			})
		}
	}

	return users, nil
}

func AuthenticateUser(content string, username string, password string) (UserRecord, error) {
	users, err := ParseUsers(content)
	if err != nil {
		return UserRecord{}, err
	}

	userExists := false

	for _, user := range users {
		if user.Username == username {
			userExists = true

			if user.Password == password {
				return user, nil
			}
		}
	}

	if !userExists {
		return UserRecord{}, fmt.Errorf("el usuario no existe")
	}

	return UserRecord{}, fmt.Errorf("autenticación fallida")
}

func splitUserLine(line string) []string {
	line = strings.TrimSpace(line)

	if line == "" {
		return nil
	}

	rawParts := strings.Split(line, ",")
	parts := make([]string, 0, len(rawParts))

	for _, part := range rawParts {
		parts = append(parts, strings.TrimSpace(part))
	}

	return parts
}
