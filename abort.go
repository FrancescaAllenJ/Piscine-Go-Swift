package piscine

import "sort"

func Abort(a, b, c, d, e int) int {
	numbers := []int{a, b, c, d, e}
	sort.Ints(numbers) // Sort the slice in ascending order

	return numbers[2] // Return the middle element (median)
}
