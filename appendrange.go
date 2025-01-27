// AppendRange returns a slice of integers containing values
// between min (inclusive) and max (exclusive).
// If min >= max, it returns nil. The use of `make` is not allowed.
package piscine

func AppendRange(min, max int) []int {
	// If min is greater than or equal to max, return nil as specified
	if min >= max {
		return nil
	}

	// Initialize an empty slice
	var result []int

	// Loop from min to max - 1 and append each value to the slice
	for i := min; i < max; i++ {
		result = append(result, i) // Append the current value to the result slice
	}

	return result // Return the populated slice
}

/*
Explanation of the code:

1. The function takes two integer parameters, `min` and `max`.
2. It checks if `min` is greater than or equal to `max`. If true, it returns `nil` as per the requirement.
3. If `min < max`, it initializes an empty slice called `result` (without using `make`, adhering to the constraints).
4. A `for` loop iterates from `min` (inclusive) to `max` (exclusive), appending each value to the `result` slice using `append`.
5. Finally, the function returns the populated `result` slice.

This logic ensures all values between `min` and `max` (excluding `max`) are included in the slice, meeting the problem's requirements.
*/
