package filesystem

import (
	"fmt"
	"strconv"
	"strings"
)

type GroupRecord struct {
	ID     int32
	Name   string
	Active bool
}

func ParseGroups(content string) ([]GroupRecord, error) {
	lines := strings.Split(content, "\n")
	var groups []GroupRecord

	for _, line := range lines {
		parts := splitUserLine(line)

		if len(parts) == 0 {
			continue
		}

		if len(parts) < 3 {
			return nil, fmt.Errorf("registro inválido en users.txt: %s", line)
		}

		recordType := strings.ToUpper(parts[1])

		if recordType != "G" {
			continue
		}

		id, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("id de grupo inválido: %s", parts[0])
		}

		if len(parts) != 3 {
			return nil, fmt.Errorf("registro de grupo inválido: %s", line)
		}

		groups = append(groups, GroupRecord{
			ID:     int32(id),
			Name:   parts[2],
			Active: id != 0,
		})
	}

	return groups, nil
}

func AddGroupToUsersContent(content string, groupName string) (string, int32, error) {
	groups, err := ParseGroups(content)
	if err != nil {
		return "", 0, err
	}

	for _, group := range groups {
		if group.Active && group.Name == groupName {
			return "", 0, fmt.Errorf("el grupo ya existe: %s", groupName)
		}
	}

	newID := nextGroupID(groups)

	content = ensureFinalNewLine(content)
	content += fmt.Sprintf("%d,G,%s\n", newID, groupName)

	return content, newID, nil
}

func RemoveGroupFromUsersContent(content string, groupName string) (string, error) {
	if groupName == "root" {
		return "", fmt.Errorf("no se puede eliminar el grupo root")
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

		if recordType != "G" {
			continue
		}

		id, err := strconv.Atoi(parts[0])
		if err != nil {
			return "", fmt.Errorf("id de grupo inválido: %s", parts[0])
		}

		if id != 0 && parts[2] == groupName {
			parts[0] = "0"
			lines[i] = strings.Join(parts, ",")
			found = true
			break
		}
	}

	if !found {
		return "", fmt.Errorf("el grupo no existe o ya está eliminado: %s", groupName)
	}

	return normalizeUsersLines(lines), nil
}

func nextGroupID(groups []GroupRecord) int32 {
	var maxID int32 = 0

	for _, group := range groups {
		if group.ID > maxID {
			maxID = group.ID
		}
	}

	return maxID + 1
}

func ensureFinalNewLine(content string) string {
	content = strings.TrimRight(content, "\x00")

	if content == "" {
		return ""
	}

	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}

	return content
}

func normalizeUsersLines(lines []string) string {
	var cleaned []string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line != "" {
			cleaned = append(cleaned, line)
		}
	}

	if len(cleaned) == 0 {
		return ""
	}

	return strings.Join(cleaned, "\n") + "\n"
}
