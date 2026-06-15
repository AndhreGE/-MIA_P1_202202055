package reports

import (
	"fmt"
	"os"
	pathpkg "path"
	"strings"

	"proyecto1/filesystem"
)

func GenerateFILEReport(
	diskPath string,
	outputPath string,
	partitionStart int32,
	internalPath string,
) (string, error) {
	internalPath = strings.TrimSpace(internalPath)

	if internalPath == "" {
		return "", fmt.Errorf("falta el parámetro -path_file_ls para el reporte file")
	}

	if !strings.HasPrefix(internalPath, "/") {
		return "", fmt.Errorf("-path_file_ls debe iniciar con /")
	}

	file, err := os.OpenFile(diskPath, os.O_RDONLY, 0666)
	if err != nil {
		return "", fmt.Errorf("no se pudo abrir el disco: %w", err)
	}
	defer file.Close()

	sb, err := filesystem.ReadSuperBlock(file, int64(partitionStart))
	if err != nil {
		return "", err
	}

	inodeIndex, inode, err := filesystem.FindInodeByPath(file, sb, internalPath)
	if err != nil {
		return "", fmt.Errorf("no se encontró el archivo indicado en -path_file_ls: %w", err)
	}

	if inode.IType != '1' {
		return "", fmt.Errorf("la ruta indicada no corresponde a un archivo: %s", internalPath)
	}

	content, err := filesystem.ReadFileContentByInode(file, sb, inodeIndex)
	if err != nil {
		return "", fmt.Errorf("no se pudo leer el contenido del archivo: %w", err)
	}

	reportContent := buildFileReportText(internalPath, inodeIndex, content)

	generatedPath, err := writeTextReport(outputPath, reportContent)
	if err != nil {
		return "", err
	}

	return generatedPath, nil
}

func buildFileReportText(internalPath string, inodeIndex int32, content string) string {
	var builder strings.Builder

	fileName := pathpkg.Base(internalPath)

	builder.WriteString("REPORTE FILE\n")
	builder.WriteString("============\n\n")

	builder.WriteString("Nombre: ")
	builder.WriteString(fileName)
	builder.WriteString("\n")

	builder.WriteString("Ruta: ")
	builder.WriteString(internalPath)
	builder.WriteString("\n")

	builder.WriteString("Inodo: ")
	builder.WriteString(fmt.Sprintf("%d", inodeIndex))
	builder.WriteString("\n")

	builder.WriteString("Tamaño: ")
	builder.WriteString(fmt.Sprintf("%d bytes", len([]byte(content))))
	builder.WriteString("\n\n")

	builder.WriteString("Contenido:\n")
	builder.WriteString("----------\n")

	builder.WriteString(content)

	if !strings.HasSuffix(content, "\n") {
		builder.WriteString("\n")
	}

	return builder.String()
}
