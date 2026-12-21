package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/check"
	"github.com/toms74209200/aoni/internal/cli"
	"github.com/toms74209200/aoni/internal/git"
	"github.com/toms74209200/aoni/internal/github"
	"github.com/toms74209200/aoni/internal/ledger"
	"github.com/toms74209200/aoni/internal/settings"
	"github.com/toms74209200/aoni/internal/transcript"
	"github.com/toms74209200/aoni/internal/workflow"
)

func main() {
	_, code, err := cli.Run(os.Args[1:], git.Head, git.CommonDir, git.Creation, git.TopLevel, git.WorkingTree, git.HeadTree, git.HeadCommit, git.Push, github.PullRequests, github.Runs, github.Reviews, github.Merge, settings.Read, ledger.Open, check.Read, check.ReadRules, git.Changed, git.ChangedSince, git.ChangedLines, git.Subjects, git.Diff[change.Hash], git.Diff[change.Tree], check.Run, check.RunOnRecords, check.ClearExceptions, check.ReadExceptions, workflow.Read, settings.ReadPolicies, settings.WriteSetting, git.Tree, git.Keep, git.Drop, time.Now, time.Sleep, rand.Float64, os.LookupEnv, git.GitDir, transcript.Read, ledger.OpenOffsets, os.Stdin.Stat, os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	}
	os.Exit(code)
}
