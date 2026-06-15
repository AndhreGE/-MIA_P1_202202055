package reports

import (
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

type ebrReportInfo struct {
	Position int64
	EBR      structs.EBR
}

func GenerateMBRReport(diskPath string, outputPath string) (string, string, error) {
	file, err := os.OpenFile(diskPath, os.O_RDONLY, 0666)
	if err != nil {
		return "", "", fmt.Errorf("no se pudo abrir el disco: %w", err)
	}
	defer file.Close()

	var mbr structs.MBR

	if err := utils.ReadStruct(file, 0, &mbr); err != nil {
		return "", "", fmt.Errorf("no se pudo leer el MBR: %w", err)
	}

	if mbr.MbrTamano <= 0 {
		return "", "", fmt.Errorf("el archivo no parece tener un MBR válido")
	}

	dotContent, err := buildMBRDot(file, mbr, diskPath)
	if err != nil {
		return "", "", err
	}

	generatedPath, dotPath, err := writeAndRenderDOT(outputPath, dotContent)
	if err != nil {
		return generatedPath, dotPath, err
	}

	return generatedPath, dotPath, nil
}

func buildMBRDot(file *os.File, mbr structs.MBR, diskPath string) (string, error) {
	var builder strings.Builder

	builder.WriteString("digraph MBRReport {\n")
	builder.WriteString("  graph [rankdir=TB, bgcolor=\"white\"];\n")
	builder.WriteString("  node [shape=plaintext];\n")
	builder.WriteString("  edge [style=invis];\n\n")

	builder.WriteString("  mbr [label=<\n")
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
	builder.WriteString(titleRow("REPORTE MBR", 2))
	builder.WriteString(row("Disco", diskPath))
	builder.WriteString(row("mbr_tamano", fmt.Sprintf("%d bytes", mbr.MbrTamano)))
	builder.WriteString(row("mbr_fecha_creacion", bytes20ToString(mbr.MbrFechaCreacion)))
	builder.WriteString(row("mbr_dsk_signature", fmt.Sprintf("%d", mbr.MbrDskSignature)))
	builder.WriteString(row("dsk_fit", fitToString(mbr.DskFit)))
	builder.WriteString(row("sizeof(MBR)", fmt.Sprintf("%d bytes", utils.SizeOf(structs.MBR{}))))
	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n\n")

	previousNode := "mbr"

	for i, partition := range mbr.MbrPartitions {
		nodeName := fmt.Sprintf("part%d", i)

		builder.WriteString(fmt.Sprintf("  %s [label=<\n", nodeName))
		builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
		builder.WriteString(titleRow(fmt.Sprintf("PARTICIÓN %d", i+1), 2))

		if isEmptyPartitionReport(partition) {
			builder.WriteString(row("Estado", "Vacía"))
		} else {
			builder.WriteString(row("part_status", byteToString(partition.PartStatus)))
			builder.WriteString(row("part_type", partitionTypeToString(partition.PartType)))
			builder.WriteString(row("part_fit", fitToString(partition.PartFit)))
			builder.WriteString(row("part_start", fmt.Sprintf("%d", partition.PartStart)))
			builder.WriteString(row("part_s", fmt.Sprintf("%d bytes", partition.PartSize)))
			builder.WriteString(row("part_name", fixed16ToStringReport(partition.PartName)))
			builder.WriteString(row("part_correlative", fmt.Sprintf("%d", partition.PartCorrelative)))
			builder.WriteString(row("part_id", fixed4ToStringReport(partition.PartID)))
		}

		builder.WriteString("    </TABLE>\n")
		builder.WriteString("  >];\n\n")

		builder.WriteString(fmt.Sprintf("  %s -> %s;\n", previousNode, nodeName))
		previousNode = nodeName

		if !isEmptyPartitionReport(partition) && partition.PartType == 'E' {
			ebrs, err := readEBRChain(file, partition)
			if err != nil {
				return "", err
			}

			for j, ebrInfo := range ebrs {
				ebrNodeName := fmt.Sprintf("ebr%d_%d", i, j)

				builder.WriteString(fmt.Sprintf("  %s [label=<\n", ebrNodeName))
				builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
				builder.WriteString(titleRow(fmt.Sprintf("EBR %d", j+1), 2))
				builder.WriteString(row("Posición EBR", fmt.Sprintf("%d", ebrInfo.Position)))
				builder.WriteString(row("part_mount", byteToString(ebrInfo.EBR.PartMount)))
				builder.WriteString(row("part_fit", fitToString(ebrInfo.EBR.PartFit)))
				builder.WriteString(row("part_start", fmt.Sprintf("%d", ebrInfo.EBR.PartStart)))
				builder.WriteString(row("part_s", fmt.Sprintf("%d bytes", ebrInfo.EBR.PartSize)))
				builder.WriteString(row("part_next", fmt.Sprintf("%d", ebrInfo.EBR.PartNext)))
				builder.WriteString(row("part_name", fixed16ToStringReport(ebrInfo.EBR.PartName)))
				builder.WriteString("    </TABLE>\n")
				builder.WriteString("  >];\n\n")

				builder.WriteString(fmt.Sprintf("  %s -> %s;\n", previousNode, ebrNodeName))
				previousNode = ebrNodeName
			}
		}
	}

	builder.WriteString("}\n")

	return builder.String(), nil
}

func readEBRChain(file *os.File, extended structs.Partition) ([]ebrReportInfo, error) {
	var ebrs []ebrReportInfo

	extendedStart := int64(extended.PartStart)
	extendedEnd := int64(extended.PartStart) + int64(extended.PartSize)

	if extendedStart <= 0 || extendedEnd <= extendedStart {
		return ebrs, nil
	}

	currentPosition := extendedStart

	for {
		if currentPosition < extendedStart || currentPosition >= extendedEnd {
			return nil, fmt.Errorf("posición de EBR fuera de rango: %d", currentPosition)
		}

		var ebr structs.EBR

		if err := utils.ReadStruct(file, currentPosition, &ebr); err != nil {
			return nil, fmt.Errorf("no se pudo leer EBR en posición %d: %w", currentPosition, err)
		}

		if isEmptyEBRReport(ebr) {
			break
		}

		ebrs = append(ebrs, ebrReportInfo{
			Position: currentPosition,
			EBR:      ebr,
		})

		if ebr.PartNext == -1 {
			break
		}

		nextPosition := int64(ebr.PartNext)

		if nextPosition <= currentPosition || nextPosition >= extendedEnd {
			return nil, fmt.Errorf("cadena de EBR corrupta; siguiente EBR inválido: %d", nextPosition)
		}

		currentPosition = nextPosition
	}

	return ebrs, nil
}

func writeAndRenderDOT(outputPath string, dotContent string) (string, string, error) {
	outputPath = strings.TrimSpace(outputPath)

	if outputPath == "" {
		return "", "", fmt.Errorf("la ruta del reporte no puede estar vacía")
	}

	dir := filepath.Dir(outputPath)

	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return "", "", fmt.Errorf("no se pudo crear la carpeta del reporte: %w", err)
		}
	}

	ext := strings.ToLower(filepath.Ext(outputPath))

	if ext == "" {
		outputPath += ".png"
		ext = ".png"
	}

	dotPath := outputPath

	if ext != ".dot" {
		dotPath = strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".dot"
	}

	if err := os.WriteFile(dotPath, []byte(dotContent), 0644); err != nil {
		return outputPath, dotPath, fmt.Errorf("no se pudo escribir el archivo DOT: %w", err)
	}

	if ext == ".dot" {
		return dotPath, dotPath, nil
	}

	format := strings.TrimPrefix(ext, ".")
	if format == "jpeg" {
		format = "jpg"
	}

	cmd := exec.Command("dot", "-T"+format, dotPath, "-o", outputPath)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return outputPath, dotPath, fmt.Errorf(
			"no se pudo generar la imagen con Graphviz. Verifica que 'dot' esté instalado. DOT generado en %s. Detalle: %s",
			dotPath,
			string(output),
		)
	}

	return outputPath, dotPath, nil
}

func titleRow(title string, colspan int) string {
	return fmt.Sprintf(
		"      <TR><TD COLSPAN=\"%d\" BGCOLOR=\"#1F4E79\"><FONT COLOR=\"white\"><B>%s</B></FONT></TD></TR>\n",
		colspan,
		escapeDOTHTML(title),
	)
}

func row(name string, value string) string {
	return fmt.Sprintf(
		"      <TR><TD BGCOLOR=\"#D9EAF7\"><B>%s</B></TD><TD>%s</TD></TR>\n",
		escapeDOTHTML(name),
		escapeDOTHTML(value),
	)
}

func escapeDOTHTML(text string) string {
	return html.EscapeString(text)
}

func isEmptyPartitionReport(partition structs.Partition) bool {
	return partition.PartStart == -1 || partition.PartSize <= 0
}

func isEmptyEBRReport(ebr structs.EBR) bool {
	return ebr.PartSize <= 0 || fixed16ToStringReport(ebr.PartName) == ""
}

func bytes20ToString(data [20]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func fixed16ToStringReport(data [16]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func fixed4ToStringReport(data [4]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func byteToString(value byte) string {
	if value == 0 {
		return ""
	}

	return string(value)
}

func fitToString(value byte) string {
	switch value {
	case 'B':
		return "B - Best Fit"
	case 'F':
		return "F - First Fit"
	case 'W':
		return "W - Worst Fit"
	case '0', 0:
		return ""
	default:
		return string(value)
	}
}

func partitionTypeToString(value byte) string {
	switch value {
	case 'P':
		return "P - Primaria"
	case 'E':
		return "E - Extendida"
	case 'L':
		return "L - Lógica"
	case '0', 0:
		return ""
	default:
		return string(value)
	}
}
