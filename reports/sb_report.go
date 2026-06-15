package reports

import (
	"fmt"
	"os"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

func GenerateSBReport(diskPath string, outputPath string, partitionStart int32) (string, string, error) {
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

	dotContent := buildSBDot(sb, diskPath, partitionStart)

	generatedPath, dotPath, err := writeAndRenderDOT(outputPath, dotContent)
	if err != nil {
		return generatedPath, dotPath, err
	}

	return generatedPath, dotPath, nil
}

func buildSBDot(sb structs.SuperBlock, diskPath string, partitionStart int32) string {
	var builder strings.Builder

	builder.WriteString("digraph SBReport {\n")
	builder.WriteString("  graph [rankdir=TB, bgcolor=\"white\"];\n")
	builder.WriteString("  node [shape=plaintext];\n\n")

	builder.WriteString("  sb [label=<\n")
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")

	builder.WriteString(titleRow("REPORTE SUPERBLOQUE", 2))

	builder.WriteString(row("Disco", diskPath))
	builder.WriteString(row("Inicio partición", fmt.Sprintf("%d", partitionStart)))

	builder.WriteString(row("s_filesystem_type", fmt.Sprintf("%d", sb.SFilesystemType)))
	builder.WriteString(row("s_inodes_count", fmt.Sprintf("%d", sb.SInodesCount)))
	builder.WriteString(row("s_blocks_count", fmt.Sprintf("%d", sb.SBlocksCount)))
	builder.WriteString(row("s_free_blocks_count", fmt.Sprintf("%d", sb.SFreeBlocksCount)))
	builder.WriteString(row("s_free_inodes_count", fmt.Sprintf("%d", sb.SFreeInodesCount)))

	builder.WriteString(row("s_mtime", bytes20ToString(sb.SMTime)))
	builder.WriteString(row("s_umtime", bytes20ToString(sb.SUMTime)))
	builder.WriteString(row("s_mnt_count", fmt.Sprintf("%d", sb.SMntCount)))

	builder.WriteString(row("s_magic", fmt.Sprintf("0x%X", sb.SMagic)))
	builder.WriteString(row("s_inode_s", fmt.Sprintf("%d bytes", sb.SInodeSize)))
	builder.WriteString(row("s_block_s", fmt.Sprintf("%d bytes", sb.SBlockSize)))

	builder.WriteString(row("s_first_ino", fmt.Sprintf("%d", sb.SFirstIno)))
	builder.WriteString(row("s_first_blo", fmt.Sprintf("%d", sb.SFirstBlo)))

	builder.WriteString(row("s_bm_inode_start", fmt.Sprintf("%d", sb.SBmInodeStart)))
	builder.WriteString(row("s_bm_block_start", fmt.Sprintf("%d", sb.SBmBlockStart)))
	builder.WriteString(row("s_inode_start", fmt.Sprintf("%d", sb.SInodeStart)))
	builder.WriteString(row("s_block_start", fmt.Sprintf("%d", sb.SBlockStart)))

	builder.WriteString(row("sizeof(SuperBlock)", fmt.Sprintf("%d bytes", utils.SizeOf(structs.SuperBlock{}))))

	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n")

	builder.WriteString("}\n")

	return builder.String()
}
