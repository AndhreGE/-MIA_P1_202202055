package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"proyecto1/analyzer"
)

func RMDisk(cmd analyzer.Command, reader *bufio.Reader) error {
	if err := validateParams(cmd, map[string]bool{
		"path": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("rmdisk no recibe banderas sin valor")
	}

	path, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("el disco no existe: %s", path)
	}

	fmt.Printf("¿Está seguro de eliminar el disco %s? [s/n]: ", path)

	answer, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("no se pudo leer la confirmación")
	}

	answer = strings.ToLower(strings.TrimSpace(answer))

	if answer != "s" && answer != "si" && answer != "sí" && answer != "y" && answer != "yes" {
		fmt.Println("Operación cancelada")
		return nil
	}

	if err := os.Remove(path); err != nil {
		return fmt.Errorf("no se pudo eliminar el disco: %w", err)
	}

	fmt.Println("Disco eliminado correctamente")

	return nil
}
