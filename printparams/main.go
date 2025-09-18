package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args
	length := len(arguments)
	var runes []rune

	for i := 0; i < length; i++ {
		runes = []rune(arguments[i])
		for i, ch := range runes {
			if i > 1 {
				z01.PrintRune(ch)
			}
		}
		z01.PrintRune('\n')
	}
}
