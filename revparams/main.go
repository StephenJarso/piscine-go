package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args
	var runes []rune
	length := len(arguments)

	for i := length - 1; i > 0; i-- {
		runes = []rune(arguments[i])
		for _, ch := range runes {
			z01.PrintRune(ch)
		}
		z01.PrintRune('\n')
	}
}
