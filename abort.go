package piscine

func Abort(a, b, c, d, e int) int {
	nums := [5]int{a, b, c, d, e}

	// Simple sorting algorithm (Selection Sort)
	for i := 0; i < 4; i++ {
		minIdx := i
		for j := i + 1; j < 5; j++ {
			if nums[j] < nums[minIdx] {
				minIdx = j
			}
		}
		nums[i], nums[minIdx] = nums[minIdx], nums[i]
	}

	// Return the median (middle element after sorting)
	return nums[2]
}
