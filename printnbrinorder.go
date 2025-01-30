package piscine

import "github.com/01-edu/z01"

// PrintNbrInOrder prints the digits of an integer 'n' in ascending order.
func PrintNbrInOrder(n int) {
	// Handle the special case where n is 0
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// Extract digits from the integer and store them in a slice
	var digits []rune
	for n > 0 {
		digit := rune((n % 10) + '0') // Convert last digit to rune
		digits = append(digits, digit)
		n /= 10
	}

	// Sort the digits in ascending order using Bubble Sort (since no standard sorting function is allowed)
	for i := 0; i < len(digits); i++ {
		for j := 0; j < len(digits)-1-i; j++ {
			if digits[j] > digits[j+1] {
				// Swap digits if out of order
				digits[j], digits[j+1] = digits[j+1], digits[j]
			}
		}
	}

	// Print the sorted digits using z01.PrintRune
	for _, d := range digits {
		z01.PrintRune(d)
	}
}
