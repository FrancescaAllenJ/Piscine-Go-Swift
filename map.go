package piscine // Package declaration

// Map applies function f to each element in slice a and returns a slice of bools
func Map(f func(int) bool, a []int) []bool {
	tab := make([]bool, len(a)) // Create a boolean slice with the same length as a

	for k, v := range a { // Loop through slice a, k = index, v = value
		tab[k] = f(v) // Apply function f to v and store the result in tab at index k
	}

	return tab // Return the new slice with boolean values
}
