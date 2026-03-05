package transformation_text

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	silentHWords = regexp.MustCompile(`^(honours?|heiress|heirloom|heirship|herb(al|icide)?|mfa|mph|msw|nba|nfl|nra|nsc|nco|npr|hour|honou?r(arium|ary)?|nasa|un|eu|uk|usc|ufo|honest|heir|honesty|mba|fbi|x-ray)\b`)
	vowelRegex   = regexp.MustCompile(`^[aeiouAEIOU]`)
	wordRe       = regexp.MustCompile(`[A-Za-z0-9]+(?:[-'][A-Za-z0-9]+)*`)
)

// Проверка, начинается ли слово с гласного звука
func isVowelStart(word string) bool {
	if len(word) == 0 {
		return false
	}
	return vowelRegex.MatchString(word) || silentHWords.MatchString(strings.ToLower(word))
}

// Преобразование артиклей (a -> an и наоборот) с сохранением переносов строк
func ApplyArticleRules(text string) string {
	return applyArticleRules(text, false)
}

func ApplyArticleRulesWithModifierBarrier(text string) string {
	return applyArticleRules(text, true)
}

func applyArticleRules(text string, stopAtModifier bool) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		tokens, wordIdx := tokenizeWords(line)
		if len(wordIdx) == 0 {
			continue
		}

		for wi, idx := range wordIdx {
			current := tokens[idx].text
			lowerCurrent := strings.ToLower(current)
			if lowerCurrent != "a" && lowerCurrent != "an" {
				continue
			}

			nextIdx := nextWordIndex(tokens, wordIdx, wi+1, stopAtModifier)
			if nextIdx == -1 {
				continue
			}

			nextWord := tokens[nextIdx].text
			nextLower := strings.ToLower(nextWord)
			if isArticle(nextLower) || nextLower == "or" || nextLower == "and" {
				continue
			}

			if isVowelStart(nextWord) {
				tokens[idx].text = formatArticle("an", current)
			} else {
				tokens[idx].text = formatArticle("a", current)
			}
		}

		lines[i] = joinTokens(tokens)
	}

	return strings.Join(lines, "\n")
}

// Проверка, является ли слово артиклем (a/an)
func isArticle(word string) bool {
	lw := strings.ToLower(word)
	return lw == "a" || lw == "an"
}

// Форматирование артикля в зависимости от регистра исходного слова.
func formatArticle(article, original string) string {
	if original == "" {
		return article
	}

	upper := strings.ToUpper(original) == original
	if upper && len(original) > 1 {
		return strings.ToUpper(article)
	}

	if unicode.IsUpper(rune(original[0])) {
		return strings.ToUpper(article[:1]) + strings.ToLower(article[1:])
	}

	return strings.ToLower(article)
}

type wordToken struct {
	text   string
	isWord bool
}

func tokenizeWords(line string) ([]wordToken, []int) {
	var tokens []wordToken
	var wordIdx []int
	rest := line

	for len(rest) > 0 {
		loc := wordRe.FindStringIndex(rest)
		if loc == nil {
			if rest != "" {
				tokens = append(tokens, wordToken{text: rest})
			}
			break
		}

		if loc[0] > 0 {
			tokens = append(tokens, wordToken{text: rest[:loc[0]]})
		}

		word := rest[loc[0]:loc[1]]
		tokens = append(tokens, wordToken{text: word, isWord: true})
		wordIdx = append(wordIdx, len(tokens)-1)
		rest = rest[loc[1]:]
	}

	return tokens, wordIdx
}

func joinTokens(tokens []wordToken) string {
	var builder strings.Builder
	for _, tok := range tokens {
		builder.WriteString(tok.text)
	}
	return builder.String()
}

func nextWordIndex(tokens []wordToken, wordIdx []int, start int, stopAtModifier bool) int {
	for i := start; i < len(wordIdx); i++ {
		idx := wordIdx[i]
		if isModifierWord(tokens, idx) {
			if stopAtModifier {
				return -1
			}
			continue
		}
		return idx
	}
	return -1
}

func isModifierWord(tokens []wordToken, idx int) bool {
	if idx <= 0 || idx >= len(tokens)-1 {
		return false
	}
	word := strings.ToLower(tokens[idx].text)
	if word != "up" && word != "low" && word != "cap" && word != "hex" && word != "bin" {
		return false
	}
	prev := tokens[idx-1].text
	next := tokens[idx+1].text
	return strings.Contains(prev, "(") && (strings.Contains(next, ")") || strings.Contains(next, ","))
}
