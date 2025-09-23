package main

import (
	"os"
)

func Atoi(str string) int {
	if len(str) == 0 {
		return 0
	}
	sign := 1
	start := 0
	if str[0] == '-' {
		sign = -1
		start = 1
	} else if str[0] == '+' {
		start = 1
	}
	var sum int
	for i := start; i < len(str); i++ {
		if str[i] < '0' || str[i] > '9' {
			return 0
		}
		sum = sum*10 + int(str[i]-'0')
	}
	return sum * sign
}

func RevString(str string) string {
	var rev string
	for i := len(str) - 1; i >= 0; i-- {
		rev += string(str[i])
	}
	return rev
}

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	var str string
	for n > 0 {
		str += string(rune(n%10) + '0')
		n /= 10
	}
	return sign + RevString(str)
}

func main() {
	args := os.Args
	if len(args) != 4 {
		return
	}
	a := Atoi(args[1])
	b := Atoi(args[3])
	op := args[2]

	var result int
	switch op {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		if b == 0 {
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		result = a % b
	default:
		return
	}

	os.Stdout.Write([]byte(Itoa(result) + "\n"))
}
