package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/structs"
	"proyecto1/utils"
)

func MOUNT(cmd analyzer.Command) error {
	if len(cmd.Params) == 0 && len(cmd.Flags) == 0 {
		disk.PrintMountedPartitions()
		return nil
	}

	if err := validateParams(cmd, map[string]bool{
		"path": true,
		"name": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("mount no recibe banderas sin valor")
	}

	path, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	name, ok := cmd.Params["name"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -name")
	}

	path = strings.TrimSpace(path)
	name = strings.TrimSpace(name)

	if path == "" {
		return fmt.Errorf("-path no puede estar vacío")
	}

	if name == "" {
		return fmt.Errorf("-name no puede estar vacío")
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("no se pudo obtener la ruta absoluta del disco: %w", err)
	}

	file, err := os.OpenFile(absolutePath, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el disco: %w", err)
	}
	defer file.Close()

	var mbr structs.MBR

	if err := utils.ReadStruct(file, 0, &mbr); err != nil {
		return fmt.Errorf("no se pudo leer el MBR: %w", err)
	}

	if mbr.MbrTamano <= 0 {
		return fmt.Errorf("el archivo no parece tener un MBR válido")
	}

	partition, found := findPrimaryOrExtendedPartitionByName(mbr, name)

	if !found {
		logicalExists, err := logicalPartitionExists(file, mbr, name)
		if err != nil {
			return err
		}

		if logicalExists {
			return fmt.Errorf("la partición %s es lógica; en esta fase del proyecto solo se montan particiones primarias", name)
		}

		return fmt.Errorf("no existe una partición con el nombre: %s", name)
	}

	if partition.PartType == 'E' {
		return fmt.Errorf("no se puede montar una partición extendida")
	}

	if partition.PartType != 'P' {
		return fmt.Errorf("solo se pueden montar particiones primarias")
	}

	mounted, err := disk.AddMountedPartition(absolutePath, fixed16ToString(partition.PartName), partition)
	if err != nil {
		return err
	}

	fmt.Println("Partición montada correctamente")
	fmt.Println("ID:", mounted.ID)
	fmt.Println("Nombre:", mounted.Name)
	fmt.Println("Ruta:", mounted.Path)
	fmt.Println("Inicio:", mounted.Start)
	fmt.Println("Tamaño:", mounted.Size, "bytes")

	return nil
}

func findPrimaryOrExtendedPartitionByName(mbr structs.MBR, name string) (structs.Partition, bool) {
	for _, partition := range mbr.MbrPartitions {
		if isEmptyPartition(partition) {
			continue
		}

		partitionName := fixed16ToString(partition.PartName)

		if strings.EqualFold(partitionName, name) {
			return partition, true
		}
	}

	return structs.Partition{}, false
}

func logicalPartitionExists(file *os.File, mbr structs.MBR, name string) (bool, error) {
	extendedIndex := findExtendedPartitionIndex(mbr)

	if extendedIndex == -1 {
		return false, nil
	}

	extended := mbr.MbrPartitions[extendedIndex]
	currentEBRPosition := int64(extended.PartStart)
	extendedEnd := int64(extended.PartStart) + int64(extended.PartSize)

	for {
		var ebr structs.EBR

		if err := utils.ReadStruct(file, currentEBRPosition, &ebr); err != nil {
			return false, fmt.Errorf("no se pudo leer el EBR: %w", err)
		}

		if isEmptyEBR(ebr) {
			return false, nil
		}

		ebrName := fixed16ToString(ebr.PartName)

		if strings.EqualFold(ebrName, name) {
			return true, nil
		}

		if ebr.PartNext == -1 {
			break
		}

		nextPosition := int64(ebr.PartNext)

		if nextPosition <= currentEBRPosition || nextPosition >= extendedEnd {
			return false, fmt.Errorf("cadena de EBR corrupta")
		}

		currentEBRPosition = nextPosition
	}

	return false, nil
}
