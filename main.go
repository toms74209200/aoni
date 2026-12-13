package main

import (
	"fmt"
	"os"

	"github.com/toms74209200/aoni/internal/cli"
	"github.com/toms74209200/aoni/internal/git"
)

func main() {
	if err := cli.Run(os.Args[1:], git.CurrentBranch, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(2)
	}
}
