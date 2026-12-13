package main

import (
	"fmt"
	"os"

	"github.com/toms74209200/aoni/internal/cli"
	"github.com/toms74209200/aoni/internal/git"
)

func main() {
	code, err := cli.Run(os.Args[1:], git.Head, git.CommonDir, os.ReadFile, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	}
	os.Exit(code)
}
