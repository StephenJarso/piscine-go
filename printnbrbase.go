package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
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
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}
	if nbr < 0 {
		z01.PrintRune('-')
	}
	var result []rune
	for nbr != 0 {
		remainder := nbr % length
		if remainder < 0 {
			remainder += length
		}
		result = append(result, rune(base[remainder]))
		nbr /= length
	}
	for i := len(result) - 1; i >= 0; i-- {
		z01.PrintRune(result[i])
	}
}

func printInvalid() {
	z01.PrintRune('N')
	z01.PrintRune('V')
}
