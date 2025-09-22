package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) < 3 || args[0] != "-c" {
		fmt.Printf("Usage: %s -c <bytes> <file> [file...]\n", os.Args[0])
		os.Exit(1)
	}

	n := Atoi(args[1])
	if n <= 0 {
		fmt.Printf("ERROR: invalid byte count\n")
		os.Exit(1)
	}

	files := args[2:]
	hadErr := false
	prevEndedWithNewline := true

	for i, fname := range files {
		data, err := os.ReadFile(fname)
		if err != nil {
			fmt.Printf("%s\n", err.Error())
			hadErr = true
			prevEndedWithNewline = false
			continue
		}

		if i > 0 && !prevEndedWithNewline {
			fmt.Printf("\n")
		}

		if len(files) > 1 {
			fmt.Printf("==> %s <==\n", fname)
		}

		start := 0
		if len(data) > n {
			start = len(data) - n
		}
		fmt.Printf("%s", data[start:])

		if len(data) > 0 && data[len(data)-1] == '\n' {
			prevEndedWithNewline = true
		} else {
			prevEndedWithNewline = false
		}
	}

	if hadErr {
		os.Exit(1)
	}
}

func Atoi(s string) int {
	if len(s) == 0 {
		return 0
	}
	sign := 1
	start := 0
	if s[0] == '-' {
		sign = -1
		start = 1
	} else if s[0] == '+' {
		start = 1
	}
	res := 0
	for i := start; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		res = res*10 + int(s[i]-'0')
	}
	return sign * res
}
