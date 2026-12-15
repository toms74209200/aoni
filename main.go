package main

import (
	"fmt"
	"os"

	"github.com/toms74209200/aoni/internal/check"
	"github.com/toms74209200/aoni/internal/cli"
	"github.com/toms74209200/aoni/internal/git"
	"github.com/toms74209200/aoni/internal/github"
	"github.com/toms74209200/aoni/internal/ledger"
)

func main() {
	code, err := cli.Run(os.Args[1:], git.Head, git.CommonDir, git.Creation, git.TopLevel, git.WorkingTree, git.HeadTree, git.HeadCommit, git.Push, github.PullRequests, ledger.Open, check.Read, check.ReadRules, git.Changed, check.Run, os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	}
	os.Exit(code)
}
