package commands

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/filesystem"
)

func MKGRP(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"name": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("mkgrp no recibe banderas sin valor")
	}

	session, active := disk.GetCurrentSession()
	if !active {
		return fmt.Errorf("no existe una sesión activa; debe iniciar sesión primero")
	}

	if session.Username != "root" {
		return fmt.Errorf("solo el usuario root puede ejecutar mkgrp")
	}

	name, ok := cmd.Params["name"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -name")
	}

	name = strings.TrimSpace(name)

	if name == "" {
		return fmt.Errorf("-name no puede estar vacío")
	}

	if len([]byte(name)) > 10 {
		return fmt.Errorf("-name no puede tener más de 10 caracteres")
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

	newContent, newID, err := filesystem.AddGroupToUsersContent(usersContent, name)
	if err != nil {
		return err
	}

	_, err = filesystem.WriteFileContentByInode(file, int64(session.Mounted.Start), sb, 1, newContent)
	if err != nil {
		return fmt.Errorf("no se pudo actualizar /users.txt: %w", err)
	}

	fmt.Println("Grupo creado correctamente")
	fmt.Println("GID:", newID)
	fmt.Println("Nombre:", name)

	return nil
}

func RMGRP(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"name": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("rmgrp no recibe banderas sin valor")
	}

	session, active := disk.GetCurrentSession()
	if !active {
		return fmt.Errorf("no existe una sesión activa; debe iniciar sesión primero")
	}

	if session.Username != "root" {
		return fmt.Errorf("solo el usuario root puede ejecutar rmgrp")
	}

	name, ok := cmd.Params["name"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -name")
	}

	name = strings.TrimSpace(name)

	if name == "" {
		return fmt.Errorf("-name no puede estar vacío")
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

	newContent, err := filesystem.RemoveGroupFromUsersContent(usersContent, name)
	if err != nil {
		return err
	}

	_, err = filesystem.WriteFileContentByInode(file, int64(session.Mounted.Start), sb, 1, newContent)
	if err != nil {
		return fmt.Errorf("no se pudo actualizar /users.txt: %w", err)
	}

	fmt.Println("Grupo eliminado correctamente")
	fmt.Println("Nombre:", name)

	return nil
}
