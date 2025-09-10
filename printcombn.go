package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n > 9 {
		return
	}

	digits := make([]rune, n)

	for i := 0; i < n; i++ {
		digits[i] = rune('0' + i)
	}

	for {
		for _, d := range digits {
			z01.PrintRune(d)
		}

		if digits[0] == rune('9'-n+1) {
			break
		}
		z01.PrintRune(',')
		z01.PrintRune(' ')

		for i := n - 1; i >= 0; i-- {
			if digits[i] < rune('9'-(n-1-i)) {
				digits[i]++
				for j := i + 1; j < n; j++ {
					digits[j] = digits[j-1] + 1
				}
				break
			}
		}
	}
	z01.PrintRune('\n')
}
