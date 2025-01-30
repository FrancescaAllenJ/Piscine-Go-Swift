package main

import "fmt"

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

func main() {
	// Declare a point struct and initialize it with default values (0,0)
	points := &point{}

	// Call setPoint to modify the struct values
	setPoint(points)

	// Print the modified values
	fmt.Printf("x = %d, y = %d\n", points.x, points.y)
}
