package commands

import (
	"bufio"
	"fmt"

	"proyecto1/analyzer"
)

func PAUSE(cmd analyzer.Command, reader *bufio.Reader) error {
	if len(cmd.Params) > 0 || len(cmd.Flags) > 0 {
		return fmt.Errorf("pause no recibe parámetros")
	}

	fmt.Print("Presione ENTER para continuar...")

	_, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("no se pudo leer la pausa")
	}

	fmt.Println("Continuando...")

	return nil
}