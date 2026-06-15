package filesystem

import (
	"fmt"
	"strconv"
	"strings"
)

func ChangeUserGroupInUsersContent(content string, username string, newGroup string) (string, error) {
	groups, err := ParseGroups(content)
	if err != nil {
		return "", err
	}

	groupExists := false

	for _, group := range groups {
		if group.Active && group.Name == newGroup {
			groupExists = true
			break
		}
	}

	if !groupExists {
		return "", fmt.Errorf("el grupo no existe o está eliminado: %s", newGroup)
	}

	lines := strings.Split(content, "\n")
	foundUser := false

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
			parts[2] = newGroup
			lines[i] = strings.Join(parts, ",")
			foundUser = true
			break
		}
	}

	if !foundUser {
		return "", fmt.Errorf("el usuario no existe o está eliminado: %s", username)
	}

	return normalizeUsersLines(lines), nil
}
