package process

import (
	"strconv"
	"strings"
)

func ConvertBin(word string) string {
	words := strings.Fields(word)

	for i := len(words)-1; i >= 0; i-- {
		if words[i] == "(bin)" && i >= 0 {
			decimal, err := strconv.ParseInt(words[i-1], 2, 64)
			if err == nil {
				words[i-1] = strconv.FormatInt(decimal, 10)
				words = append(words[:i], words[i+1:]...)
			}
		}
	}
	return strings.Join(words, " ")
	
}