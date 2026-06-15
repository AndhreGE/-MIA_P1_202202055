package reports

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

type BitmapReportType int

const (
	BitmapInode BitmapReportType = iota
	BitmapBlock
)

func GenerateBitmapReport(
	diskPath string,
	outputPath string,
	partitionStart int32,
	reportType BitmapReportType,
) (string, error) {
	file, err := os.OpenFile(diskPath, os.O_RDONLY, 0666)
	if err != nil {
		return "", fmt.Errorf("no se pudo abrir el disco: %w", err)
	}
	defer file.Close()

	var sb structs.SuperBlock

	if err := utils.ReadStruct(file, int64(partitionStart), &sb); err != nil {
		return "", fmt.Errorf("no se pudo leer el SuperBloque: %w", err)
	}

	if sb.SMagic != 0xEF53 {
		return "", fmt.Errorf("la partición no está formateada como EXT2 o no contiene un SuperBloque válido")
	}

	var bitmapStart int64
	var bitmapSize int32
	var title string

	switch reportType {
	case BitmapInode:
		bitmapStart = int64(sb.SBmInodeStart)
		bitmapSize = sb.SInodesCount
		title = "bm_inode"

	case BitmapBlock:
		bitmapStart = int64(sb.SBmBlockStart)
		bitmapSize = sb.SBlocksCount
		title = "bm_block"

	default:
		return "", fmt.Errorf("tipo de bitmap no reconocido")
	}

	bitmap, err := readBitmapReportBytes(file, bitmapStart, int(bitmapSize))
	if err != nil {
		return "", err
	}

	content := buildBitmapText(title, bitmap)

	generatedPath, err := writeTextReport(outputPath, content)
	if err != nil {
		return "", err
	}

	return generatedPath, nil
}

func readBitmapReportBytes(file *os.File, offset int64, size int) ([]byte, error) {
	if size <= 0 {
		return nil, fmt.Errorf("tamaño de bitmap inválido")
	}

	bitmap := make([]byte, size)

	if _, err := file.Seek(offset, 0); err != nil {
		return nil, fmt.Errorf("no se pudo posicionar en el bitmap: %w", err)
	}

	if _, err := io.ReadFull(file, bitmap); err != nil {
		return nil, fmt.Errorf("no se pudo leer el bitmap: %w", err)
	}

	return bitmap, nil
}

func buildBitmapText(title string, bitmap []byte) string {
	var builder strings.Builder

	builder.WriteString("# Reporte ")
	builder.WriteString(title)
	builder.WriteString("\n")
	builder.WriteString("# 20 registros por línea\n\n")

	for i, bit := range bitmap {
		builder.WriteByte(normalizeBitmapBit(bit))

		if (i+1)%20 == 0 {
			builder.WriteByte('\n')
		} else if i != len(bitmap)-1 {
			builder.WriteByte(' ')
		}
	}

	if len(bitmap)%20 != 0 {
		builder.WriteByte('\n')
	}

	return builder.String()
}

func normalizeBitmapBit(bit byte) byte {
	if bit == '1' || bit == 1 {
		return '1'
	}

	return '0'
}

func writeTextReport(outputPath string, content string) (string, error) {
	outputPath = strings.TrimSpace(outputPath)

	if outputPath == "" {
		return "", fmt.Errorf("la ruta del reporte no puede estar vacía")
	}

	if filepath.Ext(outputPath) == "" {
		outputPath += ".txt"
	}

	dir := filepath.Dir(outputPath)

	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return "", fmt.Errorf("no se pudo crear la carpeta del reporte: %w", err)
		}
	}

	if err := os.WriteFile(outputPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("no se pudo escribir el reporte: %w", err)
	}

	return outputPath, nil
}
