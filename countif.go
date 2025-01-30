package piscine // Package declaration

// CountIf counts the number of elements in the slice 'tab' that satisfy the function 'f'.
// It returns the count of elements for which 'f' returns true.
func CountIf(f func(string) bool, tab []string) int {
	nb := 0 // Initialize a counter to keep track of matches

	// Iterate over each element in the slice 'tab'
	for _, v := range tab { // '_' ignores the index, 'v' represents the value at each iteration
		if f(v) { // If function 'f' returns true for this element
			nb++ // Increment the counter
		}
	}

	return nb // Return the total count of matching elements
}
