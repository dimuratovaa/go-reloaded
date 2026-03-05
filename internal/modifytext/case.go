package modifytext

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// isWord проверяет, содержит ли строка хотя бы одну букву.
func isWord(word string) bool {
	for _, r := range word {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// transformText применяет заданную трансформацию к последним count словам.
func transformText(text, pattern string, transformFunc func(string) string) string {
	re := regexp.MustCompile(`^(.+?)\s*\((?i)` + pattern + `(,\s*(\d+))?\)`)

	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = re.ReplaceAllStringFunc(line, func(match string) string {
			submatches := re.FindStringSubmatch(match)
			if len(submatches) < 2 {
				return match
			}

			words := strings.Fields(submatches[1])
			count := parseCount(submatches)

			for j := len(words) - 1; j >= 0 && count > 0; j-- {
				if !isWord(words[j]) {
					continue
				}
				words[j] = transformFunc(cleanASCII(words[j]))
				count--
			}
			return strings.Join(words, " ")
		})
	}
	return strings.Join(lines, "\n")
}

// parseCount парсит количество слов для модификации.
func parseCount(submatches []string) int {
	if len(submatches) > 3 && submatches[3] != "" {
		if count, err := strconv.Atoi(submatches[3]); err == nil {
			return count
		}
	}
	return 1
}

// cleanASCII удаляет не-ASCII символы из слова.
func cleanASCII(word string) string {
	var builder strings.Builder
	for _, r := range word {
		if r <= 127 {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

// Capitalize делает первую букву заглавной, остальные — строчными.
func Capitalize(word string) string {
	if len(word) == 0 {
		return word
	}
	return strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
}

// ApplyUpTransformation преобразует последние N слов в верхний регистр.
func ApplyUpTransformation(text string) string {
	return transformText(text, "up", strings.ToUpper)
}

// ApplyLowTransformation преобразует последние N слов в нижний регистр.
func ApplyLowTransformation(text string) string {
	return transformText(text, "low", strings.ToLower)
}

// ApplyCapTransformation делает заглавной первую букву последних N слов.
func ApplyCapTransformation(text string) string {
	return transformText(text, "cap", Capitalize)
}
