package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for a:= '0'; a <= '98'; a++ {
		for b := a + 1; b <= '99'; b++ {
			if a < '10' {
				z01.PrintRune('0')
				z01.PrintRune(a)
			} else {
				z01.PrintRune(a / 10)
				z01.PrintRune(a % 10)
			}
			z01.PrintRune(' ')
			if b < '10' {
				z01.PrintRune('0')
				z01.PrintRune(b)
			} else {
				z01.PrintRune(b / 10)
				z01.PrintRune(b % 10)
			}
			if a != '98' || b != '99' {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
