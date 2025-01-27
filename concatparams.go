// Package piscine provides utility functions for various tasks.
package piscine

import "strings"

// ConcatParams takes a slice of strings and returns a single string
// with all the arguments concatenated, separated by newline (\n) characters.
func ConcatParams(args []string) string {
	// Use strings.Join to concatenate all elements of the slice with "\n"
	return strings.Join(args, "\n")
}

/*
Explanation of the code:

1. The function takes a parameter `args` of type `[]string` (a slice of strings).
2. The `strings.Join` function is used to concatenate all elements of the slice into a single string, with "\n" as the separator.
3. The result is a single string containing all the arguments separated by newline characters, fulfilling the requirement.
4. If `args` is empty, `strings.Join` will return an empty string, which is the correct behavior in this case.

This implementation is concise and leverages Go's standard library to handle string concatenation efficiently.
*/
