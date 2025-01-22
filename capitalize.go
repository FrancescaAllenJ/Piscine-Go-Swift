package piscine

import "strings"

func Capitalize(s string) string {
	words := strings.Fields(s) // Split the string into words based on whitespace
	for i, word := range words {
		if len(word) > 0 {
			// Capitalize the first letter and lowercase the rest of the word
			words[i] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
		}
	}
	return strings.Join(words, " ") // Join the words back with spaces
}
