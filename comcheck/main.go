package main

import (
	"fmt"
	"os"
)

func main() {
	keywords := map[string]bool{
		"01":        true,
		"galaxy":    true,
		"galaxy 01": true,
	}

	for _, arg := range os.Args[1:] {
		if keywords[arg] {
			fmt.Println("Alert!!!")
			return
		}
	}
}
