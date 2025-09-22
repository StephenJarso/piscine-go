package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) < 4 {
		fmt.Printf("ERROR: usage tail -c <bytes> <file>\n")
		os.Exit(1)
	}

	n := Atoi(args[2])
	if n <= 0 {
		fmt.Printf("ERROR: invalid byte count\n")
		os.Exit(1)
	}

	data, err := os.ReadFile(args[3])
	if err != nil {
		fmt.Printf("ERROR: %s\n", err.Error())
		os.Exit(1)
	}

	start := 0
	if len(data) > n {
		start = len(data) - n
	}

	fmt.Printf("%s", data[start:])
}

func Atoi(s string) int {
	runes := []rune(s)
	if len(runes) == 0 {
		return 0
	}

	sign := 1
	start := 0
	if runes[0] == '-' {
		sign = -1
		start = 1
	} else if runes[0] == '+' {
		start = 1
	}

	result := 0
	for _, r := range runes[start:] {
		if r < '0' || r > '9' {
			return 0
		}
		result = result*10 + int(r-'0')
	}
	return sign * result
}
