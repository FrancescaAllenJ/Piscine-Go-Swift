package piscine // Package declaration

// Fibonacci returns the Fibonacci number at the given index using recursion.
// If index is negative, it returns -1 as per the problem statement.
func Fibonacci(index int) int {
	// Base case: Negative index returns -1 (invalid case)
	if index < 0 {
		return -1
	}

	// Base cases: Fibonacci(0) = 0, Fibonacci(1) = 1
	if index == 0 {
		return 0
	}
	if index == 1 {
		return 1
	}

	// Recursive case: Fibonacci(n) = Fibonacci(n-1) + Fibonacci(n-2)
	return Fibonacci(index-1) + Fibonacci(index-2)
}
