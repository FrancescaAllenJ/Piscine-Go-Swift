// Package piscine provides utility functions for various tasks.
package piscine

// ConcatParams takes a slice of strings and returns a single string
// with all the arguments concatenated, separated by newline (\n) characters.
func ConcatParams(args []string) string {
	// If the slice is empty, return an empty string
	if len(args) == 0 {
		return ""
	}

	// Initialize a result string with the first argument
	result := args[0]

	// Loop through the rest of the arguments and concatenate them with "\n"
	for i := 1; i < len(args); i++ {
		result += "\n" + args[i] // Append the current string with a newline separator
	}

	return result
}

/*
Explanation of the code:

1. The function takes a parameter `args` of type `[]string` (a slice of strings).
2. If the slice is empty, it returns an empty string directly.
3. For non-empty slices:
   - The first element is directly assigned to the `result` string.
   - A `for` loop iterates over the remaining elements in the slice, concatenating each element to `result` with a newline (`\n`) separator.
4. The resulting string is returned, meeting the requirements of the task.

This approach avoids importing the `strings` package and implements the concatenation manually while fulfilling the task requirements.
*/
