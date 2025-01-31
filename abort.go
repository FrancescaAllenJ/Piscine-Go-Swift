package piscine

func Abort(a, b, c, d, e int) int {
	// Store the values in a slice
	numbers := []int{a, b, c, d, e}

	// Sort the slice using Bubble Sort (or any sorting method)
	for i := 0; i < len(numbers)-1; i++ {
		for j := 0; j < len(numbers)-1-i; j++ {
			if numbers[j] > numbers[j+1] {
				numbers[j], numbers[j+1] = numbers[j+1], numbers[j] // Swap
			}
		}
	}

	// Return the median (middle element)
	return numbers[2] // The 3rd element (index 2) is the median in a sorted 5-element array
}
