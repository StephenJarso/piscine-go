package piscine

import (
	"github.com/01-edu/z01"
)

func PrintNbrBase(nbr int, base string) {
	var result []rune
	length := len(base)
	if length < 2 {
		printInvalid()
		return
	}
	for i := 0; i < length; i++ {
		if base[i] == '-' || base[i] == '+' {
			printInvalid()
			return
		}
		for j := i + 1; j < length; j++ {
			if base[i] == base[j] {
				printInvalid()
				return
			}
		}
	}
	if nbr < 0 {
		z01.PrintRune('-')
		nbr = -nbr
	}
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
	}
	for nbr > 0 {
		remainder := nbr % length
		result = append(result, rune(base[remainder]))
		nbr = nbr / length
	}
	for i := len(result) - 1; i >= 0; i-- {
		z01.PrintRune(result[i])
	}
}
func printInvalid() {
	z01.PrintRune('N')
	z01.PrintRune('V')
}
