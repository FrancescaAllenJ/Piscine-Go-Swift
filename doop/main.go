package main

import (
	"os"
	"strconv"

	"github.com/01-edu/z01"
)

const maxInt = 9223372036854775807
const minInt = -9223372036854775808

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, err1 := strconv.ParseInt(os.Args[1], 10, 64)
	b, err2 := strconv.ParseInt(os.Args[3], 10, 64)
	operator := os.Args[2]

	if err1 != nil || err2 != nil {
		return
	}

	var result int64
	switch operator {
	case "+":
		if (b > 0 && a > maxInt-b) || (b < 0 && a < minInt-b) {
			return
		}
		result = a + b
	case "-":
		if (b > 0 && a < minInt+b) || (b < 0 && a > maxInt+b) {
			return
		}
		result = a - b
	case "*":
		if a != 0 && (b > maxInt/a || b < minInt/a) {
			return
		}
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

func printResult(n int64) {
	str := strconv.FormatInt(n, 10)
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
