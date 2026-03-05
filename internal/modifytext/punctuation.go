package modifytext

import (
	"regexp"
	"strings"
)

var (
	whitespaceRe     = regexp.MustCompile(`[^\S\r\n]+`)
	spaceBeforePunct = regexp.MustCompile(`\s+([.,!?;:])`)
	punctToPunct     = regexp.MustCompile(`([.,!?;:])\s+([.,!?;:])`)
	punctFollowedBy  = regexp.MustCompile(`([.,!?;:])([A-Za-z0-9'"])`)
)

// ApplyPunctuationFormatting обрабатывает пунктуацию и пробелы в тексте.
func ApplyPunctuationFormatting(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line == "" {
			continue
		}

		var out strings.Builder
		segmentStart := 0
		depth := 0

		for idx, r := range line {
			switch r {
			case '(':
				if depth == 0 {
					out.WriteString(formatSegment(line[segmentStart:idx]))
					segmentStart = idx
				}
				depth++
			case ')':
				if depth > 0 {
					depth--
					if depth == 0 {
						out.WriteString(line[segmentStart : idx+1])
						segmentStart = idx + 1
					}
				}
			}
		}

		if segmentStart < len(line) {
			if depth == 0 {
				out.WriteString(formatSegment(line[segmentStart:]))
			} else {
				out.WriteString(line[segmentStart:])
			}
		}

		lines[i] = strings.TrimSpace(out.String())
	}
	return strings.Join(lines, "\n")
}

func formatSegment(segment string) string {
	if segment == "" {
		return segment
	}

	segment = whitespaceRe.ReplaceAllString(segment, " ")
	segment = spaceBeforePunct.ReplaceAllString(segment, "$1")
	segment = punctToPunct.ReplaceAllString(segment, "$1$2")
	segment = punctFollowedBy.ReplaceAllString(segment, "$1 $2")
	segment = whitespaceRe.ReplaceAllString(segment, " ")

	return segment
}
