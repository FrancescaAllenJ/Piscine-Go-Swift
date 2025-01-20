package piscine

import "github.com/01-edu/z01"

func FirstRune(s string) rune {
    if len(s) == 0 {
        return 0
    }
    return rune(s[0])
}