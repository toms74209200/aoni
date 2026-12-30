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
	"github.com/toms74209200/aoni/internal/ledger"
	"github.com/toms74209200/aoni/internal/settings"
	"github.com/toms74209200/aoni/internal/sharing"
	"github.com/toms74209200/aoni/internal/spool"
	"github.com/toms74209200/aoni/internal/telemetry"
	"github.com/toms74209200/aoni/internal/transcript"
	"github.com/toms74209200/aoni/internal/trunk"
)

func main() {
	commonDir, topLevel := git.Places()
	code, err := cli.Run(os.Args[1:], git.Head, commonDir, git.Creation, topLevel, git.WorkingTree, git.HeadTree, trunk.Approved, trunk.AlreadyMerged, trunk.Merge, settings.ReadProcess, ledger.Open, git.Changed, git.ChangedLines, git.Subjects, git.Written, git.WrittenSince, check.Run, check.RunOnRecords, telemetry.Append, change.RecordingOnce(telemetry.Read, telemetry.Append), telemetry.Read, spool.Open, sharing.Received, sharing.Within, sharing.Remotes, sharing.Send, sharing.Receive, sharing.Clear, sharing.Archive, check.ClearExceptions, check.ReadExceptions, settings.WriteSetting, git.Tree, git.Keep, git.Drop, time.Now, time.Sleep, rand.Float64, os.LookupEnv, git.GitDir, transcript.Read, ledger.OpenOffsets, os.Stdin.Stat, os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
	}
	os.Exit(code)
}
