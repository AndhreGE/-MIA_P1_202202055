package commands

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/structs"
	"proyecto1/utils"
)

func MKDisk(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"size": true,
		"unit": true,
		"fit":  true,
		"path": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("mkdisk no recibe banderas sin valor")
	}

	sizeText, ok := cmd.Params["size"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -size")
	}

	path, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	size, err := strconv.Atoi(sizeText)
	if err != nil {
		return fmt.Errorf("-size debe ser un número entero")
	}

	if size <= 0 {
		return fmt.Errorf("-size debe ser mayor que cero")
	}

	unit := strings.ToUpper(cmd.Params["unit"])
	if unit == "" {
		unit = "M"
	}

	var multiplier int64

	switch unit {
	case "K":
		multiplier = 1024

	case "M":
		multiplier = 1024 * 1024

	default:
		return fmt.Errorf("-unit inválido: use K o M")
	}

	fitParam := strings.ToUpper(cmd.Params["fit"])
	if fitParam == "" {
		fitParam = "FF"
	}

	var fitByte byte

	switch fitParam {
	case "BF":
		fitByte = 'B'

	case "FF":
		fitByte = 'F'

	case "WF":
		fitByte = 'W'

	default:
		return fmt.Errorf("-fit inválido: use BF, FF o WF")
	}

	if !strings.EqualFold(filepath.Ext(path), ".mia") {
		return fmt.Errorf("el disco debe tener extensión .mia")
	}

	sizeBytes := int64(size) * multiplier

	if sizeBytes > math.MaxInt32 {
		return fmt.Errorf("el tamaño excede el máximo soportado por esta implementación")
	}

	dir := filepath.Dir(path)

	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("no se pudo crear la carpeta destino: %w", err)
		}
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("no se pudo crear el disco: %w", err)
	}
	defer file.Close()

	if err := fillWithZeros(file, sizeBytes); err != nil {
		return fmt.Errorf("no se pudo inicializar el disco con ceros: %w", err)
	}

	mbr := structs.NewMBR(int32(sizeBytes), fitByte)

	if err := utils.WriteStruct(file, 0, &mbr); err != nil {
		return fmt.Errorf("no se pudo escribir el MBR: %w", err)
	}

	fmt.Println("Disco creado correctamente")
	fmt.Println("Ruta:", path)
	fmt.Println("Tamaño:", sizeBytes, "bytes")
	fmt.Println("Fit:", string(fitByte))
	fmt.Println("Tamaño MBR:", utils.SizeOf(mbr), "bytes")

	return nil
}

func fillWithZeros(file *os.File, sizeBytes int64) error {
	buffer := make([]byte, 1024)
	remaining := sizeBytes

	for remaining > 0 {
		writeSize := int64(len(buffer))

		if remaining < writeSize {
			writeSize = remaining
		}

		_, err := file.Write(buffer[:writeSize])
		if err != nil {
			return err
		}

		remaining -= writeSize
	}

	return nil
}

func validateParams(cmd analyzer.Command, allowed map[string]bool) error {
	for param := range cmd.Params {
		if !allowed[param] {
			return fmt.Errorf("parámetro no reconocido para %s: -%s", cmd.Name, param)
		}
	}

	return nil
}
