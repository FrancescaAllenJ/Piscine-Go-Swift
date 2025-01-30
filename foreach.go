package piscine

// ForEach takes a function f and applies it to each element in the slice a.
func ForEach(f func(int), a []int) {
	// Iterate over each element in the slice a
	for _, res := range a {
		// Apply the function f to the current element
		f(res)
	}
}
