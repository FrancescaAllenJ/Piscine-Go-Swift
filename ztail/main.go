ackage main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// readLastLines reads and prints the last 'n' lines of a file.
func readLastLines(filename string, n int) {
	// Open the file
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open %s: no such file or directory\n", filename)
		os.Exit(1) // Return a non-zero exit status
	}
	defer file.Close()

	// Read the file line by line and store them in a slice
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	// Handle scanning errors
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading file %s\n", filename)
		os.Exit(1)
	}

	// Determine the starting index to print last 'n' lines
	start := len(lines) - n
	if start < 0 {
		start = 0
	}

	// Print the last 'n' lines
	for i := start; i < len(lines); i++ {
		fmt.Println(lines[i])
	}
}

func main() {
	// Check for valid arguments
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run . -c <number> <file1> [<file2> ...]")
		os.Exit(1)
	}

	// Validate the `-c` flag
	if os.Args[1] != "-c" {
		fmt.Println("Usage: go run . -c <number> <file1> [<file2> ...]")
		os.Exit(1)
	}

	// Convert the count argument to an integer
	n, err := strconv.Atoi(os.Args[2])
	if err != nil || n <= 0 {
		fmt.Println("Invalid number of lines")
		os.Exit(1)
	}

	// Process each file argument
	for i := 3; i < len(os.Args); i++ {
		if len(os.Args) > 4 { // If multiple files, print filename before content
			fmt.Printf("\n==> %s <==\n", os.Args[i])
		}
		readLastLines(os.Args[i], n)
	}
}
