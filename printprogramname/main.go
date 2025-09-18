package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	name := os.Args[0]

	for i, ch := range name {
		if i > 1 {
			z01.PrintRune(ch)
		}
	}
	z01.PrintRune('\n')
}
