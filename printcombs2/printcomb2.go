package piscine
import "github.com/01-edu/z01"
func PrintComb2 () {
	for i := '10' ; i <= 99; i++ {	
	for j := i + 1; j <= 99; j++ {
		
		if i == '1' && j == '2' {
		z01.PrintRune(i,j)
		z01.PrintRune('\n')
	}
}
} 
