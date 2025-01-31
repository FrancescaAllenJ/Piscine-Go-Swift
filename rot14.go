package piscine

import "github.com/01-edu/z01"

// Rot14 applies the ROT14 cipher to a given string
func Rot14(s string) string {
	// Create a slice of runes with the same length as the input string
	result := make([]rune, len(s))

	// Iterate over each character in the input string
	for i, char := range s {
		// Check if the character is an uppercase letter
		if char >= 'A' && char <= 'Z' {
			result[i] = 'A' + (char-'A'+14)%26
			// Check if the character is a lowercase letter
		} else if char >= 'a' && char <= 'z' {
			result[i] = 'a' + (char-'a'+14)%26
		} else {
			// If it's not a letter, keep it unchanged
			result[i] = char
		}
	}

	// Convert the rune slice back to a string and return it
	return string(result)
}

// PrintRot14 prints the ROT14 transformed string using z01.PrintRune
func PrintRot14(s string) {
	result := Rot14(s)
	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func main() {
	// Example usage
	PrintRot14("Hello, World!") // Output: Vszzc, Kcfzr!
}
