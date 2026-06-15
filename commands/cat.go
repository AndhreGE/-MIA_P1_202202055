package commands

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

type catFileParam struct {
	Index int
	Route string
	Key   string
}

func CAT(cmd analyzer.Command) error {
	if len(cmd.Flags) > 0 {
		return fmt.Errorf("cat no recibe banderas sin valor")
	}

	session, active := disk.GetCurrentSession()
	if !active {
		return fmt.Errorf("no existe una sesión activa; debe iniciar sesión primero")
	}

	files, err := parseCatFiles(cmd.Params)
	if err != nil {
		return err
	}

	if len(files) == 0 {
		return fmt.Errorf("falta al menos un parámetro -fileN")
	}

	file, err := os.OpenFile(session.Mounted.Path, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el disco montado: %w", err)
	}
	defer file.Close()

	sb, err := filesystem.ReadSuperBlock(file, int64(session.Mounted.Start))
	if err != nil {
		return err
	}

	for i, fileParam := range files {
		inodeIndex, inode, err := filesystem.FindInodeByPath(file, sb, fileParam.Route)
		if err != nil {
			return fmt.Errorf("%s: %w", fileParam.Route, err)
		}

		if inode.IType != '1' {
			return fmt.Errorf("%s no es un archivo", fileParam.Route)
		}

		if !filesystem.HasReadPermission(inode, session.Username, session.UID, session.GID) {
			return fmt.Errorf("no tiene permiso de lectura sobre el archivo: %s", fileParam.Route)
		}

		content, err := filesystem.ReadFileContentByInode(file, sb, inodeIndex)
		if err != nil {
			return fmt.Errorf("no se pudo leer %s: %w", fileParam.Route, err)
		}

		fmt.Print(content)

		if !strings.HasSuffix(content, "\n") {
			fmt.Println()
		}

		if i < len(files)-1 {
			fmt.Println()
		}
	}

	return nil
}

func parseCatFiles(params map[string]string) ([]catFileParam, error) {
	var files []catFileParam

	for key, value := range params {
		keyLower := strings.ToLower(strings.TrimSpace(key))

		if keyLower == "file" {
			files = append(files, catFileParam{
				Index: 1,
				Route: strings.TrimSpace(value),
				Key:   keyLower,
			})

			continue
		}

		if !strings.HasPrefix(keyLower, "file") {
			return nil, fmt.Errorf("parámetro no reconocido para cat: -%s", key)
		}

		numberText := strings.TrimPrefix(keyLower, "file")

		if numberText == "" {
			return nil, fmt.Errorf("parámetro inválido: -%s", key)
		}

		number, err := strconv.Atoi(numberText)
		if err != nil || number <= 0 {
			return nil, fmt.Errorf("parámetro inválido: -%s", key)
		}

		files = append(files, catFileParam{
			Index: number,
			Route: strings.TrimSpace(value),
			Key:   keyLower,
		})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Index < files[j].Index
	})

	for _, fileParam := range files {
		if fileParam.Route == "" {
			return nil, fmt.Errorf("el parámetro -%s no puede estar vacío", fileParam.Key)
		}
	}

	return files, nil
}
