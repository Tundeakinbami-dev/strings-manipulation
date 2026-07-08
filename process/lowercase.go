package process

import (
	"strconv"
	"strings"
)

func LowWord(text string) string {
	texts := strings.Fields(text)

	for i := len(texts)-1; i >= 0; i-- {
		if texts[i] == "(low)" && i > 0 {
			texts[i-1] = strings.ToLower(texts[i-1])
			texts = append(texts[:i], texts[i+1:]...)
		}

		if texts[i] == "(low," && strings.HasSuffix(texts[i+1], ")") {
			n, err := strconv.Atoi(strings.TrimSuffix(texts[i+1], ")"))
			if err == nil {
				for j := 1; j <= n; j++ {
					if i-j >= 0 {
						texts[i-j] = strings.ToLower(texts[i-j])
					}
				}

			}
			texts = append(texts[:i], texts[i+2:]...)
		}
	}
	return strings.Join(texts, " ")
}