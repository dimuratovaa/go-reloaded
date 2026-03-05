package modifytext

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"go-reloaded/internal/transformation_text"
)

type token struct {
	text   string
	isWord bool
}

type modifierMatch struct {
	kind  string
	start int
	end   int
	count int
}

var (
	wordRe = regexp.MustCompile(`[A-Za-z0-9]+(?:[-'][A-Za-z0-9]+)*`)
	intRe  = regexp.MustCompile(`^-?\d+$`)
	hexRe  = regexp.MustCompile(`^[0-9A-Fa-f]+$`)
	binRe  = regexp.MustCompile(`^[01]+$`)
)

// ApplyTransformations выполняет все модификации текста.
func ApplyTransformations(text string) string {
	text = transformation_text.ApplyArticleRulesWithModifierBarrier(text)
	text = applyModifiers(text, nil)
	text = transformation_text.ProcessQuotes(text)
	text = transformation_text.ApplyArticleRules(text)
	text = ApplyPunctuationFormatting(text)
	text = transformation_text.ProcessQuotes(text)
	return text
}

func applyModifiers(text string, allow map[string]bool) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = applyModifiersLine(line, allow)
	}
	return strings.Join(lines, "\n")
}

func applyModifiersLine(line string, allow map[string]bool) string {
	if line == "" {
		return line
	}

	var tokens []token
	var wordIdx []int
	pos := 0

	for {
		match, ok := nextModifier(line, pos, allow)
		if !ok {
			break
		}

		appendTokens(&tokens, &wordIdx, line[pos:match.start])
		applyModifierToTokens(&tokens, wordIdx, match)
		if needsSpace(line, match.start, match.end) {
			if len(tokens) == 0 || !strings.HasSuffix(tokens[len(tokens)-1].text, " ") {
				tokens = append(tokens, token{text: " "})
			}
		}
		pos = match.end
	}

	appendTokens(&tokens, &wordIdx, line[pos:])
	return joinTokens(tokens)
}

func nextModifier(line string, start int, allow map[string]bool) (modifierMatch, bool) {
	for i := start; i < len(line); i++ {
		if line[i] != '(' {
			continue
		}

		kind, kwEnd := parseKeyword(line, i+1)
		if kind == "" || !isModifierKind(kind) || !isAllowed(kind, allow) {
			continue
		}

		end, ok := findClosingParen(line, i)
		if !ok {
			continue
		}

		args := line[kwEnd : end-1]
		count := parseModifierCount(args)

		return modifierMatch{
			kind:  kind,
			start: i,
			end:   end,
			count: count,
		}, true
	}

	return modifierMatch{}, false
}

func parseKeyword(s string, idx int) (string, int) {
	i := idx
	for i < len(s) && unicode.IsSpace(rune(s[i])) {
		i++
	}
	start := i
	for i < len(s) && unicode.IsLetter(rune(s[i])) {
		i++
	}
	if start == i {
		return "", 0
	}
	return strings.ToLower(s[start:i]), i
}

func findClosingParen(s string, start int) (int, bool) {
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1, true
			}
		}
	}
	return 0, false
}

func parseModifierCount(args string) int {
	countExpr, ok := extractCountExpr(args)
	if !ok {
		return 1
	}

	countExpr = strings.TrimSpace(countExpr)
	if countExpr == "" {
		return 0
	}

	countExpr = applyModifiers(countExpr, map[string]bool{"hex": true, "bin": true})
	countExpr = strings.TrimSpace(countExpr)
	if !intRe.MatchString(countExpr) {
		return 0
	}

	count, err := strconv.Atoi(countExpr)
	if err != nil || count <= 0 {
		return 0
	}
	return count
}

func extractCountExpr(args string) (string, bool) {
	depth := 0
	for i, r := range args {
		switch r {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				return args[i+1:], true
			}
		}
	}
	return "", false
}

func applyModifierToTokens(tokens *[]token, wordIdx []int, match modifierMatch) {
	switch match.kind {
	case "up":
		applyCaseTransform(tokens, wordIdx, match.count, strings.ToUpper)
	case "low":
		applyCaseTransform(tokens, wordIdx, match.count, strings.ToLower)
	case "cap":
		applyCaseTransform(tokens, wordIdx, match.count, Capitalize)
	case "hex":
		applyNumberTransform(tokens, wordIdx, 16)
	case "bin":
		applyNumberTransform(tokens, wordIdx, 2)
	}
}

func applyCaseTransform(tokens *[]token, wordIdx []int, count int, transform func(string) string) {
	if count <= 0 {
		return
	}

	remaining := count
	for i := len(wordIdx) - 1; i >= 0 && remaining > 0; i-- {
		idx := wordIdx[i]
		if !containsLetter((*tokens)[idx].text) {
			continue
		}
		(*tokens)[idx].text = transform((*tokens)[idx].text)
		remaining--
	}
}

func applyNumberTransform(tokens *[]token, wordIdx []int, base int) {
	if len(wordIdx) == 0 {
		return
	}
	if hasPunctBeforeModifier(*tokens) {
		return
	}
	idx := wordIdx[len(wordIdx)-1]
	value := (*tokens)[idx].text

	if isQuotedWord(*tokens, idx) {
		return
	}

	switch base {
	case 16:
		if !hexRe.MatchString(value) {
			return
		}
	case 2:
		if !binRe.MatchString(value) {
			return
		}
	}

	num := new(big.Int)
	if _, ok := num.SetString(value, base); !ok {
		return
	}
	(*tokens)[idx].text = num.String()
}

func appendTokens(tokens *[]token, wordIdx *[]int, segment string) {
	for len(segment) > 0 {
		loc := wordRe.FindStringIndex(segment)
		if loc == nil {
			if segment != "" {
				*tokens = append(*tokens, token{text: segment})
			}
			return
		}

		if loc[0] > 0 {
			*tokens = append(*tokens, token{text: segment[:loc[0]]})
		}

		word := segment[loc[0]:loc[1]]
		*tokens = append(*tokens, token{text: word, isWord: true})
		*wordIdx = append(*wordIdx, len(*tokens)-1)
		segment = segment[loc[1]:]
	}
}

func joinTokens(tokens []token) string {
	var builder strings.Builder
	for _, tok := range tokens {
		builder.WriteString(tok.text)
	}
	return builder.String()
}

func isModifierKind(kind string) bool {
	switch kind {
	case "up", "low", "cap", "hex", "bin":
		return true
	default:
		return false
	}
}

func isAllowed(kind string, allow map[string]bool) bool {
	if allow == nil {
		return true
	}
	return allow[kind]
}

func containsLetter(word string) bool {
	for _, r := range word {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func needsSpace(line string, start, end int) bool {
	if start == 0 || end >= len(line) {
		return false
	}
	if isWordChar(line[start-1]) && isWordChar(line[end]) {
		return true
	}
	return isWordChar(line[start-1]) && line[end] == ')'
}

func isWordChar(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')
}

func hasPunctBeforeModifier(tokens []token) bool {
	for i := len(tokens) - 1; i >= 0; i-- {
		if tokens[i].isWord {
			return false
		}
		if strings.TrimSpace(tokens[i].text) != "" {
			return true
		}
	}
	return true
}

func isQuotedWord(tokens []token, idx int) bool {
	if idx == 0 {
		return false
	}
	prev := strings.TrimRight(tokens[idx-1].text, " ")
	if prev == "" {
		return false
	}
	last := prev[len(prev)-1]
	return last == '"' || last == '\''
}
