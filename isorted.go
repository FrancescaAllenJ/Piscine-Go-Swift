package piscine // Package declaration

// IsSorted checks if the slice 'a' is sorted based on the comparison function 'f'.
// The function 'f' takes two integers and returns:
// - A negative value if the first is less than the second (ascending order).
// - Zero if they are equal.
// - A positive value if the first is greater than the second (descending order).
func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) > 1 { // Only check if there are at least two elements

		// Check if the array is sorted in ascending order
		if f(a[0], a[1]) >= 0 {
			for i := 0; i < len(a)-1; i++ {
				if f(a[i], a[i+1]) < 0 { // If an element is smaller than the next, it's not sorted
					return false
				}
			}
		}

		// Check if the array is sorted in descending order
		if f(a[0], a[1]) <= 0 {
			for i := 0; i < len(a)-1; i++ {
				if f(a[i], a[i+1]) > 0 { // If an element is greater than the next, it's not sorted
					return false
				}
			}
		}
	}

	return true // If none of the conditions failed, the array is sorted
}
