package commands

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func MKUSR(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"user": true,
		"pass": true,
		"grp":  true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("mkusr no recibe banderas sin valor")
	}

	session, active := disk.GetCurrentSession()
	if !active {
		return fmt.Errorf("no existe una sesión activa; debe iniciar sesión primero")
	}

	if session.Username != "root" {
		return fmt.Errorf("solo el usuario root puede ejecutar mkusr")
	}

	username, ok := cmd.Params["user"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -user")
	}

	password, ok := cmd.Params["pass"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -pass")
	}

	groupName, ok := cmd.Params["grp"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -grp")
	}

	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	groupName = strings.TrimSpace(groupName)

	if username == "" {
		return fmt.Errorf("-user no puede estar vacío")
	}

	if password == "" {
		return fmt.Errorf("-pass no puede estar vacío")
	}

	if groupName == "" {
		return fmt.Errorf("-grp no puede estar vacío")
	}

	if len([]byte(username)) > 10 {
		return fmt.Errorf("-user no puede tener más de 10 caracteres")
	}

	if len([]byte(password)) > 10 {
		return fmt.Errorf("-pass no puede tener más de 10 caracteres")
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

	newContent, newID, err := filesystem.AddUserToUsersContent(usersContent, username, password, groupName)
	if err != nil {
		return err
	}

	_, err = filesystem.WriteFileContentByInode(file, int64(session.Mounted.Start), sb, 1, newContent)
	if err != nil {
		return fmt.Errorf("no se pudo actualizar /users.txt: %w", err)
	}

	fmt.Println("Usuario creado correctamente")
	fmt.Println("UID:", newID)
	fmt.Println("Usuario:", username)
	fmt.Println("Grupo:", groupName)

	return nil
}

func RMUSR(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"user": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("rmusr no recibe banderas sin valor")
	}

	session, active := disk.GetCurrentSession()
	if !active {
		return fmt.Errorf("no existe una sesión activa; debe iniciar sesión primero")
	}

	if session.Username != "root" {
		return fmt.Errorf("solo el usuario root puede ejecutar rmusr")
	}

	username, ok := cmd.Params["user"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -user")
	}

	username = strings.TrimSpace(username)

	if username == "" {
		return fmt.Errorf("-user no puede estar vacío")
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

	newContent, err := filesystem.RemoveUserFromUsersContent(usersContent, username)
	if err != nil {
		return err
	}

	_, err = filesystem.WriteFileContentByInode(file, int64(session.Mounted.Start), sb, 1, newContent)
	if err != nil {
		return fmt.Errorf("no se pudo actualizar /users.txt: %w", err)
	}

	fmt.Println("Usuario eliminado correctamente")
	fmt.Println("Usuario:", username)

	return nil
}
