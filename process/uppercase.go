package process

import (
	"strconv"
	"strings"
)

func UpWord(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if words[i] == "(up)" && i > 0 {
			words[i-1] = strings.ToUpper(words[i-1])
			words = append(words[:i], words[i+1:]...)
		}

		if words[i] == "(up," && strings.HasSuffix(words[i+1], ")") {
			n, err := strconv.Atoi(strings.TrimSuffix(words[i+1], ")")) 
			if err == nil {
				for j := 1; j <= n; j++ {
					if i-j >= 0 {
							words[i-j] = strings.ToUpper(words[i-j])
						}
					}
					
				}
				words = append(words[:i], words[i+2:]...)
			}
		}
		
	return strings.Join(words, " ")
	
}