package commands

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func MKFILE(cmd analyzer.Command, reader *bufio.Reader) error {
	if err := validateParams(cmd, map[string]bool{
		"path": true,
		"size": true,
		"cont": true,
	}); err != nil {
		return err
	}

	for flag := range cmd.Flags {
		if flag != "r" {
			return fmt.Errorf("bandera no reconocida para mkfile: -%s", flag)
		}
	}

	session, active := disk.GetCurrentSession()
	if !active {
		return fmt.Errorf("no existe una sesión activa; debe iniciar sesión primero")
	}

	path, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	path = strings.TrimSpace(path)

	if path == "" {
		return fmt.Errorf("-path no puede estar vacío")
	}

	content, err := buildMKFileContent(cmd)
	if err != nil {
		return err
	}

	recursive := cmd.Flags["r"]

	file, err := os.OpenFile(session.Mounted.Path, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el disco montado: %w", err)
	}
	defer file.Close()

	sb, err := filesystem.ReadSuperBlock(file, int64(session.Mounted.Start))
	if err != nil {
		return err
	}

	overwrite := false

	_, existingInode, findErr := filesystem.FindInodeByPath(file, sb, path)
	if findErr == nil {
		if existingInode.IType == '0' {
			return fmt.Errorf("ya existe una carpeta con esa ruta: %s", path)
		}

		fmt.Printf("El archivo %s ya existe. ¿Desea sobrescribirlo? [s/n]: ", path)

		answer, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("no se pudo leer la confirmación")
		}

		answer = strings.ToLower(strings.TrimSpace(answer))

		if answer != "s" && answer != "si" && answer != "sí" && answer != "y" && answer != "yes" {
			fmt.Println("Operación cancelada")
			return nil
		}

		overwrite = true
	}

	_, created, err := filesystem.CreateFilePath(
		file,
		int64(session.Mounted.Start),
		sb,
		path,
		content,
		session.UID,
		session.GID,
		session.Username,
		recursive,
		overwrite,
	)

	if err != nil {
		return err
	}

	if created {
		fmt.Println("Archivo creado correctamente")
	} else {
		fmt.Println("Archivo sobrescrito correctamente")
	}

	fmt.Println("Ruta:", path)
	fmt.Println("Tamaño:", len([]byte(content)), "bytes")

	return nil
}

func buildMKFileContent(cmd analyzer.Command) (string, error) {
	if contPath, ok := cmd.Params["cont"]; ok {
		contPath = strings.TrimSpace(contPath)

		if contPath == "" {
			return "", fmt.Errorf("-cont no puede estar vacío")
		}

		data, err := os.ReadFile(contPath)
		if err != nil {
			return "", fmt.Errorf("no se pudo leer el archivo indicado en -cont: %w", err)
		}

		return string(data), nil
	}

	sizeText := strings.TrimSpace(cmd.Params["size"])

	if sizeText == "" {
		return "", nil
	}

	size, err := strconv.Atoi(sizeText)
	if err != nil {
		return "", fmt.Errorf("-size debe ser un número entero")
	}

	if size < 0 {
		return "", fmt.Errorf("-size no puede ser negativo")
	}

	return generateNumericContent(size), nil
}

func generateNumericContent(size int) string {
	if size <= 0 {
		return ""
	}

	var builder strings.Builder

	for i := 0; i < size; i++ {
		digit := byte('0' + (i % 10))
		builder.WriteByte(digit)
	}

	return builder.String()
}
