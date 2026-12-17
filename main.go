package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run . path/to/input.cpp")
		return
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	tokens, ok := classify(split(string(data)))
	if !ok {
		fmt.Println("Syntax Error")
		return
	}
	fmt.Println("[" + strings.Join(tokens, ", ") + "]")
}
