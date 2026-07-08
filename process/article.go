package process

import (
	"strings"
)

func FixArticles(word string) string {
	trimmed := strings.Trim(word, ",.;()\" ")
	words := strings.Fields(trimmed)

	for i:= 0; i < len(words)-1; i++ {
		nextWord := words[i+1]

		if len(nextWord) == 0 {
			continue
		}

		firstChNext := rune(nextWord[0])
		isVowels := strings.ContainsRune("aeiouhAEIOUH", firstChNext)

			switch words[i] {
			case "a": if isVowels {
				words[i] = "an"
			}
			case "A": if isVowels {
				words[i] = "An"
			}
			case "an": if !isVowels {
				words[i] = "a"
			}
			case "An": if !isVowels {
				words[i]= "A"
			}
			
		}

	}
	return strings.Join(words, " ")
}


