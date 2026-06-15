package commands

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"proyecto1/analyzer"
)

var scriptDepth int

const maxScriptDepth = 10

func EXECUTE_SCRIPT(cmd analyzer.Command, reader *bufio.Reader) error {
	if err := validateParams(cmd, map[string]bool{
		"path": true,
	}); err != nil {
		return err
	}

	if len(cmd.Flags) > 0 {
		return fmt.Errorf("execute no recibe banderas sin valor")
	}

	path, ok := cmd.Params["path"]
	if !ok {
		return fmt.Errorf("falta el parámetro obligatorio -path")
	}

	path = strings.TrimSpace(path)

	if path == "" {
		return fmt.Errorf("-path no puede estar vacío")
	}

	if strings.ToLower(filepath.Ext(path)) != ".smia" {
		return fmt.Errorf("el archivo de script debe tener extensión .smia")
	}

	if scriptDepth >= maxScriptDepth {
		return fmt.Errorf("se alcanzó el límite de scripts anidados")
	}

	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el script: %w", err)
	}
	defer file.Close()

	fmt.Println("Ejecutando script:", path)
	fmt.Println("--------------------------------------------------")

	scriptDepth++
	defer func() {
		scriptDepth--
	}()

	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		rawLine := scanner.Text()
		lineNumber++

		trimmedLine := strings.TrimSpace(rawLine)

		if trimmedLine == "" {
			fmt.Println()
			continue
		}

		if strings.HasPrefix(trimmedLine, "#") {
			fmt.Println(rawLine)
			continue
		}

		if strings.EqualFold(trimmedLine, "exit") {
			fmt.Println("Fin del script por instrucción exit")
			break
		}

		fmt.Printf("MIA[%s:%d]> %s\n", filepath.Base(path), lineNumber, rawLine)

		Execute(rawLine, reader)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error leyendo el script: %w", err)
	}

	fmt.Println("--------------------------------------------------")
	fmt.Println("Script finalizado:", path)

	return nil
}
