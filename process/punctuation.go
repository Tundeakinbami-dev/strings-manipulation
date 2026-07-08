package process

import "strings"

func FixPunctuation(text string) string {
	punctuation := []string{",", ".", "!", "?", "(", ")", ":", ";", "\" "}
	alphanum := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	text = strings.ReplaceAll(text, "' ", "'")
	text = strings.ReplaceAll(text, " '", "'")
	text = strings.ReplaceAll(text, "( ", " (")


	for _, p := range punctuation {
		text = strings.ReplaceAll(text, " "+p, p)
	}

	for _, p := range punctuation {
		for _, ch := range alphanum {
			text = strings.ReplaceAll(text, p+string(ch), p+" "+string(ch))
		}
	}

	return text
}