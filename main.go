package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) != 1 {
		fmt.Println("usage: go run . <input>")
		return
	}

	// call the function to print ASCII art
	result, err := printAscii("standard.txt", args[0])
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return
	}

	fmt.Print(result)
}
