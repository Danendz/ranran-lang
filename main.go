package main

import (
	"fmt"
	"gocompiler/lexer"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: go run main.go <filename>")
	}

	filename := os.Args[1]
	fmt.Println(filename)

	bytes, err := os.ReadFile(filename)

	if err != nil {
		log.Fatal("Unable to read file")
	}

	source := string(bytes)

	fmt.Println("LEXER:")
	tokens := lexer.NewLexer(source).Tokenize()

	for _, tok := range tokens {
		fmt.Println(tok.ToString())
	}
}
