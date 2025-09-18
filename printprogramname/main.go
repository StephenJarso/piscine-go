package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args
	name := arguments[0]

	runes := []rune(name)
	for _, i := range runes {
		z01.PrintRune(i)
	}
	z01.PrintRune('\n')
}
