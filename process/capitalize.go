package process

import (
	"strconv"
	"strings"
)

func ConvertCap(text string) string {
	texts := strings.Fields(text)

	for i := 0; i < len(texts); i++ {
		if texts[i] == "(cap)" && i > 0 {
			texts[i-1] = strings.ToUpper(string(texts[i-1][0])) + strings.ToLower(string(texts[i-1][1:]))
			texts = append(texts[:i], texts[i+1:]...)
		}

		if texts[i] == "(cap," && strings.HasSuffix(texts[i+1], ")") {
			n, err := strconv.Atoi(strings.TrimSuffix(texts[i+1], ")"))
			if err == nil {
				for j := 1; j <= n; j++ {
					if i-j >= 0 {
						texts[i-j] =  strings.ToUpper(string(texts[i-j][0])) + strings.ToLower(string(texts[i-j][1:]))

					}
				}
			}
			texts = append(texts[:i], texts[i+2:]...)
			
		}
	}
	return strings.Join(texts, " ")
}