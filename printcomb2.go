package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := 0; i <= 98; i++ { // Loop for the first number
		for j := i + 1; j <= 99; j++ { // Loop for the second number (greater than i)
			// Print first number (i) as two digits
			z01.PrintRune(rune(i/10) + '0') // Print tens digit
			z01.PrintRune(rune(i%10) + '0') // Print ones digit
			z01.PrintRune(' ')              // Space between two numbers

			// Print second number (j) as two digits
			z01.PrintRune(rune(j/10) + '0') // Print tens digit
			z01.PrintRune(rune(j%10) + '0') // Print ones digit

			// Avoid printing ", " after the last combination (98 99)
			if i == 98 && j == 99 {
				z01.PrintRune('\n') // Print newline at the end
				continue
			}
			// Print ", " for separation
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
	}
}
