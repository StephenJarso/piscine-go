package main

import (
	"os"
	
	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args
	name := arguments[0]

	runes := []runes(name)
	z01.PrintRune(runes[0])
}
