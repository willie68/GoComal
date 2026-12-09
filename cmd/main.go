package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/common-nighthawk/go-figure"
	"github.com/willie68/gocomal/internal/repl"
)

// Version is set via ldflags during build (e.g., by goreleaser).
var Version = "dev"

func main() {
	restoreCursor := setBlockCursor()
	defer restoreCursor()

	figure.NewFigure("Go Comal", "", true).Print()
	fmt.Printf("Version %s\n", Version)
	reader := bufio.NewReader(os.Stdin)
	session := repl.NewSession(os.Stdout)
	session.In = reader
	prompt := "READY>"
	for {
		fmt.Print(session.Prompt(prompt))
		prompt = ">"
		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println()
				return
			}
			fmt.Printf("err: %v\n", err)
			return
		}
		quit, err := session.ExecuteLine(line)
		if err != nil {
			fmt.Printf("err: %v\n", err)
		}
		if quit {
			return
		}
	}
}
