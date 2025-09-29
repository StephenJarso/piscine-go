package piscine

import "github.com/01-edu/z01"


ffunc printInteger(n int) {
	z01.PrintRune(rune(n/10 + '0'))
	z01.PrintRune(rune(n%10 + '0'))
}

func DescendComb() {
	for i := 99; i >= 1; i-- {
		for j := i - 1; j >= 0; j-- {
			printInteger(i)
			z01.PrintRune(' ')
			printInteger(j)
			if i != 1 || j != 0 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
}
