package commands

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func LOGIN(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"user": true,
		"pass": true,
		"id":   true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("login no recibe banderas sin valor")
	}

	if disk.HasActiveSession() {
		return fmt.Errorf("ya existe una sesión activa; ejecute logout antes de iniciar otra")
	}

	username, ok := cmd.Params["user"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -user")
	}

	password, ok := cmd.Params["pass"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -pass")
	}

	id, ok := cmd.Params["id"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -id")
	}

	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	id = strings.TrimSpace(id)

	if username == "" {
		return fmt.Errorf("-user no puede estar vacío")
	}

	if password == "" {
		return fmt.Errorf("-pass no puede estar vacío")
	}

	if id == "" {
		return fmt.Errorf("-id no puede estar vacío")
	}

	mounted, exists := disk.GetMountedPartitionByID(id)
	if !exists {
		return fmt.Errorf("no existe una partición montada con el id: %s", id)
	}

	file, err := os.OpenFile(mounted.Path, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el disco montado: %w", err)
	}
	defer file.Close()

	sb, err := filesystem.ReadSuperBlock(file, int64(mounted.Start))
	if err != nil {
		return err
	}

	// En nuestro MKFS:
	// Inodo 0 = carpeta raíz /
	// Inodo 1 = archivo users.txt
	usersContent, err := filesystem.ReadFileContentByInode(file, sb, 1)
	if err != nil {
		return fmt.Errorf("no se pudo leer /users.txt: %w", err)
	}

	userRecord, err := filesystem.AuthenticateUser(usersContent, username, password)
	if err != nil {
		return err
	}

	session := disk.Session{
		Active:   true,
		ID:       mounted.ID,
		Username: userRecord.Username,
		UID:      userRecord.ID,
		Group:    userRecord.Group,
		GID:      userRecord.GID,
		Mounted:  mounted,
	}

	if err := disk.StartSession(session); err != nil {
		return err
	}

	fmt.Println("Sesión iniciada correctamente")
	fmt.Println("Usuario:", session.Username)
	fmt.Println("Grupo:", session.Group)
	fmt.Println("UID:", session.UID)
	fmt.Println("GID:", session.GID)
	fmt.Println("ID partición:", session.ID)

	return nil
}

func LOGOUT(cmd analyzer.Command) error {
	if len(cmd.Params) > 0 || len(cmd.Flags) > 0 {
		return fmt.Errorf("logout no recibe parámetros")
	}

	session, err := disk.EndSession()
	if err != nil {
		return err
	}

	fmt.Println("Sesión cerrada correctamente")
	fmt.Println("Usuario:", session.Username)
	fmt.Println("ID partición:", session.ID)

	return nil
}
