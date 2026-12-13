package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/toms74209200/aoni/internal/cli"
	"github.com/toms74209200/aoni/internal/git"
)

func main() {
	err := cli.Run(os.Args[1:], git.Head, os.Stdout)
	if err == nil {
		return
	}
	fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	if errors.As(err, new(cli.OffChangeBranchError)) {
		os.Exit(1)
	}
	os.Exit(2)
}
