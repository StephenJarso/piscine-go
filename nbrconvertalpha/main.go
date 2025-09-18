package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args
	upper := false
	var letter rune
	length := len(arguments)
	var runes []rune
	if length > 1 && arguments[1] == "--toupper" {
		upper = true
		arguments = arguments[1:]
		length--
	}
	for i := 1; i < length; i++ {
		runes = []rune(arguments[i])
		num := 0
		for _, ch := range runes {
			if ch >= '0' && ch <= '9' {
				num = num*10 + int(ch-'0')
			}
		}
		if num >= 1 && num <= 26 {
			if upper {
				letter := rune('A' + num - 1)
			} else {
				letter := rune('a' + num - 1)
			}
			z01.PrintRune(letter)
		}
		z01.PrintRune(' ')
	}
	z01.PrintRune('\n')
}
