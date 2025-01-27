// Package piscine provides utility functions for various tasks.
package piscine

// MakeRange returns a slice of integers containing values
// between min (inclusive) and max (exclusive).
// If min >= max, it returns nil. The use of `append` is not allowed.
func MakeRange(min, max int) []int {
	// If min is greater than or equal to max, return nil as specified
	if min >= max {
		return nil
	}

	// Calculate the size of the slice
	size := max - min

	// Initialize a slice with the calculated size
	result := make([]int, size)

	// Populate the slice with values from min to max - 1
	for i := 0; i < size; i++ {
		result[i] = min + i
	}

	return result // Return the populated slice
}

/*
Explanation of the code:

1. The function takes two integer parameters, `min` and `max`.
2. It checks if `min` is greater than or equal to `max`. If true, it returns `nil`, fulfilling the condition where no range can be created.
3. For valid inputs (min < max), the function calculates the size of the resulting slice as `max - min`.
4. It uses `make` to create a slice of the exact size required, ensuring no `append` is needed.
5. A `for` loop is used to populate the slice, where each element is computed as `min + i`.
6. Finally, the populated slice is returned, containing all values from `min` (inclusive) to `max` (exclusive).
*/

// Example usage:
package main

import (
	"fmt"
	"piscine" // Replace with the correct import path if needed
)

func main() {
	// Test cases
	fmt.Println(piscine.MakeRange(5, 10)) // Expected output: [5 6 7 8 9]
	fmt.Println(piscine.MakeRange(10, 5)) // Expected output: []
	fmt.Println(piscine.MakeRange(0, 3))  // Expected output: [0 1 2]
	fmt.Println(piscine.MakeRange(0, 0))  // Expected output: []