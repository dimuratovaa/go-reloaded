package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go-reloaded/internal/fileloader"
	"go-reloaded/internal/modifytext"
)

func main() {
	// Проверяем, переданы ли входной и выходной файлы
	if len(os.Args) != 3 {
		fmt.Println("Error: Invalid number of arguments.")
		fmt.Println("Usage: go run cmd/main.go <input file> <output file>")
		os.Exit(1)
	}

	inputFile, outputFile := os.Args[1], os.Args[2]

	if !isTxtFile(inputFile) || !isTxtFile(outputFile) {
		fmt.Println("Error: Both input and output files must have a .txt extension.")
		os.Exit(1)
	}

	if filepath.Base(inputFile) == filepath.Base(outputFile) {
		fmt.Println("Error: Input and output files must have different names.")
		os.Exit(1)
	}

	// Читаем содержимое входного файла
	content, err := fileloader.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error: Failed to read file '%s': %v\n", inputFile, err)
		os.Exit(1)
	}

	// Применяем модификации
	modifiedContent := modifytext.ApplyTransformations(content)

	// Записываем результат в выходной файл
	if err := fileloader.WriteFile(outputFile, modifiedContent); err != nil {
		fmt.Printf("Error: Failed to write file '%s': %v\n", outputFile, err)
		os.Exit(1)
	}
}

func isTxtFile(filename string) bool {
	return strings.ToLower(filepath.Ext(filename)) == ".txt"
}
