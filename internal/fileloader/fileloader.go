package fileloader

import (
	"fmt"
	"os"
)

// ReadFile читает содержимое файла и возвращает его как строку.
func ReadFile(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("ошибка чтения файла %s: %w", filePath, err)
	}
	return string(content), nil
}

// WriteFile записывает переданное содержимое в файл.
func WriteFile(filePath, content string) error {
	if err := os.WriteFile(filePath, []byte(content), os.ModePerm); err != nil {
		return fmt.Errorf("ошибка записи в файл %s: %w", filePath, err)
	}
	return nil
}
