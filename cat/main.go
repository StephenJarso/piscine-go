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
	prevEndedWithNewline := true
	for _, fileName := range args {
		data, err := os.ReadFile(fileName)
		if err != nil {
			printString(err.Error())
			z01.PrintRune('\n')
			prevEndedWithNewline = true
			continue
		}
		if !prevEndedWithNewline {
			z01.PrintRune('\n')
		}
		printString(string(data))
		if len(data) > 0 && data[len(data)-1] == '\n' {
			prevEndedWithNewline = true
		} else {
			prevEndedWithNewline = false
		}
	}
}

func printString(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}
