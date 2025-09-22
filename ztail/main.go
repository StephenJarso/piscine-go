package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	args := os.Args[1:]
	if len(args) < 3 || args[0] != "-c" {
		fmt.Printf("Usage: %s -c <bytes> <file> [file...]\n", os.Args[0])
		os.Exit(1)
	}
	n, err := strconv.Atoi(args[1])
	if err != nil || n < 0 {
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
