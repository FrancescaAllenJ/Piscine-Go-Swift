package main

import (
	"fmt"
	"strings"
)

// SplitWhiteSpaces takes a string and splits it into words based on white spaces (spaces, tabs, and newlines).
// It returns a slice of strings containing the words.
func SplitWhiteSpaces(s string) []string {
	// Use strings.Fields, which automatically splits the string based on any whitespace (spaces, tabs, newlines, etc.)
	return strings.Fields(s)
}

func main() {
	testString := "Hello\tWorld\nThis is\tGo!"
	words := SplitWhiteSpaces(testString)
	fmt.Println(words) // Output: ["Hello" "World" "This" "is" "Go!"]
}
