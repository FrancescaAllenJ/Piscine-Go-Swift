package piscine

// Split takes a string and a separator, then returns a slice of strings
// containing the parts of the input string split by the separator.
func Split(s, sep string) []string {
	var result []string
	var temp string
	i := 0

	for i < len(s) {
		// Check if the substring starting at i matches sep
		if len(s)-i >= len(sep) && s[i:i+len(sep)] == sep {
			result = append(result, temp) // Append the collected word
			temp = ""                     // Reset temp for the next word
			i += len(sep)                 // Move past the separator
		} else {
			temp += string(s[i]) // Add character to temp
			i++
		}
	}
	result = append(result, temp) // Append last part after the last separator

	return result
}
