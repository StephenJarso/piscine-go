package piscine

import (
	"github.com/01-edu/z01"
)

func PrintNbrInOrder(n int) {
	var result []int
	if n == 0 {
		z01.PrintRune('0')
	}
	for n > 0 {
		result = append(result, n%10)
		n /= 10
	}
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[i] > result[j] {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	for _, char := range result {
		z01.PrintRune(rune(char + '0'))
	}
}
