package piscine

import "github.com/01-edu/z01"

// PrintWordsTables prints each element of the string slice on a new line.
func PrintWordsTables(a []string) {
	for _, word := range a {
		for _, char := range word {
			z01.PrintRune(char) // Print each character in the word
		}
		z01.PrintRune('\n') // Print newline after each word
	}
}
