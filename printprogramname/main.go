package main

import (
	"os"
	"path/filepath"

	"github.com/01-edu/z01"
)

func main() {
	programName := filepath.Base(os.Args[0])

	for _, r := range programName {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
