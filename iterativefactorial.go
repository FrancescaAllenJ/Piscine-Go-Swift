package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 || nb > 20 { // factorial is never a negative number and overflow occurs if over 20
		return 0
	}
	result := 1                // The variable result is used to store the final factorial value as we multiply each number
	for i := 1; i <= nb; i++ { // This loop structure is used to iterate from 1 to nb and compute the factorial
		result *= i // Equivalent to result = result * i | core operation that calculates the factorial
	}
	return result
}
