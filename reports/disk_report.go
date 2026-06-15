package reports

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"proyecto1/structs"
	"proyecto1/utils"
)

type diskLayoutPartition struct {
	Partition structs.Partition
	Start     int64
	Size      int64
	End       int64
	Name      string
	Type      byte
}

func GenerateDISKReport(diskPath string, outputPath string) (string, string, error) {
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

	dotContent, err := buildDISKDot(file, mbr, diskPath)
	if err != nil {
		return "", "", err
	}

	generatedPath, dotPath, err := writeAndRenderDOT(outputPath, dotContent)
	if err != nil {
		return generatedPath, dotPath, err
	}

	return generatedPath, dotPath, nil
}

func buildDISKDot(file *os.File, mbr structs.MBR, diskPath string) (string, error) {
	diskSize := int64(mbr.MbrTamano)
	mbrSize := int64(utils.SizeOf(structs.MBR{}))

	partitions := getUsedPartitionsForDiskReport(mbr)

	var cells []string

	cells = append(cells, diskCell(
		"MBR",
		fmt.Sprintf("%d bytes", mbrSize),
		percentageText(mbrSize, diskSize),
		"#1F4E79",
		"white",
	))

	current := mbrSize

	for _, partition := range partitions {
		if partition.Start > current {
			freeSize := partition.Start - current
			cells = append(cells, diskCell(
				"Libre",
				fmt.Sprintf("%d bytes", freeSize),
				percentageText(freeSize, diskSize),
				"#F2F2F2",
				"black",
			))
		}

		if partition.Type == 'E' {
			extendedCell, err := buildExtendedDiskCell(file, partition, diskSize)
			if err != nil {
				return "", err
			}

			cells = append(cells, extendedCell)
		} else {
			cells = append(cells, diskCell(
				"Primaria",
				partition.Name,
				fmt.Sprintf("%d bytes<br/>%s", partition.Size, percentageText(partition.Size, diskSize)),
				"#D9EAF7",
				"black",
			))
		}

		if partition.End > current {
			current = partition.End
		}
	}

	if current < diskSize {
		freeSize := diskSize - current
		cells = append(cells, diskCell(
			"Libre",
			fmt.Sprintf("%d bytes", freeSize),
			percentageText(freeSize, diskSize),
			"#F2F2F2",
			"black",
		))
	}

	var builder strings.Builder

	builder.WriteString("digraph DISKReport {\n")
	builder.WriteString("  graph [rankdir=LR, bgcolor=\"white\"];\n")
	builder.WriteString("  node [shape=plaintext];\n\n")

	builder.WriteString("  disk [label=<\n")
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"8\">\n")
	builder.WriteString(fmt.Sprintf(
		"      <TR><TD COLSPAN=\"%d\" BGCOLOR=\"#1F4E79\"><FONT COLOR=\"white\"><B>REPORTE DISK</B></FONT></TD></TR>\n",
		len(cells),
	))
	builder.WriteString(fmt.Sprintf(
		"      <TR><TD COLSPAN=\"%d\"><B>Disco:</B> %s</TD></TR>\n",
		len(cells),
		escapeDOTHTML(diskPath),
	))
	builder.WriteString(fmt.Sprintf(
		"      <TR><TD COLSPAN=\"%d\"><B>Tamaño total:</B> %d bytes</TD></TR>\n",
		len(cells),
		diskSize,
	))
	builder.WriteString("      <TR>\n")

	for _, cell := range cells {
		builder.WriteString(cell)
	}

	builder.WriteString("      </TR>\n")
	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n")
	builder.WriteString("}\n")

	return builder.String(), nil
}

func buildExtendedDiskCell(file *os.File, partition diskLayoutPartition, diskSize int64) (string, error) {
	extendedStart := partition.Start
	extendedEnd := partition.End
	extendedSize := partition.Size

	ebrs, err := readEBRChain(file, partition.Partition)
	if err != nil {
		return "", err
	}

	var internalCells []string

	if len(ebrs) == 0 {
		internalCells = append(internalCells, diskCell(
			"Libre",
			fmt.Sprintf("%d bytes", extendedSize),
			percentageText(extendedSize, diskSize),
			"#F2F2F2",
			"black",
		))
	} else {
		current := extendedStart
		ebrSize := int64(utils.SizeOf(structs.EBR{}))

		for _, ebrInfo := range ebrs {
			ebrStart := ebrInfo.Position

			if ebrStart > current {
				freeSize := ebrStart - current
				internalCells = append(internalCells, diskCell(
					"Libre",
					fmt.Sprintf("%d bytes", freeSize),
					percentageText(freeSize, diskSize),
					"#F2F2F2",
					"black",
				))
			}

			internalCells = append(internalCells, diskCell(
				"EBR",
				fmt.Sprintf("%d bytes", ebrSize),
				percentageText(ebrSize, diskSize),
				"#F9E79F",
				"black",
			))

			current = ebrStart + ebrSize

			logicalStart := int64(ebrInfo.EBR.PartStart)
			logicalSize := int64(ebrInfo.EBR.PartSize)
			logicalEnd := logicalStart + logicalSize
			logicalName := fixed16ToStringReport(ebrInfo.EBR.PartName)

			if logicalStart > current {
				freeSize := logicalStart - current
				internalCells = append(internalCells, diskCell(
					"Libre",
					fmt.Sprintf("%d bytes", freeSize),
					percentageText(freeSize, diskSize),
					"#F2F2F2",
					"black",
				))
			}

			internalCells = append(internalCells, diskCell(
				"Lógica",
				logicalName,
				fmt.Sprintf("%d bytes<br/>%s", logicalSize, percentageText(logicalSize, diskSize)),
				"#D5F5E3",
				"black",
			))

			current = logicalEnd
		}

		if current < extendedEnd {
			freeSize := extendedEnd - current
			internalCells = append(internalCells, diskCell(
				"Libre",
				fmt.Sprintf("%d bytes", freeSize),
				percentageText(freeSize, diskSize),
				"#F2F2F2",
				"black",
			))
		}
	}

	var builder strings.Builder

	builder.WriteString("        <TD>\n")
	builder.WriteString("          <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")
	builder.WriteString(fmt.Sprintf(
		"            <TR><TD COLSPAN=\"%d\" BGCOLOR=\"#F5B041\"><B>Extendida</B><BR/>%s<BR/>%d bytes<BR/>%s</TD></TR>\n",
		len(internalCells),
		escapeDOTHTML(partition.Name),
		partition.Size,
		percentageText(partition.Size, diskSize),
	))
	builder.WriteString("            <TR>\n")

	for _, cell := range internalCells {
		builder.WriteString(strings.ReplaceAll(cell, "        ", "              "))
	}

	builder.WriteString("            </TR>\n")
	builder.WriteString("          </TABLE>\n")
	builder.WriteString("        </TD>\n")

	return builder.String(), nil
}

func getUsedPartitionsForDiskReport(mbr structs.MBR) []diskLayoutPartition {
	var partitions []diskLayoutPartition

	for _, partition := range mbr.MbrPartitions {
		if isEmptyPartitionReport(partition) {
			continue
		}

		start := int64(partition.PartStart)
		size := int64(partition.PartSize)

		partitions = append(partitions, diskLayoutPartition{
			Partition: partition,
			Start:     start,
			Size:      size,
			End:       start + size,
			Name:      fixed16ToStringReport(partition.PartName),
			Type:      partition.PartType,
		})
	}

	sort.Slice(partitions, func(i, j int) bool {
		return partitions[i].Start < partitions[j].Start
	})

	return partitions
}

func diskCell(title string, line1 string, line2 string, bgColor string, fontColor string) string {
	return fmt.Sprintf(
		"        <TD BGCOLOR=\"%s\"><FONT COLOR=\"%s\"><B>%s</B><BR/>%s<BR/>%s</FONT></TD>\n",
		bgColor,
		fontColor,
		escapeDOTHTML(title),
		escapeDOTHTML(line1),
		line2,
	)
}

func percentageText(size int64, total int64) string {
	if total <= 0 {
		return "0.00%"
	}

	percentage := (float64(size) / float64(total)) * 100.0

	return fmt.Sprintf("%.2f%%", percentage)
}
