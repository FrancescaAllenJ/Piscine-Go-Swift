package main

import (
	"os"
	"strconv"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, err1 := strconv.Atoi(os.Args[1])
	b, err2 := strconv.Atoi(os.Args[3])
	operator := os.Args[2]

	if err1 != nil || err2 != nil {
		return
	}

	var result int
	switch operator {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		if b == 0 {
			printString("No division by 0")
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			printString("No modulo by 0")
			return
		}
		result = a % b
	default:
		return
	}

	printResult(result)
}

func printResult(n int) {
	str := strconv.Itoa(n)
	for _, r := range str {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func printString(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
