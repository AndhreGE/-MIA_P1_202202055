package commands

import (
	"fmt"
	"strings"

	"proyecto1/analyzer"
	"proyecto1/disk"
	"proyecto1/reports"
)

func REP(cmd analyzer.Command) error {
	if err := validateParams(cmd, map[string]bool{
		"name":         true,
		"path":         true,
		"id":           true,
		"path_file_ls": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("rep no recibe banderas sin valor")
	}

	name, ok := cmd.Params["name"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -name")
	}

	outputPath, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	id, ok := cmd.Params["id"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -id")
	}

	name = strings.ToLower(strings.TrimSpace(name))
	outputPath = strings.TrimSpace(outputPath)
	id = strings.TrimSpace(id)

	if name == "" {
		return fmt.Errorf("-name no puede estar vacío")
	}

	if outputPath == "" {
		return fmt.Errorf("-path no puede estar vacío")
	}

	if id == "" {
		return fmt.Errorf("-id no puede estar vacío")
	}

	mounted, exists := disk.GetMountedPartitionByID(id)
	if !exists {
		return fmt.Errorf("no existe una partición montada con el id: %s", id)
	}

	switch name {
	case "mbr":
		generatedPath, dotPath, err := reports.GenerateMBRReport(mounted.Path, outputPath)
		if err != nil {
			return err
		}

		fmt.Println("Reporte MBR generado correctamente")
		fmt.Println("Imagen:", generatedPath)
		fmt.Println("DOT:", dotPath)

	case "disk":
		generatedPath, dotPath, err := reports.GenerateDISKReport(mounted.Path, outputPath)
		if err != nil {
			return err
		}

		fmt.Println("Reporte DISK generado correctamente")
		fmt.Println("Imagen:", generatedPath)
		fmt.Println("DOT:", dotPath)

	case "sb":
		generatedPath, dotPath, err := reports.GenerateSBReport(mounted.Path, outputPath, mounted.Start)
		if err != nil {
			return err
		}

		fmt.Println("Reporte SB generado correctamente")
		fmt.Println("Imagen:", generatedPath)
		fmt.Println("DOT:", dotPath)

	case "bm_inode":
		generatedPath, err := reports.GenerateBitmapReport(
			mounted.Path,
			outputPath,
			mounted.Start,
			reports.BitmapInode,
		)

		if err != nil {
			return err
		}

		fmt.Println("Reporte bm_inode generado correctamente")
		fmt.Println("Archivo:", generatedPath)

	case "bm_block", "bm_bloc":
		generatedPath, err := reports.GenerateBitmapReport(
			mounted.Path,
			outputPath,
			mounted.Start,
			reports.BitmapBlock,
		)

		if err != nil {
			return err
		}

		fmt.Println("Reporte bm_block generado correctamente")
		fmt.Println("Archivo:", generatedPath)

	case "inode":
		generatedPath, dotPath, err := reports.GenerateINODEReport(
			mounted.Path,
			outputPath,
			mounted.Start,
		)

		if err != nil {
			return err
		}

		fmt.Println("Reporte INODE generado correctamente")
		fmt.Println("Imagen:", generatedPath)
		fmt.Println("DOT:", dotPath)

	case "block":
		generatedPath, dotPath, err := reports.GenerateBLOCKReport(
			mounted.Path,
			outputPath,
			mounted.Start,
		)

		if err != nil {
			return err
		}

		fmt.Println("Reporte BLOCK generado correctamente")
		fmt.Println("Imagen:", generatedPath)
		fmt.Println("DOT:", dotPath)

	case "file":
		internalPath, ok := cmd.Params["path_file_ls"]
		if !ok {
			return fmt.Errorf("falta el parámetro obligatorio -path_file_ls para el reporte file")
		}

		generatedPath, err := reports.GenerateFILEReport(
			mounted.Path,
			outputPath,
			mounted.Start,
			internalPath,
		)

		if err != nil {
			return err
		}

		fmt.Println("Reporte FILE generado correctamente")
		fmt.Println("Archivo:", generatedPath)

	case "ls":
		internalPath, ok := cmd.Params["path_file_ls"]
		if !ok {
			return fmt.Errorf("falta el parámetro obligatorio -path_file_ls para el reporte ls")
		}

		generatedPath, dotPath, err := reports.GenerateLSReport(
			mounted.Path,
			outputPath,
			mounted.Start,
			internalPath,
		)

		if err != nil {
			return err
		}

		fmt.Println("Reporte LS generado correctamente")
		fmt.Println("Imagen:", generatedPath)
		fmt.Println("DOT:", dotPath)

	default:
		return fmt.Errorf("reporte no reconocido: %s", name)
	}

	return nil
}
