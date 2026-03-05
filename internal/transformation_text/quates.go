package transformation_text

import (
	"regexp"
	"strings"
)

var (
	singleQuotes        = regexp.MustCompile(`'\s*([^']*?)\s*'`)
	doubleQuotes        = regexp.MustCompile(`"\s*([^"]*?)\s*"`)
	missingOpenQuote    = regexp.MustCompile(`([A-Za-z0-9])(['"])([A-Za-z])`)
	spaceAfterOpenQuote = regexp.MustCompile(`(^|\s)(['"])\s+([A-Za-z0-9])`)
	spaceBeforeQuote    = regexp.MustCompile(`([A-Za-z0-9])\s+(['"])\s+([A-Za-z0-9])`)
	whitespaceRe        = regexp.MustCompile(`\s{2,}`)
	emptySingle         = regexp.MustCompile(`'\s+'`)
	emptyDouble         = regexp.MustCompile(`"\s+"`)
)

// ProcessQuotes обрабатывает кавычки, апострофы и пробелы в строке, сохраняя переносы строк
func ProcessQuotes(text string) string {
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.NewReplacer(
			"‘", "'",
			"’", "'",
			"“", "\"",
			"”", "\"",
		).Replace(line)

		line = singleQuotes.ReplaceAllString(line, "'$1'")
		line = doubleQuotes.ReplaceAllString(line, "\"$1\"")
		line = emptySingle.ReplaceAllString(line, "''")
		line = emptyDouble.ReplaceAllString(line, "\"\"")

		line = separateAdjacentQuotes(line, '\'')
		line = separateAdjacentQuotes(line, '"')

		line = missingOpenQuote.ReplaceAllString(line, "$1 $2$3")
		line = spaceAfterOpenQuote.ReplaceAllString(line, "$1$2$3")
		line = spaceBeforeQuote.ReplaceAllString(line, "$1$2 $3")
		line = whitespaceRe.ReplaceAllString(line, " ")

		lines[i] = strings.TrimRight(line, " ")
	}

	return strings.Join(lines, "\n")
}

func separateAdjacentQuotes(line string, quote byte) string {
	if !strings.ContainsRune(line, rune(quote)) {
		return line
	}

	var out strings.Builder
	i := 0
	for i < len(line) {
		if line[i] != quote {
			out.WriteByte(line[i])
			i++
			continue
		}

		j := i + 1
		for j < len(line) && line[j] != quote {
			j++
		}
		if j >= len(line) {
			out.WriteByte(line[i])
			i++
			continue
		}

		out.WriteString(line[i : j+1])
		i = j + 1
		if i < len(line) && line[i] == quote {
			out.WriteByte(' ')
		}
	}

	return out.String()
}
