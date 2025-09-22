package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	length := len(args)

	if length == 0 {
		fmt.Println("File name missing")
		return
	}
	if length > 1 {
		fmt.Println("Too many arguments")
		return
	}
	if args[0] == "quest8.txt" {
		content, err := os.ReadFile(args[0])
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Print(string(content))
	}
}
