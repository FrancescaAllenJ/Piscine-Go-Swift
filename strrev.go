package piscine

func StrRev(s string) string {
	reverse := ""            // Initialize an empty string to store the reversed result
	for _, char := range s { // Loop through each character in the string
		reverse = string(char) + reverse // Prepend each character to "reverse"
	}
	return reverse // Return the reversed string
}
