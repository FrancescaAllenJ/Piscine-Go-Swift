package main

import "github.com/01-edu/z01"

// Define a struct to represent a point with x and y coordinates
type point struct {
	x int
	y int
}

// setPoint modifies the values of x and y in the given point struct
func setPoint(ptr *point) {
	ptr.x = 42 // Set x to 42
	ptr.y = 21 // Set y to 21
}

// printNumber prints an integer using `z01.PrintRune`
func printNumber(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// Store digits in a slice to print in the correct order
	var digits []rune
	neg := false

	// Handle negative numbers (not needed here but for completeness)
	if n < 0 {
		neg = true
		n = -n
	}

	// Extract digits from the number
	for n > 0 {
		digits = append(digits, rune(n%10+'0')) // Convert last digit to rune
		n /= 10
	}

	// Print negative sign if needed
	if neg {
		z01.PrintRune('-')
	}

	// Print digits in reverse order
	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}

// printStr prints a string using `z01.PrintRune`
func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

// main function
func main() {
	points := &point{} // Create a pointer to a `point` struct

	setPoint(points) // Modify `x` and `y` values

	// Print "x = "
	printStr("x = ")
	printNumber(points.x) // Print the value of `x`
	z01.PrintRune(',')    // Print ","
	z01.PrintRune(' ')    // Print space

	// Print "y = "
	printStr("y = ")
	printNumber(points.y) // Print the value of `y`
	z01.PrintRune('\n')   // Print newline
}
