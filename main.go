// TEST: go mod init parser-cpp
// go run . acc.cpp

package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Syntax Error")
		return
	}

	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Syntax Error")
		return
	}

	// SPLITTER -> slice lexemes
	lexemes := split(string(content))
	if len(lexemes) == 0 {
		fmt.Println("Syntax Error")
		return
	}

	// VALIDATOR & DETECTOR
	tokens, accepted := multiDFA(lexemes)
	if !accepted {
		fmt.Println("Syntax Error")
		return
	}

	fmt.Print("[")
	for i, token := range tokens {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(token)
	}
	fmt.Println("]")
}
