package filesystem

import (
	"fmt"
	"strconv"
	"strings"
)

func AddUserToUsersContent(content string, username string, password string, groupName string) (string, int32, error) {
	groups, err := ParseGroups(content)
	if err != nil {
		return "", 0, err
	}

	groupExists := false

	for _, group := range groups {
		if group.Active && group.Name == groupName {
			groupExists = true
			break
		}
	}

	if !groupExists {
		return "", 0, fmt.Errorf("el grupo no existe o está eliminado: %s", groupName)
	}

	users, err := ParseUsers(content)
	if err != nil {
		return "", 0, err
	}

	for _, user := range users {
		if user.Username == username {
			return "", 0, fmt.Errorf("el usuario ya existe: %s", username)
		}
	}

	newID := nextUserID(content)

	content = ensureFinalNewLine(content)
	content += fmt.Sprintf("%d,U,%s,%s,%s\n", newID, groupName, username, password)

	return content, newID, nil
}

func RemoveUserFromUsersContent(content string, username string) (string, error) {
	if username == "root" {
		return "", fmt.Errorf("no se puede eliminar el usuario root")
	}

	lines := strings.Split(content, "\n")
	found := false

	for i, line := range lines {
		parts := splitUserLine(line)

		if len(parts) == 0 {
			continue
		}

		if len(parts) < 3 {
			return "", fmt.Errorf("registro inválido en users.txt: %s", line)
		}

		recordType := strings.ToUpper(parts[1])

		if recordType != "U" {
			continue
		}

		if len(parts) != 5 {
			return "", fmt.Errorf("registro de usuario inválido: %s", line)
		}

		id, err := strconv.Atoi(parts[0])
		if err != nil {
			return "", fmt.Errorf("id de usuario inválido: %s", parts[0])
		}

		if id != 0 && parts[3] == username {
			parts[0] = "0"
			lines[i] = strings.Join(parts, ",")
			found = true
			break
		}
	}

	if !found {
		return "", fmt.Errorf("el usuario no existe o ya está eliminado: %s", username)
	}

	return normalizeUsersLines(lines), nil
}

func nextUserID(content string) int32 {
	lines := strings.Split(content, "\n")
	var maxID int32 = 0

	for _, line := range lines {
		parts := splitUserLine(line)

		if len(parts) == 0 {
			continue
		}

		if len(parts) != 5 {
			continue
		}

		if strings.ToUpper(parts[1]) != "U" {
			continue
		}

		id, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}

		if int32(id) > maxID {
			maxID = int32(id)
		}
	}

	return maxID + 1
}
