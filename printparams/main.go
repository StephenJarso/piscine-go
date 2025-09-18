package main

import(
	"github.com/01-edu/z01"

	"os"
)

func main() {
	arguments := os.Args
	length := len(arguments)
	var runes []rune

	for i := 0; i < length; i++ {
		runes = []rune(arguments[i])
		for i, ch := range runes {
			z01.PrintRune(ch)
		}
		z01.PrintRune('\n')
	}

}