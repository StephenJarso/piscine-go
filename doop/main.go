package main

import (
	"fmt"
	"os"
)

const (
	MaxInt = int64(^uint64(0) >> 1)
	MinInt = -MaxInt - 1
)

func main() {
	args := os.Args[1:]
	if len(args) != 3 {
		return
	}

	a, ok1 := Atoi(args[0])
	b, ok2 := Atoi(args[2])
	op := args[1]

	if !ok1 || !ok2 {
		return
	}

	switch op {
	case "+":
		if checkOverflowAdd(a, b) {
			return
		}
		fmt.Println(a + b)
	case "-":
		if checkOverflowSub(a, b) {
			return
		}
		fmt.Println(a - b)
	case "*":
		if checkOverflowMul(a, b) {
			return
		}
		fmt.Println(a * b)
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		fmt.Println(a / b)
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		fmt.Println(a % b)
	default:
		return
	}
}

func Atoi(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}
	sign := int64(1)
	start := 0
	if s[0] == '-' {
		sign = -1
		start = 1
	} else if s[0] == '+' {
		start = 1
	}

	var result int64
	for i := start; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		d := int64(s[i] - '0')
		if result > (MaxInt-d)/10 {
			return 0, false
		}
		result = result*10 + d
	}
	result *= sign
	if result > MaxInt || result < MinInt {
		return 0, false
	}
	return result, true
}

func checkOverflowAdd(a, b int64) bool {
	if (b > 0 && a > MaxInt-b) || (b < 0 && a < MinInt-b) {
		return true
	}
	return false
}

func checkOverflowSub(a, b int64) bool {
	if (b < 0 && a > MaxInt+b) || (b > 0 && a < MinInt+b) {
		return true
	}
	return false
}

func checkOverflowMul(a, b int64) bool {
	if a == 0 || b == 0 {
		return false
	}
	if a == -1 && b == MinInt {
		return true
	}
	if b == -1 && a == MinInt {
		return true
	}
	if a > MaxInt/b || a < MinInt/b {
		return true
	}
	return false
}
