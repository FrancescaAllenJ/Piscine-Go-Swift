package piscine // Package declaration

// Map applies function f to each element in slice a and returns a slice of bools.
func Map(f func(int) bool, a []int) []bool {
	// Create a new slice 'tab' to store the results of applying function f to each element of 'a'.
	// The length of 'tab' must be the same as 'a' because we need to store a result for each element.
	tab := make([]bool, len(a))

	// Loop through each element in slice 'a'.
	// 'k' is the index of the element, and 'v' is the actual value at that index.
	for k, v := range a {
		// Apply function f to 'v' (the value at index 'k').
		// Store the result (true/false) in 'tab' at the corresponding index 'k'.
		// This ensures that the boolean result for each element in 'a' is stored in the correct position in 'tab'.
		tab[k] = f(v)
	}

	// Return the new slice 'tab', which contains the boolean results for each element in 'a'.
	return tab
}
