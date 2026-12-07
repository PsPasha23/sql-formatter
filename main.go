package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sqlfmt:", err)
		os.Exit(1)
	}
	toks, err := Tokenize(string(src))
	if err != nil {
		fmt.Fprintln(os.Stderr, "sqlfmt:", err)
		os.Exit(1)
	}
	if _, err := os.Stdout.WriteString(Format(toks)); err != nil {
		fmt.Fprintln(os.Stderr, "sqlfmt:", err)
		os.Exit(1)
	}
}
