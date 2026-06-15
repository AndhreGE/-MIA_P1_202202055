package commands

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/structs"
	"proyecto1/utils"
)

type freeSpace struct {
	Start int64
	Size  int64
}

func FDISK(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"size": true,
		"unit": true,
		"path": true,
		"type": true,
		"fit":  true,
		"name": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("fdisk no recibe banderas sin valor")
	}

	sizeText, ok := cmd.Params["size"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -size")
	}

	path, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	name, ok := cmd.Params["name"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -name")
	}

	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("-name no puede estar vacío")
	}

	if len([]byte(name)) > 16 {
		return fmt.Errorf("-name no puede tener más de 16 bytes")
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
		unit = "K"
	}

	var multiplier int64

	switch unit {
	case "B":
		multiplier = 1

	case "K":
		multiplier = 1024

	case "M":
		multiplier = 1024 * 1024

	default:
		return fmt.Errorf("-unit inválido: use B, K o M")
	}

	sizeBytes := int64(size) * multiplier

	if sizeBytes > math.MaxInt32 {
		return fmt.Errorf("el tamaño de la partición excede el máximo soportado por esta implementación")
	}

	partitionType := strings.ToUpper(cmd.Params["type"])
	if partitionType == "" {
		partitionType = "P"
	}

	var typeByte byte

	switch partitionType {
	case "P":
		typeByte = 'P'

	case "E":
		typeByte = 'E'

	case "L":
		typeByte = 'L'

	default:
		return fmt.Errorf("-type inválido: use P, E o L")
	}

	fitParam := strings.ToUpper(cmd.Params["fit"])
	if fitParam == "" {
		fitParam = "WF"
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

	file, err := os.OpenFile(path, os.O_RDWR, 0666)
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

	exists, err := partitionNameExists(file, mbr, name)
	if err != nil {
		return err
	}

	if exists {
		return fmt.Errorf("ya existe una partición con el nombre: %s", name)
	}

	if typeByte == 'L' {
		return createLogicalPartition(file, &mbr, name, sizeBytes, fitByte)
	}

	return createPrimaryOrExtendedPartition(file, &mbr, name, sizeBytes, typeByte, fitByte)
}

func createPrimaryOrExtendedPartition(file *os.File, mbr *structs.MBR, name string, sizeBytes int64, typeByte byte, fitByte byte) error {
	if typeByte == 'E' && hasExtendedPartition(*mbr) {
		return fmt.Errorf("ya existe una partición extendida en este disco")
	}

	emptyIndex := firstEmptyPartitionIndex(*mbr)
	if emptyIndex == -1 {
		return fmt.Errorf("ya existen 4 particiones primarias/extendidas en el disco")
	}

	spaces := getFreeSpaces(*mbr)
	chosenSpace, ok := chooseSpace(spaces, sizeBytes, fitByte)

	if !ok {
		return fmt.Errorf("no hay espacio suficiente para crear la partición")
	}

	nameArray, err := stringToFixed16(name)
	if err != nil {
		return err
	}

	correlative := nextPartitionCorrelative(*mbr)

	mbr.MbrPartitions[emptyIndex] = structs.Partition{
		PartStatus:      '0',
		PartType:        typeByte,
		PartFit:         fitByte,
		PartStart:       int32(chosenSpace.Start),
		PartSize:        int32(sizeBytes),
		PartName:        nameArray,
		PartCorrelative: int32(correlative),
		PartID:          [4]byte{},
	}

	if err := utils.WriteStruct(file, 0, mbr); err != nil {
		return fmt.Errorf("no se pudo actualizar el MBR: %w", err)
	}

	if typeByte == 'E' {
		ebr := structs.NewEmptyEBR()
		ebr.PartStart = int32(chosenSpace.Start + int64(utils.SizeOf(ebr)))

		if err := utils.WriteStruct(file, chosenSpace.Start, &ebr); err != nil {
			return fmt.Errorf("no se pudo escribir el primer EBR: %w", err)
		}
	}

	fmt.Println("Partición creada correctamente")
	fmt.Println("Nombre:", name)
	fmt.Println("Tipo:", string(typeByte))
	fmt.Println("Fit:", string(fitByte))
	fmt.Println("Inicio:", chosenSpace.Start)
	fmt.Println("Tamaño:", sizeBytes, "bytes")

	return nil
}

func createLogicalPartition(file *os.File, mbr *structs.MBR, name string, sizeBytes int64, fitByte byte) error {
	extendedIndex := findExtendedPartitionIndex(*mbr)

	if extendedIndex == -1 {
		return fmt.Errorf("no existe una partición extendida para crear la lógica")
	}

	extended := mbr.MbrPartitions[extendedIndex]

	ebrSize := int64(utils.SizeOf(structs.EBR{}))
	extendedStart := int64(extended.PartStart)
	extendedEnd := int64(extended.PartStart) + int64(extended.PartSize)

	if extendedStart+ebrSize+sizeBytes > extendedEnd {
		return fmt.Errorf("no hay espacio suficiente dentro de la partición extendida")
	}

	nameArray, err := stringToFixed16(name)
	if err != nil {
		return err
	}

	currentEBRPosition := extendedStart

	var currentEBR structs.EBR

	if err := utils.ReadStruct(file, currentEBRPosition, &currentEBR); err != nil {
		return fmt.Errorf("no se pudo leer el EBR inicial: %w", err)
	}

	if isEmptyEBR(currentEBR) {
		newEBR := structs.EBR{
			PartMount: '0',
			PartFit:   fitByte,
			PartStart: int32(currentEBRPosition + ebrSize),
			PartSize:  int32(sizeBytes),
			PartNext:  -1,
			PartName:  nameArray,
		}

		if int64(newEBR.PartStart)+sizeBytes > extendedEnd {
			return fmt.Errorf("no hay espacio suficiente dentro de la partición extendida")
		}

		if err := utils.WriteStruct(file, currentEBRPosition, &newEBR); err != nil {
			return fmt.Errorf("no se pudo escribir la partición lógica: %w", err)
		}

		fmt.Println("Partición lógica creada correctamente")
		fmt.Println("Nombre:", name)
		fmt.Println("Fit:", string(fitByte))
		fmt.Println("EBR:", currentEBRPosition)
		fmt.Println("Inicio lógica:", newEBR.PartStart)
		fmt.Println("Tamaño:", sizeBytes, "bytes")

		return nil
	}

	for {
		logicalEnd := int64(currentEBR.PartStart) + int64(currentEBR.PartSize)

		if currentEBR.PartNext == -1 {
			newEBRPosition := logicalEnd

			if newEBRPosition+ebrSize+sizeBytes > extendedEnd {
				return fmt.Errorf("no hay espacio suficiente dentro de la partición extendida")
			}

			currentEBR.PartNext = int32(newEBRPosition)

			if err := utils.WriteStruct(file, currentEBRPosition, &currentEBR); err != nil {
				return fmt.Errorf("no se pudo actualizar el EBR anterior: %w", err)
			}

			newEBR := structs.EBR{
				PartMount: '0',
				PartFit:   fitByte,
				PartStart: int32(newEBRPosition + ebrSize),
				PartSize:  int32(sizeBytes),
				PartNext:  -1,
				PartName:  nameArray,
			}

			if err := utils.WriteStruct(file, newEBRPosition, &newEBR); err != nil {
				return fmt.Errorf("no se pudo escribir el nuevo EBR: %w", err)
			}

			fmt.Println("Partición lógica creada correctamente")
			fmt.Println("Nombre:", name)
			fmt.Println("Fit:", string(fitByte))
			fmt.Println("EBR:", newEBRPosition)
			fmt.Println("Inicio lógica:", newEBR.PartStart)
			fmt.Println("Tamaño:", sizeBytes, "bytes")

			return nil
		}

		nextEBRPosition := int64(currentEBR.PartNext)

		if nextEBRPosition <= currentEBRPosition || nextEBRPosition >= extendedEnd {
			return fmt.Errorf("cadena de EBR corrupta")
		}

		currentEBRPosition = nextEBRPosition

		if err := utils.ReadStruct(file, currentEBRPosition, &currentEBR); err != nil {
			return fmt.Errorf("no se pudo leer el siguiente EBR: %w", err)
		}
	}
}

func partitionNameExists(file *os.File, mbr structs.MBR, name string) (bool, error) {
	for _, partition := range mbr.MbrPartitions {
		if isEmptyPartition(partition) {
			continue
		}

		if fixed16ToString(partition.PartName) == name {
			return true, nil
		}
	}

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
			return false, fmt.Errorf("no se pudo leer EBR para validar nombres: %w", err)
		}

		if isEmptyEBR(ebr) {
			return false, nil
		}

		if fixed16ToString(ebr.PartName) == name {
			return true, nil
		}

		if ebr.PartNext == -1 {
			break
		}

		nextEBRPosition := int64(ebr.PartNext)

		if nextEBRPosition <= currentEBRPosition || nextEBRPosition >= extendedEnd {
			return false, fmt.Errorf("cadena de EBR corrupta al validar nombres")
		}

		currentEBRPosition = nextEBRPosition
	}

	return false, nil
}

func getFreeSpaces(mbr structs.MBR) []freeSpace {
	var used []structs.Partition

	for _, partition := range mbr.MbrPartitions {
		if !isEmptyPartition(partition) {
			used = append(used, partition)
		}
	}

	sort.Slice(used, func(i, j int) bool {
		return used[i].PartStart < used[j].PartStart
	})

	var spaces []freeSpace

	current := int64(utils.SizeOf(structs.MBR{}))
	diskEnd := int64(mbr.MbrTamano)

	for _, partition := range used {
		start := int64(partition.PartStart)
		size := int64(partition.PartSize)

		if start > current {
			spaces = append(spaces, freeSpace{
				Start: current,
				Size:  start - current,
			})
		}

		end := start + size

		if end > current {
			current = end
		}
	}

	if diskEnd > current {
		spaces = append(spaces, freeSpace{
			Start: current,
			Size:  diskEnd - current,
		})
	}

	return spaces
}

func chooseSpace(spaces []freeSpace, requiredSize int64, fitByte byte) (freeSpace, bool) {
	var candidates []freeSpace

	for _, space := range spaces {
		if space.Size >= requiredSize {
			candidates = append(candidates, space)
		}
	}

	if len(candidates) == 0 {
		return freeSpace{}, false
	}

	switch fitByte {
	case 'F':
		return candidates[0], true

	case 'B':
		best := candidates[0]

		for _, candidate := range candidates[1:] {
			if candidate.Size < best.Size {
				best = candidate
			}
		}

		return best, true

	case 'W':
		worst := candidates[0]

		for _, candidate := range candidates[1:] {
			if candidate.Size > worst.Size {
				worst = candidate
			}
		}

		return worst, true
	}

	return candidates[0], true
}

func firstEmptyPartitionIndex(mbr structs.MBR) int {
	for index, partition := range mbr.MbrPartitions {
		if isEmptyPartition(partition) {
			return index
		}
	}

	return -1
}

func isEmptyPartition(partition structs.Partition) bool {
	return partition.PartStart == -1 || partition.PartSize <= 0
}

func hasExtendedPartition(mbr structs.MBR) bool {
	return findExtendedPartitionIndex(mbr) != -1
}

func findExtendedPartitionIndex(mbr structs.MBR) int {
	for index, partition := range mbr.MbrPartitions {
		if !isEmptyPartition(partition) && partition.PartType == 'E' {
			return index
		}
	}

	return -1
}

func nextPartitionCorrelative(mbr structs.MBR) int {
	maxCorrelative := 0

	for _, partition := range mbr.MbrPartitions {
		if !isEmptyPartition(partition) && int(partition.PartCorrelative) > maxCorrelative {
			maxCorrelative = int(partition.PartCorrelative)
		}
	}

	return maxCorrelative + 1
}

func stringToFixed16(text string) ([16]byte, error) {
	var result [16]byte

	if len([]byte(text)) > 16 {
		return result, fmt.Errorf("el nombre no puede exceder 16 bytes")
	}

	copy(result[:], []byte(text))

	return result, nil
}

func fixed16ToString(data [16]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func isEmptyEBR(ebr structs.EBR) bool {
	return ebr.PartSize <= 0 || fixed16ToString(ebr.PartName) == ""
}
