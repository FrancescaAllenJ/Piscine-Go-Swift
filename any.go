package piscine // Package declaration

// Any checks if at least one element in the slice 'a' satisfies the function 'f'.
// It returns true if 'f' returns true for at least one element, otherwise it returns false.
func Any(f func(string) bool, a []string) bool {

	// Iterate over each element in the slice 'a'
	for _, v := range a { // '_' ignores the index, 'v' represents the value at each iteration

		// Apply function 'f' to the current element 'v'
		if f(v) { // If 'f' returns true for this element
			return true // Return true immediately since we only need one match
		}
	}

	// If the loop completes without finding a true case, return false
	return false // This means no element in 'a' satisfied 'f'
}
