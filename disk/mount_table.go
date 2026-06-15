package disk

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"proyecto1/structs"
)

// Cambia este valor si los últimos dos dígitos de tu carnet son diferentes.
// Ejemplo: carnet 202401234 => "34"
const CarnetLastTwo = "55"

type MountedPartition struct {
	ID         string
	Path       string
	Name       string
	DiskNumber int
	Letter     byte
	Start      int32
	Size       int32
	Type       byte
	Fit        byte
	Partition  structs.Partition
}

var mountedPartitions []MountedPartition
var diskNumbers = make(map[string]int)
var mutex sync.Mutex

func AddMountedPartition(path string, name string, partition structs.Partition) (MountedPartition, error) {
	mutex.Lock()
	defer mutex.Unlock()

	absolutePath, err := filepath.Abs(path)
	if err == nil {
		path = absolutePath
	}

	path = filepath.Clean(path)

	for _, mounted := range mountedPartitions {
		if mounted.Path == path && strings.EqualFold(mounted.Name, name) {
			return mounted, fmt.Errorf("la partición ya está montada con el id: %s", mounted.ID)
		}
	}

	diskNumber, exists := diskNumbers[path]
	if !exists {
		diskNumber = len(diskNumbers) + 1
		diskNumbers[path] = diskNumber
	}

	letterIndex := 0

	for _, mounted := range mountedPartitions {
		if mounted.Path == path {
			letterIndex++
		}
	}

	if letterIndex >= 26 {
		return MountedPartition{}, fmt.Errorf("ya no hay letras disponibles para montar más particiones en este disco")
	}

	letter := byte('A' + letterIndex)
	id := fmt.Sprintf("%s%d%c", CarnetLastTwo, diskNumber, letter)

	partition.PartStatus = '1'
	copy(partition.PartID[:], []byte(id))

	mountedPartition := MountedPartition{
		ID:         id,
		Path:       path,
		Name:       name,
		DiskNumber: diskNumber,
		Letter:     letter,
		Start:      partition.PartStart,
		Size:       partition.PartSize,
		Type:       partition.PartType,
		Fit:        partition.PartFit,
		Partition:  partition,
	}

	mountedPartitions = append(mountedPartitions, mountedPartition)

	return mountedPartition, nil
}

func GetMountedPartitionByID(id string) (MountedPartition, bool) {
	mutex.Lock()
	defer mutex.Unlock()

	for _, mounted := range mountedPartitions {
		if strings.EqualFold(mounted.ID, id) {
			return mounted, true
		}
	}

	return MountedPartition{}, false
}

func GetMountedPartitions() []MountedPartition {
	mutex.Lock()
	defer mutex.Unlock()

	result := make([]MountedPartition, len(mountedPartitions))
	copy(result, mountedPartitions)

	return result
}

func PrintMountedPartitions() {
	partitions := GetMountedPartitions()

	if len(partitions) == 0 {
		fmt.Println("No hay particiones montadas")
		return
	}

	fmt.Println("Particiones montadas:")

	for _, mounted := range partitions {
		fmt.Println("--------------------------------")
		fmt.Println("ID:      ", mounted.ID)
		fmt.Println("Nombre:  ", mounted.Name)
		fmt.Println("Ruta:    ", mounted.Path)
		fmt.Println("Tipo:    ", string(mounted.Type))
		fmt.Println("Inicio:  ", mounted.Start)
		fmt.Println("Tamaño:  ", mounted.Size, "bytes")
	}
}
