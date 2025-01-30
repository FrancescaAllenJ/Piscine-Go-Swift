package main

import (
	"os"
)

// printStr prints a string character by character.
func printStr(s string) {
	for _, r := range s { // Loop through each rune (character) in the string
		os.Stdout.WriteString(string(r)) // Print the character
	}
	os.Stdout.WriteString("\n") // Print a newline after the string
}

// isEven checks if a given number is even.
func isEven(nbr int) bool {
	if nbr%2 == 0 { // If the remainder when divided by 2 is 0, the number is even
		return true
	}
	return false
}

func main() {
	// Get the number of command-line arguments (excluding the program name)
	lengthOfArg := len(os.Args) - 1

	// Define messages for even and odd argument counts
	EvenMsg := "I have an even number of arguments"
	OddMsg := "I have an odd number of arguments"

	// Check if the number of arguments is even or odd and print the corresponding message
	if isEven(lengthOfArg) {
		printStr(EvenMsg) // Print the even message
	} else {
		printStr(OddMsg) // Print the odd message
	}
}
