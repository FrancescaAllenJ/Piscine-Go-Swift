package main

import (
	"fmt"
	"io"
	"os"
)

// displayFile reads and prints the content of a given file.
func displayFile(filename string) {
	// Open the file
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Cannot read file")
		return
	}
	defer file.Close() // Ensure the file is closed after reading

	// Read and display the file content
	_, err = io.Copy(os.Stdout, file)
	if err != nil {
		fmt.Println("Cannot read file")
	}
}

func main() {
	// Check the number of arguments
	if len(os.Args) < 2 {
		fmt.Println("File name missing")
		return
	} else if len(os.Args) > 2 {
		fmt.Println("Too many arguments")
		return
	}

	// Call function to display file content
	displayFile(os.Args[1])
}
