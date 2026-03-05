package modifytext

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// Преобразование шестнадцатиричных чисел в десятичные
func ApplyHexTransformation(text string) string {
	re := regexp.MustCompile(`(\w+)\s*\((?i)hex\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		hex := re.FindStringSubmatch(match)[1]
		num := new(big.Int)

		if _, ok := num.SetString(hex, 16); !ok {
			return strings.Replace(match, "(hex)", "", -1)
		}
		return fmt.Sprintf("%s", num.String())
	})
}
