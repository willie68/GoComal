package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/common-nighthawk/go-figure"
	"github.com/willie68/gocomal/internal/tokenizer"
)

func main() {
	myFigure := figure.NewFigure("Go Comal", "", true)
	myFigure.Print()

	autoNumber := false

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("err: %v\r\n", err)
		}
		tokens, err := tokenizer.Tokenize(line)
		if err != nil {
			fmt.Printf("err: %v\r\n", err)
		}
		if len(tokens) > 0 {
			switch tokens[0] {
			case tokenizer.EXIT:
				os.Exit(0)
			}
		}
	}
}
