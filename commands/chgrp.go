package commands

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func CHGRP(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"user": true,
		"grp":  true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("chgrp no recibe banderas sin valor")
	}

	session, active := disk.GetCurrentSession()
	if !active {
		return fmt.Errorf("no existe una sesión activa; debe iniciar sesión primero")
	}

	if session.Username != "root" {
		return fmt.Errorf("solo el usuario root puede ejecutar chgrp")
	}

	username, ok := cmd.Params["user"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -user")
	}

	groupName, ok := cmd.Params["grp"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -grp")
	}

	username = strings.TrimSpace(username)
	groupName = strings.TrimSpace(groupName)

	if username == "" {
		return fmt.Errorf("-user no puede estar vacío")
	}

	if groupName == "" {
		return fmt.Errorf("-grp no puede estar vacío")
	}

	if len([]byte(username)) > 10 {
		return fmt.Errorf("-user no puede tener más de 10 caracteres")
	}

	if len([]byte(groupName)) > 10 {
		return fmt.Errorf("-grp no puede tener más de 10 caracteres")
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

	usersContent, err := filesystem.ReadFileContentByInode(file, sb, 1)
	if err != nil {
		return fmt.Errorf("no se pudo leer /users.txt: %w", err)
	}

	newContent, err := filesystem.ChangeUserGroupInUsersContent(usersContent, username, groupName)
	if err != nil {
		return err
	}

	_, err = filesystem.WriteFileContentByInode(file, int64(session.Mounted.Start), sb, 1, newContent)
	if err != nil {
		return fmt.Errorf("no se pudo actualizar /users.txt: %w", err)
	}

	fmt.Println("Grupo del usuario actualizado correctamente")
	fmt.Println("Usuario:", username)
	fmt.Println("Nuevo grupo:", groupName)

	return nil
}
