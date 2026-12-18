package main

import (
	"fmt"
	"os"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/check"
	"github.com/toms74209200/aoni/internal/cli"
	"github.com/toms74209200/aoni/internal/git"
	"github.com/toms74209200/aoni/internal/github"
	"github.com/toms74209200/aoni/internal/ledger"
	"github.com/toms74209200/aoni/internal/screen"
	"github.com/toms74209200/aoni/internal/settings"
	"github.com/toms74209200/aoni/internal/transcript"
	"github.com/toms74209200/aoni/internal/workflow"
)

func main() {
	code, err := cli.Run(os.Args[1:], git.Head, git.CommonDir, git.Creation, git.TopLevel, git.WorkingTree, git.HeadTree, git.HeadCommit, git.Push, github.PullRequests, github.Runs, github.Merge, settings.Read, ledger.Open, check.Read, check.ReadRules, git.Changed, git.ChangedSince, git.ChangedLines, git.Subjects, git.Diff[change.Hash], git.Diff[change.Tree], check.Run, check.ClearExceptions, check.ReadExceptions, workflow.Read, settings.ReadPolicies, settings.WriteSetting, git.Tree, git.Keep, git.Drop, git.Kept, screen.Start, screen.Comments, screen.Add, screen.Stop, git.LineCounts, time.Now, git.GitDir, transcript.Read, ledger.OpenOffsets, os.Stdin.Stat, os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	}
	os.Exit(code)
}
