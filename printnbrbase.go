package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValid(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)
	result := ""

	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	isNegative := nbr < 0
	if isNegative {
		if nbr == -9223372036854775808 {
			result = string(base[-(nbr%baseLen)]) + result
			nbr = -(nbr / baseLen)
		} else {
			nbr = -nbr
		}
	}

	for nbr > 0 {
		result = string(base[nbr%baseLen]) + result
		nbr /= baseLen
	}

	if isNegative {
		z01.PrintRune('-')
	}

	for _, r := range result {
		z01.PrintRune(r)
	}
}

func isValid(base string) bool {
	if len(base) < 2 {
		return false
	}
	seen := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || seen[r] {
			return false
		}
		seen[r] = true
	}
	return true
}
