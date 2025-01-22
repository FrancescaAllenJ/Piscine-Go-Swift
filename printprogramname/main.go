package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	programName := os.Args[0]
	if len(programName) > 2 && programName[:2] == "./" {
		programName = programName[2:]
	}

	for _, r := range programName {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
