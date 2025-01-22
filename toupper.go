package piscine

func ToUpper(s string) string {
	result := []rune(s) // Convert string to a slice of runes for easier character manipulation
	for i, char := range result {
		if char >= 'a' && char <= 'z' {
			result[i] = char - 'a' + 'A' // Convert lowercase to uppercase
		}
	}
	return string(result) // Convert the slice of runes back to a string and return it
}
