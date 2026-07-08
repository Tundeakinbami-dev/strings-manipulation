package process

import (
	"strconv"
	"strings"
)

func ConvertHex(text string) string {
	texts := strings.Fields(text)
	for i := 0; i < len(texts); i++ {
		if texts[i] == "(hex)" && i > 0 {
			decimal, err := strconv.ParseInt(texts[i-1], 16, 64)
			if err == nil {
				texts[i-1] = strconv.FormatInt(decimal, 10)
			}
			texts = append(texts[:i], texts[i+1:]...)
			i--
		}
	}
	return strings.Join(texts, " ")
}