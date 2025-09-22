package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		data, err := os.ReadFile("/dev/stdin")
		if err != nil {
			printString(err.Error())
			z01.PrintRune('\n')
			return
		}
		printString(string(data))
		return
	}
	for i, fileName := range args {
		data, err := os.ReadFile(fileName)
		if err != nil {
			printString(err.Error())
			z01.PrintRune('\n')
			continue
		}

		if i > 0 {
			z01.PrintRune('\n')
		}
		printString(string(data))
	}
}

func printString(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}
