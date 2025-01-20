package piscine

import "github.com/01-edu/z01"

func StrRev(s string) string {

	n := len(s)
	for i := n - 1; i >= 0; i-- {

		z01.PrintRune(rune(s[i]))
	}
	return s
}
