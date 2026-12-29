package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/toms74209200/aoni/internal/check"
	"github.com/toms74209200/aoni/internal/cli"
	"github.com/toms74209200/aoni/internal/git"
	"github.com/toms74209200/aoni/internal/ledger"
	"github.com/toms74209200/aoni/internal/settings"
	"github.com/toms74209200/aoni/internal/telemetry"
	"github.com/toms74209200/aoni/internal/transcript"
	"github.com/toms74209200/aoni/internal/trunk"
)

func main() {
	code, err := cli.Run(os.Args[1:], git.Head, git.CommonDir, git.Creation, git.TopLevel, git.WorkingTree, git.HeadTree, trunk.Approved, trunk.AlreadyMerged, trunk.Merge, settings.Read, ledger.Open, check.Read, check.ReadRules, git.Changed, git.ChangedLines, git.Subjects, git.Written, git.WrittenSince, check.Run, check.RunOnRecords, telemetry.RecordCheckRun, telemetry.RecordState, telemetry.RecordTokens, telemetry.RecordReviewAct, telemetry.RecordThreadEntry, telemetry.RecordWorkflowRuns, telemetry.Read, check.ClearExceptions, check.ReadExceptions, settings.ReadPolicies, settings.WriteSetting, git.Tree, git.Keep, git.Drop, time.Now, time.Sleep, rand.Float64, os.LookupEnv, git.GitDir, transcript.Read, ledger.OpenOffsets, os.Stdin.Stat, os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	}
	os.Exit(code)
}
