package main

import (
	"fmt"
	"strings"

	"github.com/thiagozs/go-cnpj"
)

func printSection(title string) {
	line := strings.Repeat("=", 52)
	fmt.Println(line)
	fmt.Printf(" %s\n", title)
	fmt.Println(line)
}

func main() {
	printSection("Exemplo de uso do go-cnpj")

	generated := cnpj.GenerateFormatted()
	fmt.Println("CNPJ gerado (formatado):", generated)

	fmt.Println()
	printSection("Validacao")

	tests := []string{
		"11444777000161",
		generated,
		"12345678000199",
	}

	for _, value := range tests {
		fmt.Printf("%-18s -> %t\n", value, cnpj.Validate(value))
	}
}
