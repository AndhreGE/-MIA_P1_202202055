package reports

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

func GenerateINODEReport(diskPath string, outputPath string, partitionStart int32) (string, string, error) {
	file, err := os.OpenFile(diskPath, os.O_RDONLY, 0666)
	if err != nil {
		return "", "", fmt.Errorf("no se pudo abrir el disco: %w", err)
	}
	defer file.Close()

	var sb structs.SuperBlock

	if err := utils.ReadStruct(file, int64(partitionStart), &sb); err != nil {
		return "", "", fmt.Errorf("no se pudo leer el SuperBloque: %w", err)
	}

	if sb.SMagic != 0xEF53 {
		return "", "", fmt.Errorf("la partición no está formateada como EXT2 o no contiene un SuperBloque válido")
	}

	inodeBitmap, err := readBitmapReportBytes(file, int64(sb.SBmInodeStart), int(sb.SInodesCount))
	if err != nil {
		return "", "", fmt.Errorf("no se pudo leer el bitmap de inodos: %w", err)
	}

	dotContent, err := buildINODEDot(file, sb, inodeBitmap, diskPath, partitionStart)
	if err != nil {
		return "", "", err
	}

	generatedPath, dotPath, err := writeAndRenderDOT(outputPath, dotContent)
	if err != nil {
		return generatedPath, dotPath, err
	}

	return generatedPath, dotPath, nil
}

func buildINODEDot(
	file *os.File,
	sb structs.SuperBlock,
	inodeBitmap []byte,
	diskPath string,
	partitionStart int32,
) (string, error) {
	var builder strings.Builder

	builder.WriteString("digraph INODEReport {\n")
	builder.WriteString("  graph [rankdir=LR, bgcolor=\"white\"];\n")
	builder.WriteString("  node [shape=plaintext];\n")
	builder.WriteString("  edge [style=invis];\n\n")

	usedCount := 0
	previousNode := ""

	for i, bit := range inodeBitmap {
		if normalizeBitmapBit(bit) != '1' {
			continue
		}

		var inode structs.Inode

		inodeOffset := int64(sb.SInodeStart) + int64(i)*int64(sb.SInodeSize)

		if err := utils.ReadStruct(file, inodeOffset, &inode); err != nil {
			return "", fmt.Errorf("no se pudo leer el inodo %d: %w", i, err)
		}

		nodeName := fmt.Sprintf("inode_%d", i)

		builder.WriteString(fmt.Sprintf("  %s [label=<\n", nodeName))
		builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")

		builder.WriteString(titleRow(fmt.Sprintf("INODO %d", i), 2))
		builder.WriteString(row("Disco", diskPath))
		builder.WriteString(row("Inicio partición", fmt.Sprintf("%d", partitionStart)))
		builder.WriteString(row("Posición byte", fmt.Sprintf("%d", inodeOffset)))

		builder.WriteString(row("i_uid", fmt.Sprintf("%d", inode.IUid)))
		builder.WriteString(row("i_gid", fmt.Sprintf("%d", inode.IGid)))
		builder.WriteString(row("i_s", fmt.Sprintf("%d bytes", inode.ISize)))

		builder.WriteString(row("i_atime", bytes20ToString(inode.IAtime)))
		builder.WriteString(row("i_ctime", bytes20ToString(inode.ICtime)))
		builder.WriteString(row("i_mtime", bytes20ToString(inode.IMtime)))

		builder.WriteString(row("i_block", inodeBlocksToString(inode.IBlock)))
		builder.WriteString(row("i_type", inodeTypeToString(inode.IType)))
		builder.WriteString(row("i_perm", inodePermToString(inode.IPerm)))

		builder.WriteString("    </TABLE>\n")
		builder.WriteString("  >];\n\n")

		if previousNode != "" {
			builder.WriteString(fmt.Sprintf("  %s -> %s;\n", previousNode, nodeName))
		}

		previousNode = nodeName
		usedCount++
	}

	if usedCount == 0 {
		builder.WriteString("  empty [label=<\n")
		builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
		builder.WriteString(titleRow("REPORTE INODE", 2))
		builder.WriteString(row("Estado", "No hay inodos utilizados"))
		builder.WriteString("    </TABLE>\n")
		builder.WriteString("  >];\n")
	}

	builder.WriteString("}\n")

	return builder.String(), nil
}

func inodeBlocksToString(blocks [15]int32) string {
	var parts []string

	for i, block := range blocks {
		parts = append(parts, fmt.Sprintf("%d:%d", i, block))
	}

	return strings.Join(parts, " | ")
}

func inodeTypeToString(value byte) string {
	switch value {
	case '0':
		return "0 - Carpeta"
	case '1':
		return "1 - Archivo"
	case 0:
		return ""
	default:
		return string(value)
	}
}

func inodePermToString(permission [3]byte) string {
	n := 0

	for n < len(permission) && permission[n] != 0 {
		n++
	}

	return string(permission[:n])
}
