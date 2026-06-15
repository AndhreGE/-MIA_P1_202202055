package reports

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

type blockReportInfo struct {
	Index       int32
	Type        string
	SourceInode int32
	PointerName string
}

func GenerateBLOCKReport(diskPath string, outputPath string, partitionStart int32) (string, string, error) {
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

	blockBitmap, err := readBitmapReportBytes(file, int64(sb.SBmBlockStart), int(sb.SBlocksCount))
	if err != nil {
		return "", "", fmt.Errorf("no se pudo leer el bitmap de bloques: %w", err)
	}

	blockTypes, err := collectUsedBlockTypes(file, sb, inodeBitmap)
	if err != nil {
		return "", "", err
	}

	dotContent, err := buildBLOCKDot(file, sb, blockBitmap, blockTypes, diskPath, partitionStart)
	if err != nil {
		return "", "", err
	}

	generatedPath, dotPath, err := writeAndRenderDOT(outputPath, dotContent)
	if err != nil {
		return generatedPath, dotPath, err
	}

	return generatedPath, dotPath, nil
}

func collectUsedBlockTypes(file *os.File, sb structs.SuperBlock, inodeBitmap []byte) (map[int32]blockReportInfo, error) {
	blockTypes := make(map[int32]blockReportInfo)

	for i, bit := range inodeBitmap {
		if normalizeBitmapBit(bit) != '1' {
			continue
		}

		var inode structs.Inode

		inodeOffset := int64(sb.SInodeStart) + int64(i)*int64(sb.SInodeSize)

		if err := utils.ReadStruct(file, inodeOffset, &inode); err != nil {
			return nil, fmt.Errorf("no se pudo leer el inodo %d: %w", i, err)
		}

		for j := 0; j < 12; j++ {
			blockIndex := inode.IBlock[j]

			if blockIndex == -1 {
				continue
			}

			if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
				return nil, fmt.Errorf("bloque fuera de rango en inodo %d: %d", i, blockIndex)
			}

			blockType := "desconocido"

			if inode.IType == '0' {
				blockType = "carpeta"
			} else if inode.IType == '1' {
				blockType = "archivo"
			}

			if _, exists := blockTypes[blockIndex]; !exists {
				blockTypes[blockIndex] = blockReportInfo{
					Index:       blockIndex,
					Type:        blockType,
					SourceInode: int32(i),
					PointerName: fmt.Sprintf("i_block[%d]", j),
				}
			}
		}

		for j := 12; j < 15; j++ {
			blockIndex := inode.IBlock[j]

			if blockIndex == -1 {
				continue
			}

			if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
				return nil, fmt.Errorf("bloque apuntador fuera de rango en inodo %d: %d", i, blockIndex)
			}

			if _, exists := blockTypes[blockIndex]; !exists {
				blockTypes[blockIndex] = blockReportInfo{
					Index:       blockIndex,
					Type:        "apuntador",
					SourceInode: int32(i),
					PointerName: fmt.Sprintf("i_block[%d]", j),
				}
			}
		}
	}

	return blockTypes, nil
}

func buildBLOCKDot(
	file *os.File,
	sb structs.SuperBlock,
	blockBitmap []byte,
	blockTypes map[int32]blockReportInfo,
	diskPath string,
	partitionStart int32,
) (string, error) {
	var builder strings.Builder

	builder.WriteString("digraph BLOCKReport {\n")
	builder.WriteString("  graph [rankdir=LR, bgcolor=\"white\"];\n")
	builder.WriteString("  node [shape=plaintext];\n")
	builder.WriteString("  edge [style=invis];\n\n")

	usedCount := 0
	previousNode := ""

	for i, bit := range blockBitmap {
		if normalizeBitmapBit(bit) != '1' {
			continue
		}

		blockIndex := int32(i)
		info, exists := blockTypes[blockIndex]

		if !exists {
			info = blockReportInfo{
				Index:       blockIndex,
				Type:        "desconocido",
				SourceInode: -1,
				PointerName: "sin referencia encontrada",
			}
		}

		nodeName := fmt.Sprintf("block_%d", i)
		blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

		builder.WriteString(fmt.Sprintf("  %s [label=<\n", nodeName))
		builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
		builder.WriteString(titleRow(fmt.Sprintf("BLOQUE %d", blockIndex), 2))

		builder.WriteString(row("Disco", diskPath))
		builder.WriteString(row("Inicio partición", fmt.Sprintf("%d", partitionStart)))
		builder.WriteString(row("Posición byte", fmt.Sprintf("%d", blockOffset)))
		builder.WriteString(row("Tipo detectado", blockTypeToText(info.Type)))
		builder.WriteString(row("Inodo origen", sourceInodeToText(info.SourceInode)))
		builder.WriteString(row("Apuntador origen", info.PointerName))

		switch info.Type {
		case "carpeta":
			if err := appendFolderBlockRows(file, sb, blockIndex, &builder); err != nil {
				return "", err
			}

		case "archivo":
			if err := appendFileBlockRows(file, sb, blockIndex, &builder); err != nil {
				return "", err
			}

		case "apuntador":
			if err := appendPointerBlockRows(file, sb, blockIndex, &builder); err != nil {
				return "", err
			}

		default:
			if err := appendUnknownBlockRows(file, sb, blockIndex, &builder); err != nil {
				return "", err
			}
		}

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
		builder.WriteString(titleRow("REPORTE BLOCK", 2))
		builder.WriteString(row("Estado", "No hay bloques utilizados"))
		builder.WriteString("    </TABLE>\n")
		builder.WriteString("  >];\n")
	}

	builder.WriteString("}\n")

	return builder.String(), nil
}

func appendFolderBlockRows(file *os.File, sb structs.SuperBlock, blockIndex int32, builder *strings.Builder) error {
	var folderBlock structs.FolderBlock

	blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, blockOffset, &folderBlock); err != nil {
		return fmt.Errorf("no se pudo leer el bloque de carpeta %d: %w", blockIndex, err)
	}

	for i, content := range folderBlock.BContent {
		builder.WriteString(row(
			fmt.Sprintf("b_content[%d].b_name", i),
			fixed12ToStringBlock(content.BName),
		))

		builder.WriteString(row(
			fmt.Sprintf("b_content[%d].b_inodo", i),
			fmt.Sprintf("%d", content.BInodo),
		))
	}

	return nil
}

func appendFileBlockRows(file *os.File, sb structs.SuperBlock, blockIndex int32, builder *strings.Builder) error {
	var fileBlock structs.FileBlock

	blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, blockOffset, &fileBlock); err != nil {
		return fmt.Errorf("no se pudo leer el bloque de archivo %d: %w", blockIndex, err)
	}

	content := fileBlockContentToString(fileBlock.BContent)

	builder.WriteString(row("b_content", content))

	return nil
}

func appendPointerBlockRows(file *os.File, sb structs.SuperBlock, blockIndex int32, builder *strings.Builder) error {
	var pointerBlock structs.PointerBlock

	blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, blockOffset, &pointerBlock); err != nil {
		return fmt.Errorf("no se pudo leer el bloque de apuntadores %d: %w", blockIndex, err)
	}

	for i, pointer := range pointerBlock.BPointers {
		builder.WriteString(row(
			fmt.Sprintf("b_pointers[%d]", i),
			fmt.Sprintf("%d", pointer),
		))
	}

	return nil
}

func appendUnknownBlockRows(file *os.File, sb structs.SuperBlock, blockIndex int32, builder *strings.Builder) error {
	var rawBlock structs.FileBlock

	blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

	if err := utils.ReadStruct(file, blockOffset, &rawBlock); err != nil {
		return fmt.Errorf("no se pudo leer el bloque desconocido %d: %w", blockIndex, err)
	}

	builder.WriteString(row("Contenido crudo", rawBlockToHex(rawBlock.BContent)))

	return nil
}

func fixed12ToStringBlock(data [12]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func fileBlockContentToString(data [64]byte) string {
	n := len(data)

	for n > 0 && data[n-1] == 0 {
		n--
	}

	if n == 0 {
		return ""
	}

	text := string(data[:n])
	text = strings.ReplaceAll(text, "\n", "\\n")
	text = strings.ReplaceAll(text, "\r", "\\r")
	text = strings.ReplaceAll(text, "\t", "\\t")

	return text
}

func rawBlockToHex(data [64]byte) string {
	parts := make([]string, 0, len(data))

	for _, value := range data {
		parts = append(parts, fmt.Sprintf("%02X", value))
	}

	return strings.Join(parts, " ")
}

func blockTypeToText(blockType string) string {
	switch blockType {
	case "carpeta":
		return "Bloque de carpeta"
	case "archivo":
		return "Bloque de archivo"
	case "apuntador":
		return "Bloque de apuntadores"
	default:
		return "Bloque desconocido"
	}
}

func sourceInodeToText(inodeIndex int32) string {
	if inodeIndex < 0 {
		return "No encontrado"
	}

	return fmt.Sprintf("%d", inodeIndex)
}
