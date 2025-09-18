package piscine

import (
	"fmt"
)

func PrintNbrBase(nbr int, base string) {
	var result []byte
	length := len(base)
	if length < 2 {
		fmt.Println("NV")
	}
	for i := 0; i < length; i++ {
		if base[i] == '-' || base[i] == '+' {
			fmt.Println("NV")
		}
		for j := i + 1; j < length; j++ {
			if base[i] == base[j] {
				fmt.Println("NV")
			}
		}
	}
	if nbr < 0 {
		fmt.Println("-")
		nbr = -nbr
	}
	if nbr == 0 {
		fmt.Printf("%c", base[0])
	}
	for nbr > 0 {
		remainder := nbr % length
		result = append(result, base[remainder])
		nbr = nbr / length
	}
	for i := len(result) - 1; i >= 0; i-- {
		fmt.Printf("%c", result[i])
	}
}
