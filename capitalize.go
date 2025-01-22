package piscine

func Capitalize(s string) string {
	var result []rune
	wordStarted := false // Flag to indicate when a new word starts

	for _, char := range s {
		// Check if the character is alphanumeric (letters or digits)
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') {
			if !wordStarted {
				// Capitalize the first character of the word
				if char >= 'a' && char <= 'z' {
					char -= 32 // Convert lowercase to uppercase
				}
				wordStarted = true
			} else {
				// Convert the remaining characters to lowercase
				if char >= 'A' && char <= 'Z' {
					char += 32 // Convert uppercase to lowercase
				}
			}
			result = append(result, char)
		} else {
			// If the character is not alphanumeric, just add it to the result
			result = append(result, char)
			wordStarted = false // Reset the flag when non-alphanumeric character is found
		}
	}

	return string(result)
}