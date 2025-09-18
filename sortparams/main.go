package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args
	var runes []rune
	length := len(arguments)

	for i := 1; i < length; i++ {
		for j := i + 1; j < length; j++ {
			if arguments[i] > arguments[j] {
				arguments[i], arguments[j] = arguments[j], arguments[i]
			}
		}
	}
	for i := 1; i < length; i++ {
		runes = []rune(arguments[i])
		for _, ch := range runes {
			z01.PrintRune(ch)
		}
		z01.PrintRune('\n')

	}
}
