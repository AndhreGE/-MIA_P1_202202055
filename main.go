package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"proyecto1/commands"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("========================================")
	fmt.Println("  Proyecto 1 - Sistema de Archivos EXT2")
	fmt.Println("  Escribe 'exit' para salir")
	fmt.Println("========================================")

	for {
		fmt.Print("MIA> ")

		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			fmt.Println("Error leyendo entrada:", err)
			continue
		}

		line = strings.TrimSpace(line)

		if line == "" {
			if err == io.EOF {
				break
			}
			continue
		}

		if strings.EqualFold(line, "exit") {
			fmt.Println("Saliendo...")
			break
		}

		commands.Execute(line, reader)

		if err == io.EOF {
			break
		}
	}
}
