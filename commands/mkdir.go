package commands

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func MKDIR(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"path": true,
	}); err != nil {
		return err
	}

	for flag := range cmd.Flags {
		if flag != "p" {
			return fmt.Errorf("bandera no reconocida para mkdir: -%s", flag)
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

	recursive := cmd.Flags["p"]

	file, err := os.OpenFile(session.Mounted.Path, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el disco montado: %w", err)
	}
	defer file.Close()

	sb, err := filesystem.ReadSuperBlock(file, int64(session.Mounted.Start))
	if err != nil {
		return err
	}

	_, err = filesystem.CreateDirectoryPath(
		file,
		int64(session.Mounted.Start),
		sb,
		path,
		session.UID,
		session.GID,
		session.Username,
		recursive,
	)

	if err != nil {
		return err
	}

	fmt.Println("Carpeta creada correctamente")
	fmt.Println("Ruta:", path)

	return nil
}
