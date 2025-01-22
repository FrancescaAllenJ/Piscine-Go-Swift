package piscine

func ToLower(s string) string {
	result := []rune(s) // Convert the string to a slice of runes
	for i, char := range result {
		if char >= 'A' && char <= 'Z' {
			result[i] = char + 'a' - 'A' // Convert uppercase to lowercase
		}
	}
	return string(result) // Convert the rune slice back to a string
}
