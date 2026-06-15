package utils

import (
	"encoding/binary"
	"os"
)

func WriteStruct(file *os.File, offset int64, data interface{}) error {
	_, err := file.Seek(offset, 0)
	if err != nil {
		return err
	}

	return binary.Write(file, binary.LittleEndian, data)
}

func ReadStruct(file *os.File, offset int64, data interface{}) error {
	_, err := file.Seek(offset, 0)
	if err != nil {
		return err
	}

	return binary.Read(file, binary.LittleEndian, data)
}

func SizeOf(data interface{}) int {
	return binary.Size(data)
}
