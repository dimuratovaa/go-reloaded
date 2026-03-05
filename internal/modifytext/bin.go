package modifytext

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Преобразование бинарных чисел в десятичные
func ApplyBinTransformation(text string) string {
	re := regexp.MustCompile(`(\w+)\s*\((?i)bin\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		bin := re.FindStringSubmatch(match)[1]
		dec, err := strconv.ParseInt(bin, 2, 0)
		if err != nil {
			return strings.Replace(match, "(bin)", "", -1)
		}
		return fmt.Sprintf("%d", dec)
	})
}
