//go:build small

package cli

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"iter"
	"maps"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func TestRun(t *testing.T) {
	tests := []struct {
		wantKept        []any
		keepErr         error
		dropping        change.Dropping
		wantDropped     []string
		name            string
		args            []string
		head            func() (change.Branches, error)
		commonDir       func() (string, error)
		creation        func(string) (change.Creation, error)
		read            func(string, string, change.Known) change.LedgerRead
		topLevel        func() (string, error)
		workingTree     func() (string, error)
		headTree        func() (string, error)
		approvedOnTrunk func(string, change.Known, change.Approval) (change.Decision, change.AttemptsRead, error)
		alreadyOnTrunk  func(string, change.Known, change.PR) (change.Decision, error)
		wantMerged      []any
		readPolicies    func(string) change.DirectoryReading
		treeOf          func(change.Hash) (string, error)
		readSettings    func(string) change.SettingsReading
		now             time.Time
		readChecks      func(string) change.DirectoryReading
		runCostCheck    func(string, change.Command, change.Records) (change.Exited, error)
		readRules       func(string) change.DirectoryReading
		changed         func(change.Known, change.Tree) (string, error)
		subjects        string
		subjectsErr     error
		saw             change.Kept
		written         change.Extent
		writtenErr      error
		legacyDone      change.Declaration
		asked           change.Count
		answered        change.Count
		question        change.LedgerRead
		stopped         int
		directed        int
		direction       change.LedgerRead
		rescoped        change.LedgerRead
		stop            change.LedgerRead
		rounds          change.Count
		reviewed        change.Count
		findings        []change.LedgerRead
		resolved        []change.Count
		settled         [][]change.LedgerRead
		disputed        map[change.ReviewIndex]map[change.FindingID]change.LedgerRead
		threads         map[change.ReviewIndex]change.Count
		thread          map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead
		said            map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead
		filed           map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead
		approval        change.LedgerRead
		statistics      change.Count
		statistic       []change.LedgerRead
		spent           [][]byte
		spentErr        error
		numstat         func(change.Known) (string, error)
		stdin           string
		recording       change.Recording
		want            int
		wantStdout      string
		wantErr         error
		wantLedger      map[[3]string]any
		lookupEnv       func(string) (string, bool)
		random          float64
		wantSlept       []time.Duration

		stderr     io.Writer
		wantStderr string
	}{
		{name: "when Run with next on a change branch with no decisions in the ledger then returns 0 with the state Scoping as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 0, wantStdout: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next on a change branch with its decisions in the ledger then returns 0 with the state Editing and the decisions as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(branch string) (change.Creation, error) {
			return map[string]change.Creation{"add/greeting": change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}}[branch], nil
		}, read: func(dir string, branch string, creation change.Known) change.LedgerRead {
			return map[[3]string]change.LedgerRead{{"/repo/.git", "add/greeting", "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}[[3]string{dir, branch, creation.Entry}]
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 0, wantStdout: "{\"state\":\"Editing\",\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with next in Editing with an answered question absent from the ledger then returns 2 with its error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(branch string) (change.Creation, error) {
			return map[string]change.Creation{"add/greeting": change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}}[branch], nil
		}, read: func(dir string, branch string, creation change.Known) change.LedgerRead {
			return map[[3]string]change.LedgerRead{{"/repo/.git", "add/greeting", "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}}[[3]string{dir, branch, creation.Entry}]
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, question: change.Absent{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 2, wantErr: errors.New("the ledger is broken: it holds no question 0")},
		{name: "when Run with next on a change branch whose ledger holds the decisions of an earlier branch of its name then returns 0 with the state Scoping as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700086400 +0000} branch: Created from HEAD"}, nil
		}, read: func(dir string, branch string, creation change.Known) change.LedgerRead {
			return map[[3]string]change.LedgerRead{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, {"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700086400 +0000} branch: Created from HEAD"}: change.Absent{}}[[3]string{dir, branch, creation.Entry}]
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 0, wantStdout: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next on a change branch whose reflog cannot be read then returns 2 with git's error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return nil, errors.New("exit status 128")
		}, want: 2, wantErr: errors.New("cannot read the creation of the branch from its reflog: exit status 128")},
		{name: "when Run with next on a change branch whose reflog does not hold its creation then returns 1 reading no ledger", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Lost{}, nil
		}, want: 1, wantErr: errors.New("the reflog of the branch \"add-greeting\" does not hold its creation, so this change cannot be told from an earlier branch of its name: the reflog is disabled (core.logAllRefUpdates) or has expired")},
		{name: "when Run with agree on a change branch whose reflog does not hold its creation then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Lost{}, nil
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the reflog of the branch \"add/greeting\" does not hold its creation, so this change cannot be told from an earlier branch of its name: the reflog is disabled (core.logAllRefUpdates) or has expired")},
		{name: "when Run with next on a change branch whose creation has no outcome then returns 2 reading no ledger", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return nil, nil
		}, want: 2, wantErr: errors.New("the creation of the branch \"add-greeting\" was not read: <nil>")},
		{name: "when Run with next on a change branch whose ledger cannot be read then returns 2 with the read error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Unreadable{Err: &fs.PathError{Op: "open", Path: "decisions.json", Err: fs.ErrPermission}}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 2, wantErr: errors.New("cannot read the ledger: open decisions.json: permission denied")},
		{name: "when Run with agree on a change branch whose ledger cannot be read then returns 2 with the read error", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Unreadable{Err: &fs.PathError{Op: "open", Path: "decisions.json", Err: fs.ErrPermission}}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 2, wantErr: errors.New("cannot read the ledger: open decisions.json: permission denied")},
		{name: "when Run with next on a change branch whose git directory cannot be found then returns 2 with git's error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "", errors.New("exit status 128")
		}, want: 2, wantErr: errors.New("cannot find the git directory: exit status 128")},
		{name: "when Run with agree on a change branch in Scoping with the decisions then returns 0 recording them for the branch", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, recording: change.Recorded{}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add/greeting", "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}: change.Decisions{Scope: "s", DoneWhen: []change.Word{"d"}, Approach: "a", CommitPlan: []change.Word{"c"}, Why: change.Reasoned("y"), WhyNot: change.Reasoned("n"), Skip: change.Unskipped{}}}},
		{name: "when Run with agree on a change branch in Scoping with invalid decisions then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, stdin: `{"scope": "s"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 1, wantErr: errors.New("the decisions lack \"approach\"")},
		{name: "when Run with agree on a change branch in Scoping with the decisions but no why_not then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 1, wantErr: errors.New("the decisions lack \"why_not\"")},
		{name: "when Run with agree on a change branch in Editing then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 1, wantErr: errors.New("the scope of this change is already agreed; aoni agree leaves Scoping only")},
		{name: "when Run with agree on a change branch whose ledger cannot be written then returns 2 with the write error", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, recording: change.RecordFailed{Err: fs.ErrPermission}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 2, wantErr: errors.New("cannot record the decisions: permission denied")},
		{name: "when Run with agree on a change branch whose decisions another agree recorded first then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, recording: change.Preempted{}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 1, wantErr: errors.New("another aoni agree recorded the scope of this change first; its decisions stay in the ledger")},
		{name: "when Run with agree on a change branch whose recording has no outcome then returns 2 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, recording: nil, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 2, wantErr: errors.New("the decisions were not recorded: <nil>")},
		{name: "when Run with next on a change branch with a question open then returns 0 with the state Asking as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 0, wantStdout: "{\"state\":\"Asking\"}\n"},
		{name: "when Run with next on a change branch whose questions cannot be counted then returns 2 with the count error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Uncountable{Err: fs.ErrPermission}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 2, wantErr: errors.New("cannot count the questions in the ledger: permission denied")},
		{name: "when Run with agree on a change branch in Asking from Scoping then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("a question asked in Scoping is open; aoni agree waits for aoni answer")},
		{name: "when Run with ask on a change branch in Scoping with a question then returns 0 recording it as the first question", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.NextQuestion(0), change.Question{Decision: "d", Alternatives: "a", Tradeoffs: "t"}}}},
		{name: "when Run with ask on a change branch in Editing with two questions answered then returns 0 recording the third question", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 2}, answered: change.Counted{Entries: 2}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.NextQuestion(2), change.Question{Decision: "d", Alternatives: "a", Tradeoffs: "t"}}}},
		{name: "when Run with ask on a change branch in Asking then returns 1 naming the state the open question was asked in", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("a question asked in Editing is already open; aoni ask waits for aoni answer")},
		{name: "when Run with ask on a change branch in Scoping with an invalid question then returns 1 recording nothing", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"decision": "d"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the question lacks \"alternatives\"")},
		{name: "when Run with ask on a change branch whose question another ask recorded first then returns 1", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni ask recorded a question for this change first; its question stays open")},
		{name: "when Run with ask on a change branch whose ledger cannot be written then returns 2 with the write error", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, recording: change.RecordFailed{Err: fs.ErrPermission}, want: 2, wantErr: errors.New("cannot record the question: permission denied")},
		{name: "when Run with ask on a change branch whose recording has no outcome then returns 2", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, recording: nil, want: 2, wantErr: errors.New("the question was not recorded: <nil>")},
		{name: "when Run with answer on a change branch in Asking from Scoping then returns 0 recording the answer to the first question", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"answer": "go with d"}`, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.OpenQuestion(0), change.Answer{Answer: "go with d"}}}},
		{name: "when Run with answer on a change branch in Asking from Editing with one question answered then returns 0 recording the answer to the second question", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 2}, answered: change.Counted{Entries: 1}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"answer": "go with d"}`, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.OpenQuestion(1), change.Answer{Answer: "go with d"}}}},
		{name: "when Run with answer on a change branch in Scoping then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"answer": "go with d"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("no question is open; aoni answer leaves Asking, Stuck and HumanReview only")},
		{name: "when Run with answer on a change branch in Editing then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"answer": "go with d"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("no question is open; aoni answer leaves Asking, Stuck and HumanReview only")},
		{name: "when Run with answer on a change branch in Asking with an invalid answer then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the answer lacks \"answer\"")},
		{name: "when Run with answer on a change branch whose answer another answer recorded first then returns 1", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"answer": "go with d"}`, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni answer recorded its answer first; that answer stays in the ledger")},
		{name: "when Run with answer on a change branch whose ledger cannot be written then returns 2 with the write error", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"answer": "go with d"}`, recording: change.RecordFailed{Err: fs.ErrPermission}, want: 2, wantErr: errors.New("cannot record the answer: permission denied")},
		{name: "when Run with answer on a change branch whose recording has no outcome then returns 2", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"answer": "go with d"}`, recording: nil, want: 2, wantErr: errors.New("the answer was not recorded: <nil>")},
		{name: "when Run with next on a change branch whose work is declared done then returns 0 telling it to review the change as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "functions", Reading: change.FileContent("review = true\ntext = 't'")}}
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.review.requirements]\nmodel = \"m\"")
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "c3d4a0b6d0c5f4b1e2a3d4c5b6a7f8e9d0c1b2a3", nil
		}, legacyDone: change.Declared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: ``, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"AgentReview\",\"action\":\"review\",\"findings\":[],\"branch\":\"add-greeting\",\"policies\":[\"functions\"],\"severities\":[{\"severity\":\"must\",\"fields\":[\"policy\",\"at\",\"evidence\",\"fix\"]},{\"severity\":\"task\",\"fields\":[\"title\",\"cases\"]},{\"severity\":\"imo\",\"fields\":[\"alternative\",\"tradeoff\"]},{\"severity\":\"nit\",\"fields\":[\"fix\"]}],\"requirements\":{\"model\":\"m\"},\"change\":{\"from\":\"4b825dc642cb6eb9a060e54bf8d69288fbee4904\",\"to\":\"c3d4a0b6d0c5f4b1e2a3d4c5b6a7f8e9d0c1b2a3\"},\"prompt\":\"Review the change on branch add-greeting against the policies functions.\\n\\nBefore you look at the change, run `aoni policies`, which prints the policies of .shampoo/policies/, and read each of these in full.\\n\\nThe change to review is `git diff 4b825dc642cb6eb9a060e54bf8d69288fbee4904 c3d4a0b6d0c5f4b1e2a3d4c5b6a7f8e9d0c1b2a3`.\\n\\nGive each finding one of these severities, with exactly its fields:\\n- must (policy, at, evidence, fix): the change breaks a policy. `at` lists where in the change: lines of a file, {\\\"file\\\": \\\"\\u003cpath\\u003e\\\", \\\"line\\\": \\u003cn\\u003e} (with \\\"side\\\": \\\"old\\\" for a removed line), or commits, {\\\"commit\\\": \\\"\\u003csha\\u003e\\\"} (with \\\"body-line\\\": \\u003cn\\u003e for a line of its body). What lies outside the change is not a must finding, unless the change causes it: then `caused_by` lists the locations in the change that cause it, like those of `at`\\n- task (title, cases): a case outside what makes the task done\\n- imo (alternative, tradeoff): another design\\n- nit (fix): wording or layout\\n\\nRecord all the findings at once yourself, `{\\\"findings\\\": []}` when nothing is found: `echo '{\\\"findings\\\": [{\\\"severity\\\": \\\"...\\\", ...}]}' | aoni review`. When it rejects them, fix what it names and record them again. Do not hand the findings to the agent that launched you.\\n\"}\n", wantErr: nil},
		{name: "when Run with next on a change branch whose work is declared done with a policy that is not TOML then returns 2 with the parse error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "functions", Reading: change.FileContent("review = ")}}
		}, legacyDone: change.Declared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: ``, recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New(`.shampoo/policies/functions.toml is not TOML in the shape of a policy, with its text and its example strings and its review a boolean: toml: line 1 (last key "review"): unexpected EOF; expected value`)},
		{name: "when Run with next on a change branch whose review found findings to settle then returns 0 with the state AgentReview listing them with their ids and resolutions as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, stdin: ``, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"AgentReview\",\"findings\":[{\"alternative\":\"a\",\"id\":1,\"resolution\":\"accepted\",\"severity\":\"imo\",\"tradeoff\":\"t\"},{\"fix\":\"f\",\"id\":2,\"severity\":\"nit\"}]}\n", wantErr: nil},
		{name: "when Run with agree on a change branch in AgentReview then returns 1 naming the state recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Declared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, recording: change.Recorded{}, want: 1, wantStdout: "", wantErr: errors.New("the work of this change is declared done and it is in AgentReview; aoni agree leaves Scoping only")},
		{name: "when Run with ask on a change branch in AgentReview then returns 1 naming the state recording nothing", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Declared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, recording: change.Recorded{}, want: 1, wantStdout: "", wantErr: errors.New("the work of this change is declared done and it is in AgentReview; aoni ask leaves Scoping and Editing only")},
		{name: "when Run with answer on a change branch in AgentReview then returns 1 naming the state recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Declared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"answer": "a"}`, recording: change.Recorded{}, want: 1, wantStdout: "", wantErr: errors.New("the work of this change is declared done and it is in AgentReview; no question is open; aoni answer leaves Asking, Stuck and HumanReview only")},
		{name: "when Run with guard task on a change branch in Editing then returns 0 recording the work done for the branch", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: map[[3]string]any{{"/repo/.git", "add/greeting", "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}: change.Round(0)}},
		{name: "when Run with guard task on a change branch in Editing with a question answered then returns 0 recording the work done for the branch", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: map[[3]string]any{{"/repo/.git", "add/greeting", "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}: change.Round(0)}},
		{name: "when Run with guard task on a change branch in Scoping then returns 1 recording nothing", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the scope of this change is not agreed; aoni guard task leaves Editing only"), wantLedger: nil},
		{name: "when Run with guard edit on a change branch in Scoping then returns 0 running nothing", args: []string{"guard", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: nil},
		{name: "when Run with guard task on a change branch in Asking from Editing then returns 1 naming the state the open question was asked in", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("a question asked in Editing is open; aoni guard task waits for aoni answer"), wantLedger: nil},
		{name: "when Run with guard task on a change branch in AgentReview then returns 1 recording nothing", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Declared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the work of this change is already declared done and it is in AgentReview; aoni guard task leaves Editing only"), wantLedger: nil},
		{name: "when Run with guard task on a change branch whose work another guard task declared done first then returns 1", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni guard task declared the work of this change done first; it is in AgentReview"), wantLedger: nil},
		{name: "when Run with guard task on a change branch whose ledger cannot be written then returns 2 with the write error", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.RecordFailed{Err: errors.New("no space left on device")}, want: 2, wantErr: errors.New("cannot record the work done: no space left on device"), wantLedger: nil},
		{name: "when Run with guard task on a change branch whose recording has no outcome then returns 2", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add/greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add/greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: nil, want: 2, wantErr: errors.New("the work done was not recorded: <nil>"), wantLedger: nil},
		{name: "when Run with guard without task then returns 2 with the usage", args: []string{"guard"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")},
		{name: "when Run with guard followed by another argument then returns 2 with the usage", args: []string{"guard", "pr"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")},
		{name: "when Run with guard task followed by more arguments then returns 2 with the usage", args: []string{"guard", "task", "now"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")},
		{name: "when Run with policies then returns 0 with every policy and asking a human as text", args: []string{"policies"}, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(root string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "layout", Reading: change.FileContent("text = 'The policy layout.'")}, {Name: "functions", Reading: change.FileContent("review = true\ntext = 'The policy functions.'\nexample = 'fmt.Println(greeting)'")}}
		}, want: 0, wantStdout: "# Policies of this project (.shampoo/policies/)\n\n## layout\n\nThe policy layout.\n\n## functions\n\nThe policy functions.\n\nfmt.Println(greeting)\n\n# Asking a human (aoni)\n\nWhen the policies and the agreed scope of the change do not settle a decision,\nor a policy tells you to ask, do not decide it: ask a human with aoni ask,\ngiving the question as JSON on stdin:\n\n    echo '{\"decision\": \"...\", \"alternatives\": \"...\", \"tradeoffs\": \"...\"}' | aoni ask\n\n- decision: what is to be decided\n- alternatives: how else it could be built\n- tradeoffs: what each costs, such as ease of use\n\nThe change then waits in Asking, and the work stops until the answer comes.\n"},
		{name: "when Run with policies --json then returns 0 with the policies as the SessionStart context in JSON", args: []string{"policies", "--json"}, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(root string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "layout", Reading: change.FileContent("text = 'The policy layout.'")}}
		}, want: 0, wantStdout: "{\"hookSpecificOutput\":{\"hookEventName\":\"SessionStart\",\"additionalContext\":\"# Policies of this project (.shampoo/policies/)\\n\\n## layout\\n\\nThe policy layout.\\n\\n# Asking a human (aoni)\\n\\nWhen the policies and the agreed scope of the change do not settle a decision,\\nor a policy tells you to ask, do not decide it: ask a human with aoni ask,\\ngiving the question as JSON on stdin:\\n\\n    echo '{\\\"decision\\\": \\\"...\\\", \\\"alternatives\\\": \\\"...\\\", \\\"tradeoffs\\\": \\\"...\\\"}' | aoni ask\\n\\n- decision: what is to be decided\\n- alternatives: how else it could be built\\n- tradeoffs: what each costs, such as ease of use\\n\\nThe change then waits in Asking, and the work stops until the answer comes.\\n\"},\"additional_context\":\"# Policies of this project (.shampoo/policies/)\\n\\n## layout\\n\\nThe policy layout.\\n\\n# Asking a human (aoni)\\n\\nWhen the policies and the agreed scope of the change do not settle a decision,\\nor a policy tells you to ask, do not decide it: ask a human with aoni ask,\\ngiving the question as JSON on stdin:\\n\\n    echo '{\\\"decision\\\": \\\"...\\\", \\\"alternatives\\\": \\\"...\\\", \\\"tradeoffs\\\": \\\"...\\\"}' | aoni ask\\n\\n- decision: what is to be decided\\n- alternatives: how else it could be built\\n- tradeoffs: what each costs, such as ease of use\\n\\nThe change then waits in Asking, and the work stops until the answer comes.\\n\"}\n"},
		{name: "when Run with policies and no policies then returns 0 with asking a human alone", args: []string{"policies"}, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(root string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, want: 0, wantStdout: "# Asking a human (aoni)\n\nWhen the policies and the agreed scope of the change do not settle a decision,\nor a policy tells you to ask, do not decide it: ask a human with aoni ask,\ngiving the question as JSON on stdin:\n\n    echo '{\"decision\": \"...\", \"alternatives\": \"...\", \"tradeoffs\": \"...\"}' | aoni ask\n\n- decision: what is to be decided\n- alternatives: how else it could be built\n- tradeoffs: what each costs, such as ease of use\n\nThe change then waits in Asking, and the work stops until the answer comes.\n"},
		{name: "when Run with policies --json and a malformed policy then returns 2 naming its file with nothing on stdout", args: []string{"policies", "--json"}, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(root string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "layout", Reading: change.FileContent("text = 'The policy layout.'")}, {Name: "tests", Reading: change.FileContent("text = ''")}}
		}, want: 2, wantErr: errors.New(".shampoo/policies/tests.toml has no text: a policy needs a text that is not empty")},
		{name: "when Run with policies and unreadable policies then returns 2 with the error", args: []string{"policies"}, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(root string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "tests", Reading: change.FileUnread{Err: errors.New("denied")}}}
		}, want: 2, wantErr: errors.New("cannot read the policies: denied")},
		{name: "when Run with policies and a policies directory that cannot be listed then returns 2 with the error", args: []string{"policies"}, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(root string) change.DirectoryReading {
			return change.DirectoryUnlisted{Err: errors.New("not a directory")}
		}, want: 2, wantErr: errors.New("cannot read the policies: not a directory")},
		{name: "when Run with policies outside a repository then returns 2 with the error", args: []string{"policies"}, topLevel: func() (string, error) { return "", errors.New("not a git repository") }, want: 2, wantErr: errors.New("cannot read the policies: cannot find the root of the repository: not a git repository")},
		{name: "when Run with policies and an unknown flag then returns 2 with the usage", args: []string{"policies", "--text"}, want: 2, wantErr: errors.New("usage: aoni policies [--json]: flag provided but not defined: -text")},
		{name: "when Run with policies followed by an argument then returns 2 with the usage", args: []string{"policies", "--json", "all"}, want: 2, wantErr: errors.New("usage: aoni policies [--json]: aoni policies takes no argument \"all\"")},
		{name: "when Run with task alone then returns 2 with the usage", args: []string{"task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")},
		{name: "when Run with guard task on the default branch then returns 1 naming the default branch", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 1, wantErr: errors.New("the default branch \"trunk\" holds no change; switch to the branch of a change")},
		{name: "when Run with guard task on a detached HEAD then returns 1 naming the detached HEAD", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{}, nil
		}, want: 1, wantErr: errors.New("a detached HEAD holds no change; switch to the branch of a change")},
		{name: "when Run with guard edit on the default branch then returns 0 running nothing", args: []string{"guard", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 0, wantErr: nil},
		{name: "when Run with guard edit on a detached HEAD then returns 0 running nothing", args: []string{"guard", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{}, nil
		}, want: 0, wantErr: nil},
		{name: "when Run with agree on the default branch then returns 1 naming the default branch", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, want: 1, wantErr: errors.New("the default branch \"trunk\" holds no change; switch to the branch of a change")},
		{name: "when Run with next on the default branch then returns 1 naming the default branch", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 1, wantErr: errors.New("the default branch \"trunk\" holds no change; switch to the branch of a change")},
		{name: "when Run with next on a detached HEAD then returns 1 naming the detached HEAD", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, want: 1, wantErr: errors.New("a detached HEAD holds no change; switch to the branch of a change")},
		{name: "when Run with next outside a repository then returns 2 with git's error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{}, errors.New("exit status 128")
		}, want: 2, wantErr: errors.New("cannot read HEAD from git: exit status 128")},
		{name: "when Run with next on a change branch whose review found no findings then returns 0 with the state HumanReview and the action human-review as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []change.Count{change.Counted{}}, stdin: ``, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"HumanReview\",\"action\":\"human-review\",\"threads\":[],\"tasks\":[],\"change\":{\"from\":\"4b825dc642cb6eb9a060e54bf8d69288fbee4904\",\"to\":\"0000000000000000000000000000000000000002\"},\"findings\":[],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]},\"prompt\":\"Guide the human through the change, `git diff 4b825dc642cb6eb9a060e54bf8d69288fbee4904 0000000000000000000000000000000000000002`, given as the \\\"change\\\" beside this prompt. Read the \\\"decisions\\\" beside it, whose \\\"why\\\" and \\\"why_not\\\" say why the change is made so and not otherwise, and the \\\"findings\\\" of the agent review, each with how it was settled.\\n\\nGive the human an overview of the change: what changed, why, and the order to read it in.\\nDraw the structure or the flow the change touches.\\nPoint to where the change departs from the decisions and where it carries risk.\\nShow the change in a form the human can comment on.\\n\\nBring what the human says into the threads with `aoni answer`: a comment on lines of the change opens a thread, and an answer in a thread goes on in it. Reply in every thread whose last entry is the human's with `aoni review --reply \\u003cthread\\u003e`.\\n\"}\n", wantErr: nil, wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview with a guide in the settings then returns 0 with the prompt carrying it", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.human-review]\nguide = \"Open the change in difit\"\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []change.Count{change.Counted{}}, stdin: ``, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"HumanReview\",\"action\":\"human-review\",\"threads\":[],\"tasks\":[],\"change\":{\"from\":\"4b825dc642cb6eb9a060e54bf8d69288fbee4904\",\"to\":\"0000000000000000000000000000000000000002\"},\"findings\":[],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]},\"prompt\":\"Guide the human through the change, `git diff 4b825dc642cb6eb9a060e54bf8d69288fbee4904 0000000000000000000000000000000000000002`, given as the \\\"change\\\" beside this prompt. Read the \\\"decisions\\\" beside it, whose \\\"why\\\" and \\\"why_not\\\" say why the change is made so and not otherwise, and the \\\"findings\\\" of the agent review, each with how it was settled.\\n\\nOpen the change in difit\\n\\nBring what the human says into the threads with `aoni answer`: a comment on lines of the change opens a thread, and an answer in a thread goes on in it. Reply in every thread whose last entry is the human's with `aoni review --reply \\u003cthread\\u003e`.\\n\"}\n", wantErr: nil, wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview with a guide that is not a string then returns 2 with the error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.human-review.guide = 1\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []change.Count{change.Counted{}}, stdin: ``, recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New("[state-machine.human-review] guide of .shampoo/settings.toml is not a string"), wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview with views that are no tables then returns 2 with the error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.human-review.views = 1\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []change.Count{change.Counted{}}, stdin: ``, recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New(".shampoo/settings.toml is not TOML in the shape of the settings, with [[state-machine.human-review.views]] an array of tables: toml: line 1 (last key \"state-machine.human-review.views\"): incompatible types: TOML value has type int64; destination has type slice"), wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview with a view by the lines changed that git cannot count then returns 2 with the error of git", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[[state-machine.human-review.views]]\nshow = \"overview\"\nchanged-lines = 1\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []change.Count{change.Counted{}}, numstat: func(change.Known) (string, error) { return "", errors.New("exit status 128") }, stdin: ``, recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New("cannot read the lines changed since the branch was created: exit status 128"), wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview with a view by the files changed that git cannot list then returns 2 with the error of git", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[[state-machine.human-review.views]]\nshow = \"overview\"\npaths = [\"web/**\"]\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []change.Count{change.Counted{}}, changed: func(change.Known, change.Tree) (string, error) { return "", errors.New("exit status 128") }, stdin: ``, recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New("cannot read what changed since the branch was created: exit status 128"), wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview whose settings cannot be read then returns 2 with the error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileUnread{Err: errors.New("denied")}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []change.Count{change.Counted{}}, stdin: ``, recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New("cannot read .shampoo/settings.toml: denied"), wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview whose latest review found settled findings then returns 0 listing each with its resolution", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []change.Count{change.Counted{Entries: 2}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"declined"}`)}, change.Present{Content: []byte(`{"id":2,"resolution":"accepted"}`)}}}, stdin: ``, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"HumanReview\",\"action\":\"human-review\",\"threads\":[],\"tasks\":[],\"change\":{\"from\":\"4b825dc642cb6eb9a060e54bf8d69288fbee4904\",\"to\":\"0000000000000000000000000000000000000002\"},\"findings\":[{\"alternative\":\"a\",\"id\":1,\"resolution\":\"declined\",\"severity\":\"imo\",\"tradeoff\":\"t\"},{\"fix\":\"f\",\"id\":2,\"resolution\":\"accepted\",\"severity\":\"nit\"}],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]},\"prompt\":\"Guide the human through the change, `git diff 4b825dc642cb6eb9a060e54bf8d69288fbee4904 0000000000000000000000000000000000000002`, given as the \\\"change\\\" beside this prompt. Read the \\\"decisions\\\" beside it, whose \\\"why\\\" and \\\"why_not\\\" say why the change is made so and not otherwise, and the \\\"findings\\\" of the agent review, each with how it was settled.\\n\\nGive the human an overview of the change: what changed, why, and the order to read it in.\\nDraw the structure or the flow the change touches.\\nPoint to where the change departs from the decisions and where it carries risk.\\nShow the change in a form the human can comment on.\\n\\nBring what the human says into the threads with `aoni answer`: a comment on lines of the change opens a thread, and an answer in a thread goes on in it. Reply in every thread whose last entry is the human's with `aoni review --reply \\u003cthread\\u003e`.\\n\"}\n", wantErr: nil, wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview whose ledger holds no question asked then returns 2 with the error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, question: change.Absent{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []change.Count{change.Counted{}}, stdin: ``, recording: change.Recorded{}, want: 2, wantErr: errors.New("the ledger is broken: it holds no question 0"), wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview and no tree of the creation then returns 2 with the error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, treeOf: func(change.Hash) (string, error) {
			return "", errors.New("bad object")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, want: 2, wantErr: errors.New("cannot read the tree of the commit the branch was created from: bad object")},
		{name: "when Run with next on a change branch in HumanReview with a thread open then returns 0 listing the thread with its entries", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"old","start":2,"end":3}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"ask","grounds":"g"}`)}}}}, stdin: ``, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"HumanReview\",\"threads\":[{\"id\":1,\"at\":{\"file\":\"f\",\"side\":\"old\",\"start\":2,\"end\":3},\"entries\":[{\"answer\":\"a\"},{\"stance\":\"ask\",\"grounds\":\"g\"}]}],\"tasks\":[],\"change\":{\"from\":\"4b825dc642cb6eb9a060e54bf8d69288fbee4904\",\"to\":\"0000000000000000000000000000000000000001\"},\"findings\":[],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n", wantErr: nil, wantLedger: nil},
		{name: "when Run with next on a change branch in HumanReview with a task to file then returns 0 listing it under tasks with its resolution", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, treeOf: func(change.Hash) (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"old","start":2,"end":3}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"ask","grounds":"g","severity":"task"}`)}, change.Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, stdin: ``, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"HumanReview\",\"threads\":[],\"tasks\":[{\"id\":1,\"at\":{\"file\":\"f\",\"side\":\"old\",\"start\":2,\"end\":3},\"entries\":[{\"answer\":\"a\"},{\"stance\":\"ask\",\"grounds\":\"g\",\"severity\":\"task\"},{\"answer\":\"r\",\"choice\":\"resolve\"}],\"severity\":\"task\"}],\"change\":{\"from\":\"4b825dc642cb6eb9a060e54bf8d69288fbee4904\",\"to\":\"0000000000000000000000000000000000000001\"},\"findings\":[],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n", wantErr: nil, wantLedger: nil},
		{name: "when Run with agree on a change branch in HumanReview then returns 1 naming the state recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, recording: change.Recorded{}, want: 1, wantStdout: "", wantErr: errors.New("the review of this change found no findings and it is in HumanReview; aoni agree leaves Scoping only"), wantLedger: nil},
		{name: "when Run with ask on a change branch in HumanReview then returns 1 naming the state recording nothing", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, recording: change.Recorded{}, want: 1, wantStdout: "", wantErr: errors.New("the review of this change found no findings and it is in HumanReview; aoni ask leaves Scoping and Editing only"), wantLedger: nil},
		{name: "when Run with answer on a change branch in HumanReview then returns 1 naming the state recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, stdin: `{"answer": "a"}`, recording: change.Recorded{}, want: 1, wantStdout: "", wantErr: errors.New(`the answer holds the keys ["answer"], but in HumanReview aoni answer takes an "answer" with an "at" to open a thread, with a "thread" to answer in it, with a "thread" and the "choice" "resolve" to resolve it, or with the "choice" "abandon"`), wantLedger: nil},
		{name: "when Run with guard task on a change branch in HumanReview then returns 1 recording nothing", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, stdin: ``, recording: change.Recorded{}, want: 1, wantStdout: "", wantErr: errors.New("the review of this change found no findings and it is in HumanReview; aoni guard task leaves Editing only"), wantLedger: nil},
		{name: "when Run with guard task on a change branch sent back by a must finding then returns 0 recording the work done in the second round", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, stdin: ``, recording: change.Recorded{}, want: 0, wantStdout: "", wantErr: nil, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: change.Round(1)}},
		{name: "when Run with review in AgentReview with no findings then returns 0 recording the review after the last", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(1), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: change.Converging{}}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 1}}},
		{name: "when Run with review in AgentReview with a must finding then returns 0 recording it", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "p", Reading: change.FileContent("review = true\ntext = 'The policy p.'")}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(0), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{change.Must{Policy: "p", At: []change.Place{change.FileLine{File: "a.go", Line: 1, Side: change.NewSide{}}}, Evidence: "e", Fix: "f", Repeats: change.RepeatsNothing{}}}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: change.Converging{}}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 0}}},
		{name: "when Run with review in AgentReview and a ref that git cannot write then returns 2 with the error, keeping the review recorded", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "p", Reading: change.FileContent("review = true\ntext = 'The policy p.'")}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, keepErr: errors.New("cannot lock ref"), want: 2, wantErr: errors.New("the review is recorded in the ledger, but git cannot point a ref of aoni's own at its tree, so git gc may drop that tree: cannot lock ref"), wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(0), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{change.Must{Policy: "p", At: []change.Place{change.FileLine{File: "a.go", Line: 1, Side: change.NewSide{}}}, Evidence: "e", Fix: "f", Repeats: change.RepeatsNothing{}}}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: change.Converging{}}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 0}}},
		{name: "when Run with review in AgentReview with a must finding outside the change then returns 1 recording nothing", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "p", Reading: change.FileContent("review = true\ntext = 'The policy p.'")}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "b.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("findings[0].at[0] {\"file\":\"b.go\",\"line\":1} is outside the change, which is the lines the diff from the commit the branch was created from to its head adds or removes, and the commits the branch stacked since; a must finding is placed in the change, or names in caused_by the places of the change that cause it"), wantLedger: nil},
		{name: "when Run with review in AgentReview with a must finding whose repository root cannot be found then returns 2 recording nothing", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "p", Reading: change.FileContent("review = true\ntext = 'The policy p.'")}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "", errors.New("exit status 128")
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "b.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot find the root of the repository: exit status 128"), wantLedger: nil, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: cannot find the root of the repository: exit status 128\n"},
		{name: "when Run with review in AgentReview with a must finding on a policy not marked for review then returns 1 naming the marked policies recording nothing", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "f", Reading: change.FileContent("review = true\ntext = 'The policy f.'")}, {Name: "p", Reading: change.FileContent("text = 'The policy p.'")}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 1, wantErr: errors.New(`findings[0].policy "p" is not marked for review in .shampoo/policies/p.toml; name one of the policies marked for review ["f"]`), wantLedger: nil},
		{name: "when Run with review in AgentReview with a must finding on a policy with no file then returns 1 naming the marked policies recording nothing", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "f", Reading: change.FileContent("review = true\ntext = 'The policy f.'")}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 1, wantErr: errors.New(`findings[0].policy "p" does not exist as .shampoo/policies/p.toml; name one of the policies marked for review ["f"]`), wantLedger: nil},
		{name: "when Run with review in AgentReview with a must finding and policies that cannot be read then returns 2 recording nothing", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "tests", Reading: change.FileUnread{Err: errors.New("permission denied")}}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the policies: permission denied"), wantLedger: nil},
		{name: "when Run with review in AgentReview with a must finding and a policy that is not TOML then returns 2 naming its file recording nothing", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "p", Reading: change.FileContent("review = 'yes'\ntext = 'The policy p.'")}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 2, wantErr: errors.New(".shampoo/policies/p.toml is not TOML in the shape of a policy, with its text and its example strings and its review a boolean: toml: line 1 (last key \"review\"): incompatible types: TOML value has type string; destination has type boolean"), wantLedger: nil},
		{name: "when Run with review in AgentReview with a must finding outside the change and a budget of reviews under one then returns 2 with the budget alone recording nothing", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "p", Reading: change.FileContent("review = true\ntext = 'The policy p.'")}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.max-reviews = 0\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "b.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("[state-machine.review] max-reviews 0 of .shampoo/settings.toml is less than one"), wantLedger: nil},
		{name: "when Run with review in AgentReview with the second finding's text over the limit then returns 1 naming it recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.findings.max-comment-length = 2\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "nit", "fix": "ab"}, {"severity": "task", "title": "t", "cases": ["あいう"]}]}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("findings[1].cases[0] has 3 characters, more than max-comment-length 2 of [state-machine.review.findings] of .shampoo/settings.toml; shorten it and record it again"), wantLedger: nil},
		{name: "when Run with review in AgentReview with a finding and a limit of texts under one then returns 2 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.findings.max-comment-length = 0\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("[state-machine.review.findings] max-comment-length 0 of .shampoo/settings.toml is less than one"), wantLedger: nil},
		{name: "when Run with review in AgentReview with a review that is no JSON object then returns 1 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, stdin: `null`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the review is not one JSON object: null"), wantLedger: nil},
		{name: "when Run with review in AgentReview with a finding of no text and settings that cannot be read then returns 2 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileUnread{Err: fs.ErrPermission}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"findings": [{"severity": "nit"}]}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read .shampoo/settings.toml: permission denied"), wantLedger: nil},
		{name: "when Run with review in AgentReview with a finding and severities in use that are no array then returns 2 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.severities = 1\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("[state-machine.review] severities of .shampoo/settings.toml is not an array"), wantLedger: nil},
		{name: "when Run with review in AgentReview with a must finding and a writing of the change that cannot be read then returns 2 recording nothing", args: []string{"review"}, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "p", Reading: change.FileContent("review = true\ntext = 'The policy p.'")}}
		}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, writtenErr: errors.New("cannot diff the change: bad object"), stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot diff the change: bad object"), wantLedger: nil},
		{name: "when Run with review in AgentReview with an invalid review then returns 1 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "1111111111111111111111111111111111111111"}, stdin: `{"findings": [{"severity": "should"}]}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("findings[0].severity \"should\" is none of must, task, imo and nit"), wantLedger: nil},
		{name: "when Run with review in AgentReview whose review another review recorded first then returns 1", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni review recorded a review of this change first; its findings stay in the ledger"), wantLedger: nil},
		{name: "when Run with review in AgentReview whose ledger cannot be written then returns 2 with the write error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, recording: change.RecordFailed{Err: fs.ErrPermission}, want: 2, wantErr: errors.New("cannot record the review: permission denied"), wantLedger: nil},
		{name: "when Run with review in AgentReview whose recording has no outcome then returns 2", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, recording: nil, want: 2, wantErr: errors.New("the review was not recorded: <nil>"), wantLedger: nil},
		{name: "when Run with review in Scoping then returns 1 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 0}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"findings": []}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the scope of this change is not agreed; aoni review leaves AgentReview only"), wantLedger: nil},
		{name: "when Run with review in Editing then returns 1 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 0}, answered: change.Counted{}, rounds: change.Counted{Entries: 0}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"findings": []}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the work of this change is not declared done; aoni review leaves AgentReview only"), wantLedger: nil},
		{name: "when Run with review in Asking then returns 1 naming the state the question was asked in", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{Entries: 0}, reviewed: change.Counted{Entries: 0}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"findings": []}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("a question asked in Editing is open; aoni review waits for aoni answer"), wantLedger: nil},
		{name: "when Run with review in HumanReview then returns 1 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, stdin: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f"}]}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the review of this change found no findings and it is in HumanReview; aoni review leaves AgentReview only"), wantLedger: nil},
		{name: "when Run with review --resolve in AgentReview with an id among the findings then returns 0 recording the resolution after the last", args: []string{"review", "--resolve", "2", "declined"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(0), change.ResolutionIndex(1), change.Resolution{ID: 2, Settlement: change.Declined{}}}}},
		{name: "when Run with review --resolve settling a review that recorded no tree and a branch head whose tree git cannot tell then returns 2 recording nothing", args: []string{"review", "--resolve", "2", "declined"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "", errors.New("exit status 128")
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the tree of the branch head: exit status 128"), wantLedger: nil},
		{name: "when Run with review --resolve settling a review that recorded no tree and a tree of the branch head that is no object id then returns 2 recording nothing", args: []string{"review", "--resolve", "2", "declined"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "main", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Recorded{}, want: 2, wantErr: errors.New("git gave no tree of the branch head: \"main\" is not a hex object id of 40 or 64 digits"), wantLedger: nil},
		{name: "when Run with review --resolve in AgentReview of the round after a review of no findings then returns 0 recording the resolution under the latest review", args: []string{"review", "--resolve", "2", "declined"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 2}, reviewed: change.Counted{Entries: 2}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}, change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{}, change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{nil, {change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(1), change.ResolutionIndex(1), change.Resolution{ID: 2, Settlement: change.Declined{}}}}},
		{name: "when Run with review --resolve in AgentReview with an id past the findings then returns 1 recording nothing", args: []string{"review", "--resolve", "3", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the latest review holds 2 findings, so the id 3 names none of them"), wantLedger: nil},
		{name: "when Run with review --resolve in AgentReview with no review in the round then returns 1 recording nothing", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("no review of this round has recorded findings, so the id 1 names no finding"), wantLedger: nil},
		{name: "when Run with review --reply in AgentReview then returns 1 recording nothing", args: []string{"review", "--reply", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is not in HumanReview; aoni review --reply replies in the threads of HumanReview only"), wantLedger: nil},
		{name: "when Run with review --resolve in AgentReview whose resolution another resolution recorded first then returns 1", args: []string{"review", "--resolve", "2", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni review --resolve recorded a resolution of this review first; run aoni next to see the findings as they stand"), wantLedger: nil},
		{name: "when Run with review --resolve in AgentReview whose resolution cannot be recorded then returns 2 with the write error", args: []string{"review", "--resolve", "2", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.RecordFailed{Err: fs.ErrPermission}, want: 2, wantErr: errors.New("cannot record the resolution: permission denied"), wantLedger: nil},
		{name: "when Run with review --resolve in AgentReview whose recording has no outcome then returns 2", args: []string{"review", "--resolve", "2", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: nil, want: 2, wantErr: errors.New("the resolution was not recorded: <nil>"), wantLedger: nil},
		{name: "when Run with review --resolve with a resolution neither accepted nor declined then returns 2 recording nothing", args: []string{"review", "--resolve", "2", "rejected"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Recorded{}, want: 2, wantErr: errors.New("usage: aoni review --resolve <id> accepted|declined: the resolution \"rejected\" is neither accepted nor declined"), wantLedger: nil},
		{name: "when Run with review --reply to the thread 0 then returns 1 recording nothing", args: []string{"review", "--reply", "0"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the thread 0 names no thread: threads count from 1"), wantLedger: nil},
		{name: "when Run with review followed by an argument without --resolve then returns 2 recording nothing", args: []string{"review", "2"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Recorded{}, want: 2, wantErr: errors.New("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: aoni review reads the findings from stdin and takes no argument \"2\""), wantLedger: nil},
		{name: "when Run with review -h then returns 2 with the usage reading no state", args: []string{"review", "-h"}, want: 2, wantErr: errors.New("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: flag: help requested")},
		{name: "when Run with review --help then returns 2 with the usage reading no state", args: []string{"review", "--help"}, want: 2, wantErr: errors.New("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: flag: help requested")},
		{name: "when Run with review and an unknown flag then returns 2 with the usage reading no state", args: []string{"review", "--settle"}, want: 2, wantErr: errors.New("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: flag provided but not defined: -settle")},
		{name: "when Run with review --resolve in Scoping then returns 1 recording nothing", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the scope of this change is not agreed; aoni review --resolve settles findings in AgentReview only"), wantLedger: nil},
		{name: "when Run with review --resolve in Editing after a must finding then returns 1 naming must recording nothing", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is in Editing, as its work is not declared done or a must finding sent it back; a must finding is settled by the next review, and aoni review --resolve settles task, imo and nit findings in AgentReview only"), wantLedger: nil},
		{name: "when Run with review --dispute of a must finding in Editing then returns 0 recording the dispute under the latest review", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(0), change.FindingID(1), change.Dispute{Reason: "r"}}}},
		{name: "when Run with review --dispute with a reason over the limit then returns 1 naming it recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.findings.max-comment-length = 2\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": "あいう"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("reason has 3 characters, more than max-comment-length 2 of [state-machine.review.findings] of .shampoo/settings.toml; shorten it and record it again"), wantLedger: nil},
		{name: "when Run with review --dispute with a limit of texts that is not an integer then returns 2 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.findings.max-comment-length = 1.5\n")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("[state-machine.review.findings] max-comment-length of .shampoo/settings.toml is not an integer"), wantLedger: nil},
		{name: "when Run with review --dispute whose repository root cannot be found then returns 2 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "", errors.New("exit status 128")
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot find the root of the repository: exit status 128"), wantLedger: nil, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: cannot find the root of the repository: exit status 128\n"},
		{name: "when Run with review --dispute whose settings cannot be read then returns 2 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileUnread{Err: fs.ErrPermission}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read .shampoo/settings.toml: permission denied"), wantLedger: nil},
		{name: "when Run with review --dispute of a nit finding in Editing then returns 1 recording nothing", args: []string{"review", "--dispute", "2"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the id 2 names no must finding of the latest review; only a must finding is disputed, and aoni review --resolve settles the others in AgentReview"), wantLedger: nil},
		{name: "when Run with review --dispute of a disputed must finding then returns 1 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, disputed: map[change.ReviewIndex]map[change.FindingID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"reason":"r"}`)}}}, stdin: `{"reason": "s"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the must finding 1 is disputed already, because \"r\"; a must finding is disputed once"), wantLedger: nil},
		{name: "when Run with review --dispute with input that is not a reason then returns 1 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": ""}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("reason is empty, null or only white space; a dispute is {\"reason\": \"...\"}"), wantLedger: nil},
		{name: "when Run with review --dispute preempted by another dispute then returns 1 naming the finding", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni review --dispute recorded a dispute of the must finding 1 first; a must finding is disputed once"), wantLedger: nil},
		{name: "when Run with review --dispute and a ledger that cannot be written then returns 2", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: change.RecordFailed{Err: errors.New("disk full")}, want: 2, wantErr: errors.New("cannot record the dispute: disk full"), wantLedger: nil},
		{name: "when Run with review --dispute and a recording of no kind then returns 2", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: nil, want: 2, wantErr: errors.New("the dispute was not recorded: <nil>"), wantLedger: nil},
		{name: "when Run with review --dispute in Editing before any review then returns 1 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("no review sent this change back with a must finding, so the id 1 names no must finding to dispute"), wantLedger: nil},
		{name: "when Run with review --dispute in AgentReview then returns 1 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 2}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the work of this change is declared done and in AgentReview, where the next review would not see a dispute; aoni review --dispute disputes a must finding in Editing only, before the work is declared done"), wantLedger: nil},
		{name: "when Run with review --dispute before the scope is agreed then returns 1 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the scope of this change is not agreed; aoni review --dispute disputes a must finding in Editing only"), wantLedger: nil},
		{name: "when Run with review --dispute with a question open then returns 1 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("a question asked in Editing is open; aoni review --dispute waits for aoni answer"), wantLedger: nil},
		{name: "when Run with review --dispute in HumanReview then returns 1 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, stdin: `{"reason": "r"}`, recording: change.Recorded{}, want: 1, wantErr: errors.New("the review of this change found no must finding and it is in HumanReview; aoni review --dispute disputes a must finding in Editing only"), wantLedger: nil},
		{name: "when Run with review --dispute in PR then returns 1 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Untold{PR: map[string]change.PR{"add-greeting": pr}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is approved and in PR; aoni review --dispute disputes a must finding in Editing only"), wantLedger: nil},
		{name: "when Run with review --dispute in Merged then returns 1 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the pull request of this change is merged; aoni review --dispute disputes a must finding in Editing only"), wantLedger: nil},
		{name: "when Run with review --dispute in Stuck then returns 1 recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the failed runs of aoni guard task in this change ran over their budget and it is in Stuck; aoni review --dispute disputes a must finding in Editing only"), wantLedger: nil},
		{name: "when Run with review --dispute in Abandoned then returns 1 naming Abandoned recording nothing", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: ``, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is abandoned and in Abandoned; aoni review --dispute disputes a must finding in Editing only"), wantLedger: nil},
		{name: "when Run with next in Editing after a must finding then returns 0 with the findings of the review with their disputes and the decisions as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, disputed: map[change.ReviewIndex]map[change.FindingID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"reason":"r"}`)}}}, stdin: ``, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Editing\",\"findings\":[{\"at\":[{\"commit\":\"abcdef0\"}],\"dispute\":\"r\",\"evidence\":\"e\",\"fix\":\"f\",\"id\":1,\"policy\":\"p\",\"severity\":\"must\"},{\"fix\":\"f\",\"id\":2,\"severity\":\"nit\"}],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n", wantErr: nil},
		{name: "when Run with review --resolve in Asking then returns 1 recording nothing", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("a question asked in Editing is open; aoni review --resolve waits for aoni answer"), wantLedger: nil},
		{name: "when Run with review --resolve declined in HumanReview then returns 1 recording nothing", args: []string{"review", "--resolve", "1", "declined"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, resolved: []change.Count{change.Counted{Entries: 1}}, settled: [][]change.LedgerRead{{change.Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the task of the thread 1 is filed as accepted only: the human resolved the thread, and the classification it gave has the last word"), wantLedger: nil},
		{name: "when Run with next in PR that waits for a workflow then returns 0 with the state PR, the approval and the action wait as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.PR{Approval: approval, Action: change.Wait{For: change.ChecksPending{First: "build"}}}}[branch]}, change.AttemptsRead{}, nil
		}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"PR\",\"approval\":\"4b825dc642cb6eb9a060e54bf8d69288fbee4904\",\"action\":\"wait\"}\n", wantLedger: nil},
		{name: "when Run with next in PR with no pull request then returns 0 with the action open-pr, its prompt and the decisions with who approved them as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","by":"human"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.PR{Approval: approval, Action: change.OpenPR{}}}[branch]}, change.AttemptsRead{}, nil
		}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"PR\",\"approval\":\"4b825dc642cb6eb9a060e54bf8d69288fbee4904\",\"action\":\"open-pr\",\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"approval\":{\"by\":\"human\"}},\"prompt\":\"Write the \\\"decisions\\\" beside this prompt into the body of the pull request, in your own words, for a reader of the pull request who was not in the session: what was decided, why, and why not the alternatives. That is the agreed decisions with their \\\"why\\\" and \\\"why_not\\\", and each of the \\\"answers\\\" with its \\\"alternatives\\\" and \\\"tradeoffs\\\". State who approved the change as \\\"decisions\\\".\\\"approval\\\" tells it by its \\\"by\\\", and, for an approval by the rules, the rules its \\\"rules\\\" names; with no \\\"by\\\", the approver is not recorded. Quote no words of the human, the \\\"answer\\\" of a question among them, but state what was decided. Include nothing that only the session should see.\\n\"}\n", wantLedger: nil},
		{name: "when Run with next in PR with no pull request and an answered question absent from the ledger then returns 2 with its error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, question: change.Absent{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.PR{Approval: approval, Action: change.OpenPR{}}}[branch]}, change.AttemptsRead{}, nil
		}, recording: change.Recorded{}, want: 2, wantErr: errors.New("the ledger is broken: it holds no question 0"), wantLedger: nil},
		{name: "when Run with next --wait in PR with a workflow that fails after a wait then returns 0 with the action fix-pr as JSON after one line of the wait", args: []string{"next", "--wait"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func() func(string, change.Known, change.Approval) (change.Decision, change.AttemptsRead, error) {
			rounds := 0
			return func(_ string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
				states := []change.State{change.PR{Approval: approval, Action: change.Wait{For: change.ChecksPending{First: "build"}}}, change.Failing{Fault: change.ChecksFailed{First: change.Failure{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}}}}
				rounds++
				return change.Settled{State: states[rounds-1]}, change.AttemptsRead{}, nil
			}
		}(), now: time.Date(2023, 11, 14, 23, 13, 20, 0, time.UTC), recording: change.Recorded{}, lookupEnv: func(string) (string, bool) { return "", false }, want: 0, wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":[{\"workflow\":\"build\",\"url\":\"https://github.com/octo/greeting/actions/runs/1\"}],\"reviews\":[],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n", wantLedger: nil, wantSlept: []time.Duration{15 * time.Second}, wantStderr: "waiting for the expected workflows that have not completed: build; checking again in 15s\n"},
		{name: "when Run with next --wait in PR with a workflow to wait for and an invalid stderr then returns 2 with the write error before any wait", args: []string{"next", "--wait"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func() func(string, change.Known, change.Approval) (change.Decision, change.AttemptsRead, error) {
			rounds := 0
			return func(_ string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
				states := []change.State{change.PR{Approval: approval, Action: change.Wait{For: change.ChecksPending{First: "build"}}}, change.Failing{Fault: change.ChecksFailed{First: change.Failure{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}}}}
				rounds++
				return change.Settled{State: states[rounds-1]}, change.AttemptsRead{}, nil
			}
		}(), now: time.Date(2023, 11, 14, 23, 13, 20, 0, time.UTC), recording: change.Recorded{}, lookupEnv: func(string) (string, bool) { return "", false }, stderr: (*os.File)(nil), want: 2, wantErr: errors.New("cannot write what aoni waits for: invalid argument"), wantLedger: nil},
		{name: "when Run with next --wait with a scale of the intervals that is no number then returns 2 with the scale named", args: []string{"next", "--wait"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, recording: change.Recorded{}, lookupEnv: func(name string) (string, bool) { return map[string]string{"AONI_WAIT_SCALE": "fast"}[name], true }, want: 2, wantErr: errors.New(`AONI_WAIT_SCALE is "fast", not a positive number`), wantLedger: nil},
		{name: "when Run with next in PR and a trunk that cannot be asked for the change then returns 2 with its error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(string, change.Known, change.Approval) (change.Decision, change.AttemptsRead, error) {
			return nil, change.AttemptsRead{}, errors.New("cannot read the runs of the branch: exit status 1")
		}, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the runs of the branch: exit status 1"), wantLedger: nil},
		{name: "when Run with next in PR and settings asked for the trunk with a maximum wait that is a float then returns 2 with the error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(_ string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.MergeNow{Number: 7, Approvals: change.NoReviewers{}, By: approval.By}, change.AttemptsRead{}, nil
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(root string) change.SettingsReading {
			return map[string]change.FileContent{"/repo": change.FileContent("[orchestrator]\nmax-wait-minutes = 60.0\n")}[root]
		}, recording: change.Recorded{}, want: 2, wantErr: errors.New("[orchestrator] max-wait-minutes of .shampoo/settings.toml is not an integer"), wantLedger: nil},
		{name: "when Run with next in PR with a failed workflow then returns 0 with the state Editing, the action fix-pr, the failures and the decisions as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, _ change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Failing{Fault: change.ChecksFailed{First: change.Failure{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}}}}[branch]}, change.AttemptsRead{}, nil
		}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":[{\"workflow\":\"build\",\"url\":\"https://github.com/octo/greeting/actions/runs/1\"}],\"reviews\":[],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n", wantLedger: nil},
		{name: "when Run with next in PR that waits for a reviewer then returns 0 with the state PR, the action wait and the reviewers as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.PR{Approval: approval, Action: change.AwaitingReviewers{First: "alice"}}}[branch]}, change.AttemptsRead{}, nil
		}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"PR\",\"approval\":\"4b825dc642cb6eb9a060e54bf8d69288fbee4904\",\"action\":\"wait\",\"reviewers\":[\"alice\"]}\n", wantLedger: nil},
		{name: "when Run with next in PR with a failed workflow and changes requested then returns 0 with the state Editing, the action fix-pr, the failures, the reviews and the decisions as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, _ change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Failing{Fault: change.Rejected{Failures: []change.Failure{{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}}, Changes: change.ChangesRequested{First: change.RequestedChange{Reviewer: "alice", Body: "Greet by name"}}}}}[branch]}, change.AttemptsRead{}, nil
		}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":[{\"workflow\":\"build\",\"url\":\"https://github.com/octo/greeting/actions/runs/1\"}],\"reviews\":[{\"reviewer\":\"alice\",\"body\":\"Greet by name\"}],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n", wantLedger: nil},
		{name: "when Run with next in PR with a failed workflow and an answered question absent from the ledger then returns 2 with its error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{Entries: 1}, question: change.Absent{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, _ change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Failing{Fault: change.ChecksFailed{First: change.Failure{Workflow: "build", URL: "https://github.com/octo/greeting/actions/runs/1"}}}}[branch]}, change.AttemptsRead{}, nil
		}, recording: change.Recorded{}, want: 2, wantErr: errors.New("the ledger is broken: it holds no question 0"), wantLedger: nil},
		{name: "when Run with next in PR with a pull request that conflicts with its base then returns 0 with the state Editing, the action fix-pr, the failures, the conflict and the decisions as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, _ change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Failing{Fault: change.Conflicted{Base: "release", Failures: []change.Failure{}, Reviews: []change.RequestedChange{}}}}[branch]}, change.AttemptsRead{}, nil
		}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":[],\"conflict\":{\"base\":\"release\"},\"reviews\":[],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n", wantLedger: nil},
		{name: "when Run with next in PR merged by the method of the settings then returns 0 recording the measures with the state Merged and the action merged as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, wantMerged: []any{change.PullRequestNumber(7), change.SquashMerge{}}, approvedOnTrunk: func(_ string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.MergeNow{Number: 7, Approvals: change.NoReviewers{}, By: approval.By, CI: new(change.Waited(10 * time.Minute))}, change.AttemptsRead{}, nil
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(root string) change.SettingsReading {
			return map[string]change.FileContent{"/repo": change.FileContent("[orchestrator]\nmerge = \"squash\"\n")}[root]
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n", wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1, Waits: change.Waits{CI: new(change.Waited(10 * time.Minute))}}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in PR and unreadable settings asked for the trunk then returns 2 with their error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(_ string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.MergeNow{Number: 7, Approvals: change.NoReviewers{}, By: approval.By}, change.AttemptsRead{}, nil
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileUnread{Err: errors.New("permission denied")}
		}, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read .shampoo/settings.toml: permission denied"), wantLedger: nil},
		{name: "when Run with next in Merged with no statistic then returns 0 recording the measures of the change with the action merged as JSON", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n", wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with a cost check that judges the change costly then returns 0 recording the workflow review with the action review-workflow and the costly with its records as JSON", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\ncost-check = \"costly\"\n")
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "costly", Reading: change.FileContent("command = \"cat <records>\"\n")}}
		}, runCostCheck: func(root string, command change.Command, records change.Records) (change.Exited, error) {
			return change.Exited{Code: 1, Output: append([]byte(root+" "+string(command)+"\n"), records...)}, nil
		}, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"review-workflow\",\"costly\":{\"change\":\"add-greeting\",\"check\":\"costly\",\"output\":\"/repo cat \\u003crecords\\u003e\\n{\\\"change\\\":\\\"add-greeting\\\",\\\"creation\\\":\\\"0000 aoni \\\\u003caoni@example.com\\\\u003e refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD\\\",\\\"rounds\\\":1,\\\"must-findings\\\":0,\\\"failed-runs\\\":0,\\\"stuck\\\":0,\\\"questions\\\":0,\\\"changed-lines\\\":1,\\\"lead-time\\\":0,\\\"must-threads\\\":0,\\\"shift-right-threads\\\":0,\\\"approval\\\":{}}\\n\"}}\n", wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}, {"/repo/.git", "add-greeting", "1"}: change.WorkflowReview{Of: change.NamedChange{Change: "add-greeting"}}}, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with a cost check that lets the change go then returns 0 recording the measures with the action merged as JSON", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\ncost-check = \"costly\"\n")
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "costly", Reading: change.FileContent("command = \"cat <records>\"\n")}}
		}, runCostCheck: func(root string, command change.Command, records change.Records) (change.Exited, error) {
			return change.Exited{Code: 0, Output: append([]byte(root+" "+string(command)+"\n"), records...)}, nil
		}, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n", wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with a cost check that exits 3 then returns 2 keeping the measures recorded", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\ncost-check = \"costly\"\n")
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "costly", Reading: change.FileContent("command = \"cat <records>\"\n")}}
		}, runCostCheck: func(root string, command change.Command, records change.Records) (change.Exited, error) {
			return change.Exited{Code: 3, Output: append([]byte(root+" "+string(command)+"\n"), records...)}, nil
		}, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 2, wantErr: errors.New("the cost check \"costly\" exited 3, which is neither 0 nor 1, so it judged nothing of the change; the change stays Merged, and aoni next runs the check again once it is repaired:\n/repo cat <records>\n{\"change\":\"add-greeting\",\"creation\":\"0000 aoni \\u003caoni@example.com\\u003e refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD\",\"rounds\":1,\"must-findings\":0,\"failed-runs\":0,\"stuck\":0,\"questions\":0,\"changed-lines\":1,\"lead-time\":0,\"must-threads\":0,\"shift-right-threads\":0,\"approval\":{}}\n"), wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}},
		{name: "when Run with next in Merged with a cost check the shell cannot start then returns 2 keeping the measures recorded", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\ncost-check = \"costly\"\n")
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "costly", Reading: change.FileContent("command = \"cat <records>\"\n")}}
		}, runCostCheck: func(string, change.Command, change.Records) (change.Exited, error) {
			return change.Exited{}, errors.New("no temporary directory")
		}, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot run the cost check \"costly\": no temporary directory"), wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}},
		{name: "when Run with next in Merged with a cost check that names no check then returns 2 keeping the measures recorded", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\ncost-check = \"costly\"\n")
		}, readChecks: func(string) change.DirectoryReading { return change.DirectoryListed{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 2, wantErr: errors.New("[state-machine.workflow-review] cost-check \"costly\" of .shampoo/settings.toml names no check of .shampoo/checks/"), wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}},
		{name: "when Run with next in Merged with checks that cannot be read for the cost check then returns 2 keeping the measures recorded", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\ncost-check = \"costly\"\n")
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryUnlisted{Err: errors.New("permission denied")}
		}, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the configuration of the checks: permission denied"), wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}},
		{name: "when Run with next in Merged with a root of the repository that git cannot find for the cost check then returns 2 keeping the measures recorded", topLevel: func() (string, error) { return "", errors.New("not a git repository") }, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\ncost-check = \"costly\"\n")
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryUnlisted{Err: errors.New("permission denied")}
		}, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot find the root of the repository: not a git repository"), wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: cannot find the root of the repository: not a git repository\n"},
		{name: "when Run with next in Merged with no statistic and the tokens of two stops then returns 0 recording their sum with the measures of the change", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, spent: [][]byte{[]byte(`{"input":1,"cache-creation":2,"cache-read":3,"output":4}`), []byte(`{"input":10,"cache-creation":20,"cache-read":30,"output":40}`)}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n", wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1, Tokens: &change.Tokens{Input: 11, CacheCreation: 22, CacheRead: 33, Output: 44}}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with tokens that cannot be read then returns 2 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, spentErr: errors.New("permission denied"), numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the tokens in the ledger: permission denied"), wantLedger: nil},
		{name: "when Run with next in Merged with broken tokens then returns 2 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, spent: [][]byte{[]byte(`{"input":-1}`)}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 2, wantErr: errors.New("the ledger is broken: the tokens of a stop {\"input\":-1}: the tally -1 is negative"), wantLedger: nil},
		{name: "when Run with next in Merged with statistics that cannot be counted then returns 2 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Uncountable{Err: errors.New("permission denied")}, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot count the statistics in the ledger: permission denied"), wantLedger: nil},
		{name: "when Run with next in Merged with 10 earlier changes and lines beyond their limit then returns 0 recording the measures and the workflow review with the action review-workflow and the outliers as JSON", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 10}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "100\t0\tadd-greeting.txt\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"review-workflow\",\"outliers\":[{\"change\":\"add-greeting\",\"measure\":\"changed-lines\",\"value\":100,\"limit\":29.37686444790025}]}\n", wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "10"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 100}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}, {"/repo/.git", "add-greeting", "11"}: change.WorkflowReview{Of: change.NamedChange{Change: "add-greeting"}}}, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with 10 earlier changes and lines within their limit then returns 0 recording the measures with the action merged as JSON", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 10}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n", wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "10"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with the changed lines that git cannot give then returns 2 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(change.Known) (string, error) {
			return "", errors.New("exit status 128")
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the lines changed since the branch was created: exit status 128"), wantLedger: nil},
		{name: "when Run with next in Merged with a statistic another next recorded first in the place of the measures then returns 1", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni next recorded a statistic in the place of the measures of the change first; run aoni next again"), wantLedger: nil},
		{name: "when Run with next in Merged with its measures recorded within the limits then returns 0 recording nothing with the action merged as JSON", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 11}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n", wantLedger: nil, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with its measures recorded beyond a limit then returns 0 recording the workflow review with the action review-workflow as JSON", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 11}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"review-workflow\",\"outliers\":[{\"change\":\"add-greeting\",\"measure\":\"changed-lines\",\"value\":100,\"limit\":29.37686444790025}]}\n", wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "11"}: change.WorkflowReview{Of: change.NamedChange{Change: "add-greeting"}}}, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with a workflow review recorded after its measures then returns 0 recording nothing with the action merged as JSON", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 12}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}, change.Present{Content: []byte(`{"review":"workflow"}`)}}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n", wantLedger: nil, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with its measures recorded after a failed workflow review beyond the budget then returns 0 recording nothing with the action hand-to-human and the review as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 22}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-11","creation":"11","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}, change.Present{Content: []byte(`{"review":"workflow"}`)}, change.Present{Content: []byte(`{"change":"merged-12","creation":"12","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-13","creation":"13","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-14","creation":"14","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-15","creation":"15","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-16","creation":"16","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-17","creation":"17","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-18","creation":"18","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-19","creation":"19","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-20","creation":"20","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\nmax-failed-attempts = 0\n")
		}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"hand-to-human\",\"reviews\":[{\"outliers\":[{\"change\":\"merged-11\",\"measure\":\"changed-lines\",\"value\":100,\"limit\":29.37686444790025}],\"effect\":[{\"measure\":\"rounds\",\"before\":1,\"after\":1,\"verdict\":\"unchanged\"},{\"measure\":\"must-findings\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"failed-runs\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"stuck\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"questions\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"changed-lines\",\"before\":6.46835907023554,\"after\":4.755930902871147,\"verdict\":\"unchanged\"},{\"measure\":\"lead-time\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"must-threads\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"shift-right-threads\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"}]}]}\n", wantErr: nil, wantLedger: nil, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with a failed workflow review and settings that are not TOML then returns 2 recording nothing", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 22}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-11","creation":"11","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}, change.Present{Content: []byte(`{"review":"workflow"}`)}, change.Present{Content: []byte(`{"change":"merged-12","creation":"12","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-13","creation":"13","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-14","creation":"14","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-15","creation":"15","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-16","creation":"16","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-17","creation":"17","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-18","creation":"18","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-19","creation":"19","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-20","creation":"20","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review\n")
		}, recording: change.Recorded{}, want: 2, wantErr: errors.New(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table: toml: line 2: expected '.' or ']' to end table name, but got '\\n' instead"), wantLedger: nil},
		{name: "when Run with next in Merged with its own workflow review failed beyond the budget then returns 0 recording nothing with the action hand-to-human as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 22}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}, change.Present{Content: []byte(`{"review":"workflow"}`)}, change.Present{Content: []byte(`{"change":"merged-12","creation":"12","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-13","creation":"13","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-14","creation":"14","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-15","creation":"15","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-16","creation":"16","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-17","creation":"17","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-18","creation":"18","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-19","creation":"19","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-20","creation":"20","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-21","creation":"21","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\nmax-failed-attempts = 0\n")
		}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Merged\",\"action\":\"hand-to-human\",\"reviews\":[{\"outliers\":[{\"change\":\"add-greeting\",\"measure\":\"changed-lines\",\"value\":100,\"limit\":29.37686444790025}],\"effect\":[{\"measure\":\"rounds\",\"before\":1,\"after\":1,\"verdict\":\"unchanged\"},{\"measure\":\"must-findings\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"failed-runs\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"stuck\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"questions\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"changed-lines\",\"before\":6.46835907023554,\"after\":4.755930902871147,\"verdict\":\"unchanged\"},{\"measure\":\"lead-time\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"must-threads\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"},{\"measure\":\"shift-right-threads\",\"before\":0,\"after\":0,\"verdict\":\"unchanged\"}]}]}\n", wantErr: nil, wantLedger: nil, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with its own workflow review failed and settings that are not TOML then returns 2 recording and deleting nothing", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 22}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}, change.Present{Content: []byte(`{"review":"workflow"}`)}, change.Present{Content: []byte(`{"change":"merged-12","creation":"12","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-13","creation":"13","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-14","creation":"14","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-15","creation":"15","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-16","creation":"16","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-17","creation":"17","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-18","creation":"18","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-19","creation":"19","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-20","creation":"20","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-21","creation":"21","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review\n")
		}, recording: change.Recorded{}, want: 2, wantErr: errors.New(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table: toml: line 2: expected '.' or ']' to end table name, but got '\\n' instead"), wantLedger: nil},
		{name: "when Run with answer in Merged with the budget of failed workflow reviews spent then returns 0 recording the direction beside the measures", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"answer": "Cut the changes smaller"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, statistics: change.Counted{Entries: 22}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-11","creation":"11","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}, change.Present{Content: []byte(`{"review":"workflow"}`)}, change.Present{Content: []byte(`{"change":"merged-12","creation":"12","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-13","creation":"13","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-14","creation":"14","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-15","creation":"15","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-16","creation":"16","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-17","creation":"17","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-18","creation":"18","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-19","creation":"19","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-20","creation":"20","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\nmax-failed-attempts = 0\n")
		}, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "22"}: change.HumanDirection{Direction: change.Answer{Answer: "Cut the changes smaller"}}}},
		{name: "when Run with answer in Merged with the budget spent and a choice then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"answer": "Cut the changes smaller", "choice": "rescope"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, statistics: change.Counted{Entries: 22}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-11","creation":"11","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}, change.Present{Content: []byte(`{"review":"workflow"}`)}, change.Present{Content: []byte(`{"change":"merged-12","creation":"12","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-13","creation":"13","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-14","creation":"14","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-15","creation":"15","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-16","creation":"16","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-17","creation":"17","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-18","creation":"18","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-19","creation":"19","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-20","creation":"20","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review]\nmax-failed-attempts = 0\n")
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the answer holds the unknown key \"choice\""), wantLedger: nil},
		{name: "when Run with answer in Merged with a failed workflow review and settings that are not TOML then returns 2 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"answer": "Cut the changes smaller"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, statistics: change.Counted{Entries: 22}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-11","creation":"11","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}, change.Present{Content: []byte(`{"review":"workflow"}`)}, change.Present{Content: []byte(`{"change":"merged-12","creation":"12","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-13","creation":"13","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-14","creation":"14","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-15","creation":"15","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-16","creation":"16","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-17","creation":"17","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-18","creation":"18","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-19","creation":"19","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-20","creation":"20","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review\n")
		}, recording: change.Recorded{}, want: 2, wantErr: errors.New(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table: toml: line 2: expected '.' or ']' to end table name, but got '\\n' instead"), wantLedger: nil},
		{name: "when Run with answer in Merged with a statistic that cannot be read then returns 2 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"answer": "Cut the changes smaller"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, statistics: change.Counted{Entries: 1}, statistic: []change.LedgerRead{change.Unreadable{Err: errors.New("permission denied")}}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.workflow-review\n")
		}, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the statistic 0 in the ledger: permission denied"), wantLedger: nil},
		{name: "when Run with next in Merged beyond a limit and a workflow review another next recorded first then returns 1", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 11}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}}, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni next recorded a statistic in the place of the workflow review first; run aoni next again"), wantLedger: nil},
		{name: "when Run with next in Merged beyond a limit and a workflow review that cannot be written then returns 2 with the write error", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 11}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}}, recording: change.RecordFailed{Err: fs.ErrPermission}, want: 2, wantErr: errors.New("cannot record the workflow review: permission denied"), wantLedger: nil},
		{name: "when Run with next in Merged beyond a limit and a workflow review whose recording has no outcome then returns 2", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 11}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)}}, recording: nil, want: 2, wantErr: errors.New("the workflow review was not recorded: <nil>"), wantLedger: nil},
		{name: "when Run with next in PR and a push URL that names no repository then returns 1 with its error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(string, change.Known, change.Approval) (change.Decision, change.AttemptsRead, error) {
			return nil, change.AttemptsRead{}, change.NoRepository{Remote: "origin", URL: "git@github.com:aoni.git"}
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the push URL \"git@github.com:aoni.git\" of the remote \"origin\" names no repository: its path gives no owner or no name"), wantLedger: nil},
		{name: "when Run with agree in PR then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Untold{PR: map[string]change.PR{"add-greeting": pr}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is approved and in PR; aoni agree leaves Scoping only"), wantLedger: nil},
		{name: "when Run with agree in Merged then returns 1 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the pull request of this change is merged; aoni agree leaves Scoping only"), wantLedger: nil},
		{name: "when Run with ask in PR then returns 1 recording nothing", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Untold{PR: map[string]change.PR{"add-greeting": pr}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is approved and in PR; aoni ask leaves Scoping and Editing only"), wantLedger: nil},
		{name: "when Run with ask in Merged then returns 1 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the pull request of this change is merged; aoni ask leaves Scoping and Editing only"), wantLedger: nil},
		{name: "when Run with answer in PR then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"answer": "a"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Untold{PR: map[string]change.PR{"add-greeting": pr}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is approved and in PR; no question is open; aoni answer leaves Asking, Stuck and HumanReview only"), wantLedger: nil},
		{name: "when Run with answer in Merged then returns 1 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"answer": "a"}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, statistics: change.Counted{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the pull request of this change is merged and the budget of failed workflow reviews is not spent; no direction is open; aoni answer leaves Asking, Stuck, HumanReview and a spent budget in Merged only"), wantLedger: nil},
		{name: "when Run with guard task in PR then returns 1 recording nothing", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Untold{PR: map[string]change.PR{"add-greeting": pr}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is approved and in PR; aoni guard task leaves Editing only"), wantLedger: nil},
		{name: "when Run with guard edit in PR then returns 0 reading nothing of the pull request", args: []string{"guard", "edit"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, recording: change.Recorded{}, want: 0, wantErr: nil, wantLedger: nil},
		{name: "when Run with guard task in Merged then returns 1 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the pull request of this change is merged; aoni guard task leaves Editing only"), wantLedger: nil},
		{name: "when Run with review in PR then returns 1 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"findings": []}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Untold{PR: map[string]change.PR{"add-greeting": pr}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is approved and in PR; aoni review leaves AgentReview only"), wantLedger: nil},
		{name: "when Run with review in Merged then returns 1 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: `{"findings": []}`, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the pull request of this change is merged; aoni review leaves AgentReview only"), wantLedger: nil},
		{name: "when Run with review --resolve in PR then returns 1 recording nothing", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Untold{PR: map[string]change.PR{"add-greeting": pr}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is approved and in PR; aoni review --resolve settles findings in AgentReview only"), wantLedger: nil},
		{name: "when Run with review --resolve in Merged then returns 1 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the pull request of this change is merged; aoni review --resolve settles findings in AgentReview only"), wantLedger: nil},
		{name: "when Run with approve in HumanReview then returns 0 recording the tree of the branch head", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: map[change.ReviewIndex]change.Approval{0: {Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: change.ApprovedByHuman{}}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingApproval{Review: 0}}},
		{name: "when Run with approve in HumanReview and a ref that git cannot write then returns 2 with the error, keeping the approval recorded", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: change.Recorded{}, wantErr: errors.New("the approval is recorded in the ledger, but git cannot point a ref of aoni's own at its tree, so git gc may drop that tree: cannot lock ref"), keepErr: errors.New("cannot lock ref"), want: 2, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: map[change.ReviewIndex]change.Approval{0: {Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: change.ApprovedByHuman{}}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingApproval{Review: 0}}},
		{name: "when Run with approve in HumanReview with a thread open then returns 1 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"push-back","grounds":"g"}`)}}}}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("a thread of this round of HumanReview is open; aoni approve waits until aoni answer resolves every thread"), wantLedger: nil},
		{name: "when Run with approve in HumanReview with a task to file not filed then returns 1 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, change.Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("a task to file of this round of HumanReview is not filed; aoni approve waits until aoni review --resolve <thread> accepted files every task that aoni next lists"), wantLedger: nil},
		{name: "when Run with approve in HumanReview with the task to file filed then returns 0 recording the tree of the branch head", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, change.Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, approval: change.Absent{}, filed: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte{}}}}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: map[change.ReviewIndex]change.Approval{0: {Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: change.ApprovedByHuman{}}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingApproval{Review: 0}}},
		{name: "when Run with review --resolve accepted in HumanReview on a task to file then returns 0 recording it filed", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, change.Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(0), change.ThreadID(1)}}},
		{name: "when Run with review --resolve accepted in HumanReview on a task another aoni review filed first then returns 1", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, change.Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, approval: change.Absent{}, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni review --resolve filed the task of the thread 1 first"), wantLedger: nil},
		{name: "when Run with review --resolve accepted in HumanReview on a task whose filing cannot be recorded then returns 2", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, change.Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, approval: change.Absent{}, recording: change.RecordFailed{Err: errors.New("disk full")}, want: 2, wantErr: errors.New("cannot record the task of the thread 1 filed: disk full"), wantLedger: nil},
		{name: "when Run with review --resolve accepted in HumanReview on a task already filed then returns 1 recording nothing", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, change.Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, approval: change.Absent{}, filed: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte{}}}}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the task of the thread 1 is already filed"), wantLedger: nil},
		{name: "when Run with approve in HumanReview with every thread resolved and none to fix then returns 0 recording the tree of the branch head", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"push-back","grounds":"g"}`)}, change.Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: map[change.ReviewIndex]change.Approval{0: {Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: change.ApprovedByHuman{}}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingApproval{Review: 0}}},
		{name: "when Run with approve in HumanReview with a fixup commit on the branch then returns 1 naming it recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, subjects: "6ef19b41225c5369f1c104d45d8d85efa9b057b5 fixup! Add greeting.txt\n", legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New(`the commit 6ef19b41225c5369f1c104d45d8d85efa9b057b5 "fixup! Add greeting.txt" on the branch is left to squash; the change moves into PR once git rebase --autosquash squashes it`), wantLedger: nil},
		{name: "when Run with approve in HumanReview whose commits cannot be read then returns 2 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, subjectsErr: errors.New("exit status 128"), legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the commits of the branch since its creation: exit status 128"), wantLedger: nil},
		{name: "when Run with approve in HumanReview whose log of commits does not parse then returns 2 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, subjects: "fatal: bad revision\n", legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: change.Recorded{}, want: 2, wantErr: errors.New(`git gave no commits of the branch: the line "fatal: bad revision\n" of the log names no commit: "fatal:" is not a hex object id of 40 or 64 digits`), wantLedger: nil},
		{name: "when Run with approve in HumanReview whose branch head has no tree then returns 2 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "", errors.New("exit status 128")
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the tree of the branch head: exit status 128"), wantLedger: nil},
		{name: "when Run with approve in HumanReview whose tree of the branch head is not an object id then returns 2 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "fatal: not a git repository", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: change.Recorded{}, want: 2, wantErr: errors.New("git gave no tree of the branch head: \"fatal: not a git repository\" is not a hex object id of 40 or 64 digits"), wantLedger: nil},
		{name: "when Run with approve in HumanReview preempted by another approve then returns 1", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni approve recorded the approval of this change first; it is in PR"), wantLedger: nil},
		{name: "when Run with approve in HumanReview whose approval cannot be recorded then returns 2 with the error", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: change.RecordFailed{Err: fs.ErrPermission}, want: 2, wantErr: errors.New("cannot record the approval: permission denied"), wantLedger: nil},
		{name: "when Run with approve in HumanReview with no outcome of the recording then returns 2", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Absent{}, recording: nil, want: 2, wantErr: errors.New("the approval was not recorded: <nil>"), wantLedger: nil},
		{name: "when Run with approve in Scoping then returns 1 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the scope of this change is not agreed; aoni approve leaves HumanReview only"), wantLedger: nil},
		{name: "when Run with approve in Editing then returns 1 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the work of this change is not declared done; aoni approve leaves HumanReview only"), wantLedger: nil},
		{name: "when Run with approve in Asking then returns 1 naming the state the open question was asked in", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("a question asked in Editing is open; aoni approve waits for aoni answer"), wantLedger: nil},
		{name: "when Run with approve in AgentReview then returns 1 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the work of this change is declared done and it is in AgentReview; aoni approve leaves HumanReview only"), wantLedger: nil},
		{name: "when Run with approve in PR then returns 1 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Untold{PR: map[string]change.PR{"add-greeting": pr}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is already approved and in PR; aoni approve leaves HumanReview only"), wantLedger: nil},
		{name: "when Run with approve in Merged then returns 1 recording nothing", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, alreadyOnTrunk: func(branch string, _ change.Known, pr change.PR) (change.Decision, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: pr.Approval.By}}[branch]}, nil
		}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the pull request of this change is merged; aoni approve leaves HumanReview only"), wantLedger: nil},
		{name: "when Run with next in Stuck then returns 0 with the state Stuck and the action hand-to-human as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Stuck\",\"action\":\"hand-to-human\",\"branch\":\"add-greeting\"}\n", wantLedger: nil},
		{name: "when Run with next in Stuck after reviews that did not converge then returns 0 with the action hand-to-human and their policies as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 0, stop: change.Present{Content: []byte(`{"policies":["functions","dead-code"]}`)}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Stuck\",\"action\":\"hand-to-human\",\"branch\":\"add-greeting\",\"policies\":[\"functions\",\"dead-code\"]}\n", wantLedger: nil},
		{name: "when Run with review in Stuck after reviews that did not converge then returns 1 naming the budget of reviews", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"findings": []}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 0, stop: change.Present{Content: []byte(`{"policies":["functions"]}`)}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the must findings of the reviews of this change did not converge within their budget and it is in Stuck; aoni review leaves AgentReview only"), wantLedger: nil},
		{name: "when Run with answer in Stuck then returns 0 recording the direction of the human", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "go with d"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.NextDirection(1), change.Direction{Answer: change.Answer{Answer: "go with d"}, Choice: change.Redirect{}}}}},
		{name: "when Run with answer in Stuck choosing to rescope then returns 0 recording the rescope", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "narrow it", "choice": "rescope"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.NextDirection(1), change.Direction{Answer: change.Answer{Answer: "narrow it"}, Choice: change.Rescope{}}}}},
		{name: "when Run with answer in Stuck with an unknown choice then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "narrow it", "choice": "restart"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New(`the "choice" of the answer is "restart", which is not one of "abandon", "rescope"`), wantLedger: nil},
		{name: "when Run with answer in Asking with a choice then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "go with d", "choice": "rescope"}`, legacyDone: change.Undeclared{}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New(`the answer holds the unknown key "choice"`), wantLedger: nil},
		{name: "when Run with next after a rescope then returns 0 reporting Scoping", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}, rescoped: change.Absent{}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, want: 0, wantStdout: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with agree after a rescope then returns 0 recording the decisions under the rescope", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"scope": "t", "done_when": ["e"], "approach": "b", "commit_plan": ["d"], "why": "y", "why_not": "n", "skip_human_review": true}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}, rescoped: change.Absent{}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.NextDirection(0), change.Decisions{Scope: "t", DoneWhen: []change.Word{"e"}, Approach: "b", CommitPlan: []change.Word{"d"}, Why: change.Reasoned("y"), WhyNot: change.Reasoned("n"), Skip: change.Skipped{}}}}},
		{name: "when Run with agree after the decisions of a rescope then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"scope": "t", "done_when": ["e"], "approach": "b", "commit_plan": ["d"]}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}, rescoped: change.Present{Content: []byte(`{"scope":"t","done_when":["e"],"approach":"b","commit_plan":["d"]}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the scope of this change is already agreed; aoni agree leaves Scoping only"), wantLedger: nil},
		{name: "when Run with answer in Stuck whose direction another aoni answer recorded first then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "go with d"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni answer recorded its answer first; that answer stays in the ledger"), wantLedger: nil},
		{name: "when Run with agree in Stuck then returns 1 recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the failed runs of aoni guard task in this change ran over their budget and it is in Stuck; aoni agree leaves Scoping only"), wantLedger: nil},
		{name: "when Run with ask in Stuck then returns 1 recording nothing", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"question": "a or b?"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the failed runs of aoni guard task in this change ran over their budget and it is in Stuck; aoni ask leaves Scoping and Editing only"), wantLedger: nil},
		{name: "when Run with guard task in Stuck then returns 1 recording nothing", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the failed runs of aoni guard task in this change ran over their budget and it is in Stuck; aoni guard task waits for the direction of a human through aoni answer"), wantLedger: nil},
		{name: "when Run with review in Stuck then returns 1 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"findings": []}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the failed runs of aoni guard task in this change ran over their budget and it is in Stuck; aoni review leaves AgentReview only"), wantLedger: nil},
		{name: "when Run with review --resolve in Stuck then returns 1 recording nothing", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the failed runs of aoni guard task in this change ran over their budget and it is in Stuck; aoni review --resolve settles findings in AgentReview only"), wantLedger: nil},
		{name: "when Run with approve in Stuck then returns 1 recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 2, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the failed runs of aoni guard task in this change ran over their budget and it is in Stuck; aoni approve leaves HumanReview only"), wantLedger: nil},
		{name: "when Run with next in Abandoned then returns 0 with the state Abandoned and no action as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 0, wantStdout: "{\"state\":\"Abandoned\"}\n", wantLedger: nil, dropping: change.Dropped{}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in PR merged by the method of the settings with refs that git cannot delete then returns 2 with the error, keeping the pull request merged and the measures recorded", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, wantMerged: []any{change.PullRequestNumber(7), change.SquashMerge{}}, approvedOnTrunk: func(_ string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.MergeNow{Number: 7, Approvals: change.NoReviewers{}, By: approval.By, CI: new(change.Waited(10 * time.Minute))}, change.AttemptsRead{}, nil
		}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(root string) change.SettingsReading {
			return map[string]change.FileContent{"/repo": change.FileContent("[orchestrator]\nmerge = \"squash\"\n")}[root]
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New("the change is merged, but git cannot delete the refs that keep its trees; a later aoni next deletes what is left: cannot lock ref"), wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1, Waits: change.Waits{CI: new(change.Waited(10 * time.Minute))}}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}, dropping: change.DropFailed{Err: errors.New("cannot lock ref")}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with no statistic and refs that git cannot delete then returns 2 with the error, keeping the measures recorded", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{}, numstat: func(created change.Known) (string, error) {
			return map[change.Hash]string{"e6e7": "1\t0\tgreeting.go\n"}[created.Start], nil
		}, now: time.Unix(1700000000, 0), recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New("the change is merged, but git cannot delete the refs that keep its trees; a later aoni next deletes what is left: cannot lock ref"), wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0"}: change.MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: change.Measures{Rounds: 1, ChangedLines: 1}, Approval: &change.RecordedApproval{By: change.ApprovedByUnknown{}}}}, dropping: change.DropFailed{Err: errors.New("cannot lock ref")}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Merged with refs that git cannot delete then returns 2 with the error", topLevel: func() (string, error) { return "/repo", nil }, readSettings: func(string) change.SettingsReading { return change.NoFile{} }, args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, approval: change.Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, stdin: ``, approvedOnTrunk: func(branch string, _ change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
			return change.Settled{State: map[string]change.State{"add-greeting": change.Merged{By: approval.By}}[branch]}, change.AttemptsRead{}, nil
		}, statistics: change.Counted{Entries: 11}, statistic: []change.LedgerRead{change.Present{Content: []byte(`{"change":"merged-1","creation":"1","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-2","creation":"2","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-3","creation":"3","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":3,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-4","creation":"4","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":4,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-5","creation":"5","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-6","creation":"6","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":6,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-7","creation":"7","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":7,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-8","creation":"8","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":8,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-9","creation":"9","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":9,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"merged-10","creation":"10","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":10,"lead-time":0}`)}, change.Present{Content: []byte(`{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":1,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":5,"lead-time":0}`)}}, recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New("the change is merged, but git cannot delete the refs that keep its trees; a later aoni next deletes what is left: cannot lock ref"), wantLedger: nil, dropping: change.DropFailed{Err: errors.New("cannot lock ref")}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with next in Abandoned with refs that git cannot delete then returns 2 with the error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 2, wantStdout: "", wantErr: errors.New("the change is abandoned, but git cannot delete the refs that keep its trees; a later aoni next deletes what is left: cannot lock ref"), wantLedger: nil, dropping: change.DropFailed{Err: errors.New("cannot lock ref")}, wantDropped: []string{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}},
		{name: "when Run with agree in Abandoned then returns 1 naming Abandoned recording nothing", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"scope": "s", "done_when": ["d"], "approach": "a", "commit_plan": ["c"], "why": "y", "why_not": "n"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is abandoned and in Abandoned; aoni agree leaves Scoping only"), wantLedger: nil},
		{name: "when Run with ask in Abandoned then returns 1 naming Abandoned recording nothing", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"decision": "d", "alternatives": "a", "tradeoffs": "t"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is abandoned and in Abandoned; aoni ask leaves Scoping and Editing only"), wantLedger: nil},
		{name: "when Run with answer in Abandoned then returns 1 naming Abandoned recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "a", "choice": "abandon"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is abandoned and in Abandoned; no question is open; aoni answer leaves Asking, Stuck and HumanReview only"), wantLedger: nil},
		{name: "when Run with guard task in Abandoned then returns 1 naming Abandoned recording nothing", args: []string{"guard", "task"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: ``, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is abandoned and in Abandoned; aoni guard task leaves Editing only"), wantLedger: nil},
		{name: "when Run with review in Abandoned then returns 1 naming Abandoned recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"findings": []}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is abandoned and in Abandoned; aoni review leaves AgentReview only"), wantLedger: nil},
		{name: "when Run with review --resolve in Abandoned then returns 1 naming Abandoned recording nothing", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: ``, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is abandoned and in Abandoned; aoni review --resolve settles findings in AgentReview only"), wantLedger: nil},
		{name: "when Run with approve in Abandoned then returns 1 naming Abandoned recording nothing", args: []string{"approve"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: ``, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, stop: change.Present{Content: []byte{}}, rounds: change.Counted{}, reviewed: change.Counted{}, approval: change.Absent{}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the change is abandoned and in Abandoned; aoni approve leaves HumanReview only"), wantLedger: nil},
		{name: "when Run with answer in HumanReview choosing to abandon then returns 0 recording the abandon as the next direction", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "drop it", "choice": "abandon"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.NextDirection(0), change.Direction{Answer: change.Answer{Answer: "drop it"}, Choice: change.Abandon{}}}}},
		{name: "when Run with answer in HumanReview commenting on lines with a thread opened before then returns 0 recording the comment as the next thread", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "b", "at": {"file": "g", "side": "old", "start": 2, "end": 3}}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(0), change.ThreadID(2), change.Comment{Answer: "b", At: change.Position{File: "g", Side: change.OldSide{}, Start: 2, End: 3}}}}},
		{name: "when Run with answer in HumanReview answering in an open thread then returns 0 recording the answer after its entries", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "b", "thread": 1}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"ask","grounds":"g"}`)}}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(0), change.ThreadID(1), change.EntryIndex(1), change.ThreadAnswer{Answer: "b", Classification: change.Classification{Severity: change.Unread{}, ShiftRight: change.Unmarked{}}}}}},
		{name: "when Run with review --reply in HumanReview with an open thread then returns 0 recording the reply after its entries", args: []string{"review", "--reply", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"stance": "agree", "grounds": "g"}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"ask","grounds":"g"}`)}}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(0), change.ThreadID(1), change.EntryIndex(1), change.Reply{Stance: change.Agree{}, Grounds: "g", Classification: change.Classification{Severity: change.Unread{}, ShiftRight: change.Unmarked{}}}}}},
		{name: "when Run with review --reply in HumanReview with a reply that is not valid then returns 1 recording nothing", args: []string{"review", "--reply", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"stance": "understood", "grounds": "g"}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"ask","grounds":"g"}`)}}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 1, wantErr: errors.New(`stance "understood" is none of "agree", "push-back" and "ask"`), wantLedger: nil},
		{name: "when Run with review --reply in HumanReview with a thread never opened then returns 1 recording nothing", args: []string{"review", "--reply", "2"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"stance": "agree", "grounds": "g"}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"ask","grounds":"g"}`)}}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the thread 2 was never opened: this round of HumanReview holds 1 threads"), wantLedger: nil},
		{name: "when Run with review --reply in HumanReview preempted by another entry of the thread then returns 1", args: []string{"review", "--reply", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"stance": "agree", "grounds": "g"}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"ask","grounds":"g"}`)}}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni answer or aoni review --reply recorded an entry of the thread 1 first; run aoni next to see the thread as it stands"), wantLedger: nil},
		{name: "when Run with review --reply in HumanReview whose reply cannot be recorded then returns 2 with the error", args: []string{"review", "--reply", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"stance": "agree", "grounds": "g"}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"ask","grounds":"g"}`)}}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.RecordFailed{Err: errors.New("disk full")}, want: 2, wantErr: errors.New("cannot record the reply: disk full"), wantLedger: nil},
		{name: "when Run with review --reply in HumanReview with no outcome of the recording then returns 2", args: []string{"review", "--reply", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"stance": "agree", "grounds": "g"}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"stance":"ask","grounds":"g"}`)}}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: nil, want: 2, wantErr: errors.New("the reply was not recorded: <nil>"), wantLedger: nil},
		{name: "when Run with answer in HumanReview resolving an open thread then returns 0 recording the resolution as its next entry", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "b", "thread": 1, "choice": "resolve"}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 0, wantLedger: map[[3]string]any{{"/repo/.git", "add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}: []any{change.ReviewIndex(0), change.ThreadID(1), change.EntryIndex(0), change.Resolve{Answer: "b", Classification: change.Classification{Severity: change.Unread{}, ShiftRight: change.Unmarked{}}}}}},
		{name: "when Run with answer in HumanReview answering in a thread never opened then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "b", "thread": 2}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the thread 2 was never opened: this round of HumanReview holds 1 threads"), wantLedger: nil},
		{name: "when Run with answer in HumanReview resolving a resolved thread then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "b", "thread": 1, "choice": "resolve"}`, threads: map[change.ReviewIndex]change.Count{0: change.Counted{Entries: 1}}, thread: map[change.ReviewIndex]map[change.ThreadID]change.LedgerRead{0: {1: change.Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[change.ReviewIndex]map[change.ThreadID][]change.LedgerRead{0: {1: {change.Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 1, wantErr: errors.New("the thread 1 is resolved and takes no more entries; open a new thread instead"), wantLedger: nil},
		{name: "when Run with answer in HumanReview choosing to rescope then returns 1 naming HumanReview recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "narrow it", "choice": "rescope"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Recorded{}, want: 1, wantErr: errors.New(`choice "rescope" is not "abandon"`), wantLedger: nil},
		{name: "when Run with answer in HumanReview whose abandon another aoni answer recorded first then returns 1 recording nothing", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, stdin: `{"answer": "drop it", "choice": "abandon"}`, legacyDone: change.Undeclared{}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, approval: change.Absent{}, findings: []change.LedgerRead{change.Present{Content: []byte(`{"findings":[]}`)}}, resolved: []change.Count{change.Counted{}}, recording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni answer recorded its answer first; that answer stays in the ledger"), wantLedger: nil},
		{name: "when Run with approve followed by more arguments then returns 2 with the usage", args: []string{"approve", "now"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")},
		{name: "when Run with no command then returns 2 with the usage", args: []string{}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")},
		{name: "when Run with an unknown command then returns 2 with the usage", args: []string{"status"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")},
		{name: "when Run with next followed by more arguments then returns 2 with the usage", args: []string{"next", "now"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next [--wait [--timeout <duration>]]: aoni next takes no arguments")},
		{name: "when Run with help followed by more arguments then returns 2 with the usage", args: []string{"help", "next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")},
		{name: "when Run with an undefined flag then returns 2 with the flag's error", args: []string{"-x", "next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, want: 2, wantErr: errors.New("flag provided but not defined: -x")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			recorded := map[[3]string]any{}
			held, unheld := false, false
			open := func(dir string, branch string, creation change.Known) ledger.Ledger {
				return ledger.Ledger{
					Name: creation.Entry,
					Threads: func(index change.ReviewIndex) change.Count {
						unheld = unheld || !held
						return cmp.Or(tt.threads[index], change.Count(change.Counted{}))
					},
					Thread: func(index change.ReviewIndex, id change.ThreadID) change.LedgerRead {
						unheld = unheld || !held
						return tt.thread[index][id]
					},
					Entries: func(index change.ReviewIndex, id change.ThreadID) change.Count {
						unheld = unheld || !held
						return change.Counted{Entries: len(tt.said[index][id])}
					},
					Entry: func(index change.ReviewIndex, id change.ThreadID, at change.EntryIndex) change.LedgerRead {
						unheld = unheld || !held
						return tt.said[index][id][at]
					},
					Filed: func(index change.ReviewIndex, id change.ThreadID) change.LedgerRead {
						unheld = unheld || !held
						if read, found := tt.filed[index][id]; found {
							return read
						}
						return change.Absent{}
					},
					File: func(review change.ReviewIndex, id change.ThreadID) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{review, id}
						}
						return tt.recording
					},
					Hold: func() change.Holding {
						held = true
						return change.Held{Release: func() error {
							held = false
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						unheld = unheld || !held
						return tt.read(dir, branch, creation)
					},
					LegacyDone: func() change.Declaration {
						unheld = unheld || !held
						return tt.legacyDone
					},
					Asked: func() change.Count {
						unheld = unheld || !held
						return tt.asked
					},
					Answered: func() change.Count {
						unheld = unheld || !held
						return tt.answered
					},
					AskedQuestion: func(change.OpenQuestion) change.LedgerRead {
						unheld = unheld || !held
						return tt.question
					},
					Stopped: func() change.Count {
						unheld = unheld || !held
						return change.Counted{Entries: tt.stopped}
					},
					Directed: func() change.Count {
						unheld = unheld || !held
						return change.Counted{Entries: tt.directed}
					},
					Direction: func(change.NextDirection) change.LedgerRead {
						unheld = unheld || !held
						return tt.direction
					},
					Rescoped: func(change.NextDirection) change.LedgerRead {
						unheld = unheld || !held
						return tt.rescoped
					},
					Stops: func(change.NextDirection) change.LedgerRead {
						unheld = unheld || !held
						return tt.stop
					},
					Rounds: func() change.Count {
						unheld = unheld || !held
						return tt.rounds
					},
					Reviewed: func() change.Count {
						unheld = unheld || !held
						return tt.reviewed
					},
					Findings: func(index change.ReviewIndex) change.LedgerRead {
						unheld = unheld || !held
						return tt.findings[index]
					},
					Resolved: func(index change.ReviewIndex) change.Count {
						unheld = unheld || !held
						return tt.resolved[index]
					},
					Settled: func(index change.ReviewIndex, at change.ResolutionIndex) change.LedgerRead {
						unheld = unheld || !held
						return tt.settled[index][at]
					},
					Disputed: func(index change.ReviewIndex, id change.FindingID) change.LedgerRead {
						unheld = unheld || !held
						return cmp.Or(tt.disputed[index][id], change.LedgerRead(change.Absent{}))
					},
					LegacyApproval: func() change.LedgerRead {
						unheld = unheld || !held
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						unheld = unheld || !held
						return tt.approval
					},
					Record: func(decisions change.Decisions) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = decisions
						}
						return tt.recording
					},
					Ask: func(next change.NextQuestion, question change.Question) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{next, question}
						}
						return tt.recording
					},
					Answer: func(open change.OpenQuestion, answer change.Answer) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{open, answer}
						}
						return tt.recording
					},
					Direct: func(next change.NextDirection, direction change.Direction) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{next, direction}
						}
						return tt.recording
					},
					Rescope: func(direction change.NextDirection, decisions change.Decisions) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{direction, decisions}
						}
						return tt.recording
					},
					Review: func(index change.ReviewIndex, review change.ReviewRecord) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{index, review}
						}
						return tt.recording
					},
					Resolve: func(review change.ReviewIndex, index change.ResolutionIndex, resolution change.Resolution) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{review, index, resolution}
						}
						return tt.recording
					},
					Dispute: func(review change.ReviewIndex, id change.FindingID, dispute change.Dispute) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{review, id, dispute}
						}
						return tt.recording
					},
					Comment: func(review change.ReviewIndex, id change.ThreadID, comment change.Comment) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{review, id, comment}
						}
						return tt.recording
					},
					Add: func(review change.ReviewIndex, id change.ThreadID, at change.EntryIndex, turn change.Turn) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = []any{review, id, at, turn}
						}
						return tt.recording
					},
					Declare: func(round change.Round) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = round
						}
						return tt.recording
					},
					Approve: func(review change.ReviewIndex, approval change.Approval) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, creation.Entry}] = map[change.ReviewIndex]change.Approval{review: approval}
						}
						return tt.recording
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						unheld = unheld || !held
						return change.Counted{}
					},
					Statistics: func() change.Count {
						unheld = unheld || !held
						return tt.statistics
					},
					Statistic: func(index change.StatisticIndex) change.LedgerRead {
						unheld = unheld || !held
						return tt.statistic[index]
					},
					Spent: func() ([][]byte, error) {
						return tt.spent, tt.spentErr
					},
					Measure: func(index change.StatisticIndex, record change.Records) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							merged, err := change.ParseStatistic(record)
							if err != nil {
								t.Fatal(err)
							}
							recorded[[3]string{dir, branch, fmt.Sprint(index)}] = merged
						}
						return tt.recording
					},
					ReviewWorkflow: func(index change.StatisticIndex, review change.WorkflowReview) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, fmt.Sprint(index)}] = review
						}
						return tt.recording
					},
					DirectProcess: func(index change.StatisticIndex, direction change.HumanDirection) change.Recording {
						unheld = unheld || !held
						if _, ok := tt.recording.(change.Recorded); ok {
							recorded[[3]string{dir, branch, fmt.Sprint(index)}] = direction
						}
						return tt.recording
					},
				}
			}

			changedLines := func(created change.Known) (string, error) {
				unheld = unheld || !held
				return tt.numstat(created)
			}

			workingTree := func() (string, error) {
				unheld = unheld || !held
				return tt.workingTree()
			}

			headTree := func() (string, error) {
				unheld = unheld || !held
				return tt.headTree()
			}

			changed := func(created change.Known, tree change.Tree) (string, error) {
				unheld = unheld || !held
				return tt.changed(created, tree)
			}

			approvedOnTrunk := func(branch string, created change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
				unheld = unheld || !held
				return tt.approvedOnTrunk(branch, created, approval)
			}

			alreadyOnTrunk := func(branch string, created change.Known, pr change.PR) (change.Decision, error) {
				unheld = unheld || !held
				return tt.alreadyOnTrunk(branch, created, pr)
			}

			var merged []any
			mergePullRequest := func(pullRequest change.PullRequestNumber, method change.MergeMethod) error {
				unheld = unheld || !held
				merged = append(merged, pullRequest, method)
				return nil
			}

			recordOnce := func(string, change.ChangeName, change.Seen) (change.Telling, error) {
				unheld = unheld || !held
				return change.AlreadyTold{}, nil
			}
			recordHappening := func(string, change.ChangeName, change.Happening, ...change.Happening) error {
				unheld = unheld || !held
				return nil
			}

			now := func() time.Time {
				return tt.now
			}

			var slept []time.Duration
			sleep := func(interval time.Duration) {
				slept = append(slept, interval)
			}

			random := func() float64 {
				return tt.random
			}

			subjects := func(change.Known) (string, error) {
				unheld = unheld || !held
				return tt.subjects, tt.subjectsErr
			}

			writtenByChange := func(_ change.Known, places change.Placement) (change.Locating, error) {
				unheld = unheld || !held
				placed, _ := places.(change.Placed)
				return change.Locating{Saw: tt.saw, Outside: tt.written.Judge(placed)}, tt.writtenErr
			}

			var kept []any
			keep := func(branch string, name string, keeping change.Keeping) error {
				kept = append(kept, branch, name, keeping)
				return tt.keepErr
			}

			var dropped []string
			drop := func(branch string, name string) change.Dropping {
				dropped = append(dropped, branch, name)
				return tt.dropping
			}

			var buffer bytes.Buffer
			stderr := cmp.Or[io.Writer](tt.stderr, &buffer)

			readProcess := func(root string) change.ProcessFiles {
				unheld = unheld || !held && tt.head != nil
				files := change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
				if tt.readPolicies != nil {
					files.Policies = tt.readPolicies(root)
				}
				if tt.readChecks != nil {
					files.Checks = tt.readChecks(root)
				}
				if tt.readRules != nil {
					files.Rules = tt.readRules(root)
				}
				if tt.readSettings != nil {
					files.Settings = tt.readSettings(root)
				}
				return files
			}
			topLevel := func() (string, error) {
				return tt.name, nil
			}
			if tt.topLevel != nil {
				topLevel = tt.topLevel
			}

			got, err := Run(tt.args, tt.head, tt.commonDir, tt.creation, topLevel, workingTree, headTree, approvedOnTrunk, alreadyOnTrunk, mergePullRequest, readProcess, open, changed, changedLines, subjects, writtenByChange, nil, nil, tt.runCostCheck, recordHappening, recordOnce, nil, nil, nil, func(time.Duration) (context.Context, context.CancelFunc) { return context.WithCancel(t.Context()) }, func(context.Context, change.RemoteHeads) ([]change.RemoteSharing, error) { return nil, nil }, nil, nil, nil, nil, nil, nil, nil, tt.treeOf, keep, drop, now, sleep, random, tt.lookupEnv, nil, nil, nil, nil, strings.NewReader(tt.stdin), &stdout, stderr)

			if got != tt.want || stdout.String() != tt.wantStdout || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || !reflect.DeepEqual(maps.Collect(maps.All(recorded)), maps.Collect(maps.All(tt.wantLedger))) || !reflect.DeepEqual(kept, tt.wantKept) || !reflect.DeepEqual(dropped, tt.wantDropped) || buffer.String() != tt.wantStderr || !reflect.DeepEqual(slept, tt.wantSlept) || !reflect.DeepEqual(merged, tt.wantMerged) || held || unheld {
				t.Errorf("got %d, %q, %v, %v, kept %v, dropped %v, merged %v, stderr %q, held after the run %v, touched while not held %v, want %d, %q, %v, %v, kept %v, dropped %v, merged %v, stderr %q, released, touched only while held", got, stdout.String(), err, recorded, kept, dropped, merged, buffer.String(), held, unheld, tt.want, tt.wantStdout, tt.wantErr, tt.wantLedger, tt.wantKept, tt.wantDropped, tt.wantMerged, tt.wantStderr)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	commands := []string{"aoni next", "aoni agree", "aoni ask", "aoni answer", "aoni guard task", "aoni guard edit", "aoni hook task", "aoni hook edit", "aoni review", "aoni approve", "aoni policies", "aoni telemetry", "aoni telemetry sync", "aoni telemetry archive", "aoni init", "aoni version", "aoni help"}
	tests := []struct {
		name        string
		args        []string
		want        int
		wantUnnamed []string
		wantStderr  string
	}{
		{name: "when Run with help then returns 0 naming every command on stdout", args: []string{"help"}, want: 0, wantUnnamed: []string{}, wantStderr: ""},
		{name: "when Run with -h then returns 0 naming every command on stdout", args: []string{"-h"}, want: 0, wantUnnamed: []string{}, wantStderr: ""},
		{name: "when Run with --help then returns 0 naming every command on stdout", args: []string{"--help"}, want: 0, wantUnnamed: []string{}, wantStderr: ""},
		{name: "when Run with -h before a command then returns 0 naming every command on stdout", args: []string{"-h", "next"}, want: 0, wantUnnamed: []string{}, wantStderr: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			got, err := Run(tt.args, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), &stdout, &stderr)

			unnamed := []string{}
			for _, command := range commands {
				if !strings.Contains(stdout.String(), command) {
					unnamed = append(unnamed, command)
				}
			}
			if got != tt.want || err != nil || !reflect.DeepEqual(unnamed, tt.wantUnnamed) || stderr.String() != tt.wantStderr {
				t.Errorf("got %d, %v, unnamed %q, stderr %q, want %d, <nil>, unnamed %q, stderr %q", got, err, unnamed, stderr.String(), tt.want, tt.wantUnnamed, tt.wantStderr)
			}
		})
	}
}

func TestRunVersion(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		want       int
		wantStdout string
		wantErr    error
		wantStderr string
	}{
		{name: "when Run with version then returns 0 with the version on stdout", args: []string{"version"}, want: 0, wantStdout: "dev\n", wantErr: nil, wantStderr: ""},
		{name: "when Run with -v then returns 0 with the version on stdout", args: []string{"-v"}, want: 0, wantStdout: "dev\n", wantErr: nil, wantStderr: ""},
		{name: "when Run with --version then returns 0 with the version on stdout", args: []string{"--version"}, want: 0, wantStdout: "dev\n", wantErr: nil, wantStderr: ""},
		{name: "when Run with -v before a command then returns 2 with the usage", args: []string{"-v", "policies"}, want: 2, wantStdout: "", wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help"), wantStderr: ""},
		{name: "when Run with version followed by more arguments then returns 2 with the usage", args: []string{"version", "next"}, want: 2, wantStdout: "", wantErr: errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help"), wantStderr: ""},
		{name: "when Run with --version given a value then returns 2 with the flag error", args: []string{"--version=false"}, want: 2, wantStdout: "", wantErr: errors.New("invalid boolean value \"false\" for -version: -version takes no value"), wantStderr: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			got, err := Run(tt.args, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), &stdout, &stderr)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr {
				t.Errorf("got %d, %q, %v, stderr %q, want %d, %q, %v, stderr %q", got, stdout.String(), err, stderr.String(), tt.want, tt.wantStdout, tt.wantErr, tt.wantStderr)
			}
		})
	}
}

func TestRunInit(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		stdin        string
		topLevel     func() (string, error)
		readPolicies func(string) change.DirectoryReading
		writeSetting func(string, change.Setting) change.SettingWriting
		want         int
		wantStdout   string
		wantErr      string
		wantRoots    []string
		wantStderr   string
	}{
		{name: "when Run with init and no input then returns 0 reporting every recommended policy written at the root", args: []string{"init"}, stdin: "", topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading { return change.DirectoryListed{} }, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingWritten{Path: path}
		}, want: 0, wantStdout: `{"written":["p/assertions","p/comments","p/dead-code","p/errors","p/functions","p/overfitting","p/pull-requests","p/reuse","p/scope","p/tests"],"kept":[]}` + "\n", wantErr: `<nil>`, wantRoots: []string{"/repo"}, wantStderr: ""},
		{name: "when Run with init and a policy that exists then returns 0 reporting it kept and the others written", args: []string{"init"}, stdin: "", topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "functions", Reading: change.FileContent("text = 'Written by hand.'\n")}}
		}, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			if path == "p/functions" {
				return change.SettingKept{Path: path}
			}
			return change.SettingWritten{Path: path}
		}, want: 0, wantStdout: `{"written":["p/assertions","p/comments","p/dead-code","p/errors","p/overfitting","p/pull-requests","p/reuse","p/scope","p/tests"],"kept":["p/functions"]}` + "\n", wantErr: `<nil>`, wantRoots: []string{"/repo"}, wantStderr: ""},
		{name: "when Run with init and the check of a recommended rule then returns 0 reporting the policies, the rule and its check written", args: []string{"init"}, stdin: `{"checks": {"lint": {"command": "make lint"}}}`, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading { return change.DirectoryListed{} }, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingWritten{Path: path}
		}, want: 0, wantStdout: `{"written":["p/assertions","p/comments","p/dead-code","p/errors","p/functions","p/overfitting","p/pull-requests","p/reuse","p/scope","p/tests","r/lint","c/lint"],"kept":[]}` + "\n", wantErr: `<nil>`, wantRoots: []string{"/repo"}, wantStderr: ""},
		{name: "when Run with init and the check of a rule that exists then returns 0 reporting the rule kept and its check written", args: []string{"init"}, stdin: `{"checks": {"lint": {"command": "make lint"}}}`, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading { return change.DirectoryListed{} }, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			if path == "r/lint" {
				return change.SettingKept{Path: path}
			}
			return change.SettingWritten{Path: path}
		}, want: 0, wantStdout: `{"written":["p/assertions","p/comments","p/dead-code","p/errors","p/functions","p/overfitting","p/pull-requests","p/reuse","p/scope","p/tests","c/lint"],"kept":["r/lint"]}` + "\n", wantErr: `<nil>`, wantRoots: []string{"/repo"}, wantStderr: ""},
		{name: "when Run with init and a rule that is not recommended then returns 2 writing nothing with nothing on stdout", args: []string{"init"}, stdin: `{"checks": {"style": {"command": "make style"}}}`, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading { return change.DirectoryListed{} }, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingWritten{Path: path}
		}, want: 2, wantStdout: "", wantErr: `the input of init gives a check to "style", which is not a recommended rule: ["commit-message" "coverage" "lint" "small-tests"]`, wantRoots: []string{}, wantStderr: ""},
		{name: "when Run with init and input that is not JSON then returns 2 writing nothing with nothing on stdout", args: []string{"init"}, stdin: `not JSON`, topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading { return change.DirectoryListed{} }, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingWritten{Path: path}
		}, want: 2, wantStdout: "", wantErr: `the input of init is not one JSON object {"checks": {"<rule>": {"command", "size", "paths"}}, "views": [{"show", "in", "paths", "changed-lines", "when"}]}: invalid character 'o' in literal null (expecting 'u')`, wantRoots: []string{}, wantStderr: ""},
		{name: "when Run with init outside a git repository then returns 2 writing nothing with nothing on stdout", args: []string{"init"}, stdin: "", topLevel: func() (string, error) { return "", errors.New("not a git repository") }, readPolicies: func(string) change.DirectoryReading { return change.DirectoryListed{} }, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingWritten{Path: path}
		}, want: 2, wantStdout: "", wantErr: `cannot find the root of the repository to write .shampoo/ at: not a git repository`, wantRoots: []string{}, wantStderr: ""},
		{name: "when Run with init and a policy it cannot write then returns 2 naming its file with nothing on stdout", args: []string{"init"}, stdin: "", topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading { return change.DirectoryListed{} }, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingUnwritten{Path: path, Err: errors.New("permission denied")}
		}, want: 2, wantStdout: "", wantErr: `cannot write p/assertions: permission denied`, wantRoots: []string{"/repo"}, wantStderr: ""},
		{name: "when Run with init followed by an argument then returns 2 with the usage writing nothing", args: []string{"init", "now"}, stdin: "", topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading { return change.DirectoryListed{} }, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingWritten{Path: path}
		}, want: 2, wantStdout: "", wantErr: `usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help`, wantRoots: []string{}, wantStderr: ""},
		{name: "when Run with init and every policy kept with none marked for review then returns 0 reporting them kept with the notice of no policy marked on stderr", args: []string{"init"}, stdin: "", topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "functions", Reading: change.FileContent("text = 'f'\n")}, {Name: "tests", Reading: change.FileContent("review = false\ntext = 't'\n")}}
		}, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingKept{Path: path}
		}, want: 0, wantStdout: `{"written":[],"kept":["p/assertions","p/comments","p/dead-code","p/errors","p/functions","p/overfitting","p/pull-requests","p/reuse","p/scope","p/tests"]}` + "\n", wantErr: `<nil>`, wantRoots: []string{"/repo"}, wantStderr: "no policy under .shampoo/policies/ is marked for review, so AgentReview has no policy to review the change against; a policy is marked for review with review = true in its file under .shampoo/policies/\n"},
		{name: "when Run with init and every policy kept with one marked for review then returns 0 reporting them kept with nothing on stderr", args: []string{"init"}, stdin: "", topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "functions", Reading: change.FileContent("text = 'f'\n")}, {Name: "naming", Reading: change.FileContent("review = true\ntext = 'n'\n")}}
		}, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingKept{Path: path}
		}, want: 0, wantStdout: `{"written":[],"kept":["p/assertions","p/comments","p/dead-code","p/errors","p/functions","p/overfitting","p/pull-requests","p/reuse","p/scope","p/tests"]}` + "\n", wantErr: `<nil>`, wantRoots: []string{"/repo"}, wantStderr: ""},
		{name: "when Run with init and a policy that is not TOML then returns 2 naming its file writing nothing with nothing on stdout", args: []string{"init"}, stdin: "", topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "naming", Reading: change.FileContent("text = 'unclosed\n")}}
		}, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingWritten{Path: path}
		}, want: 2, wantStdout: "", wantErr: `.shampoo/policies/naming.toml is not TOML in the shape of a policy, with its text and its example strings and its review a boolean: toml: line 1 (last key "text"): strings cannot contain newlines`, wantRoots: []string{}, wantStderr: ""},
		{name: "when Run with init and policies it cannot read then returns 2 writing nothing with nothing on stdout", args: []string{"init"}, stdin: "", topLevel: func() (string, error) { return "/repo", nil }, readPolicies: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "tests", Reading: change.FileUnread{Err: errors.New("permission denied")}}}
		}, writeSetting: func(root string, setting change.Setting) change.SettingWriting {
			var path string
			switch s := setting.(type) {
			case change.RecommendedPolicy:
				path = "p/" + s.File().Name
			case change.RuleFile:
				path = "r/" + s.Name
			case change.CheckFile:
				path = "c/" + s.Name
			case change.ViewsSettings:
				path = "settings"
			}
			return change.SettingWritten{Path: path}
		}, want: 2, wantStdout: "", wantErr: `cannot read the policies: permission denied`, wantRoots: []string{}, wantStderr: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			roots := []string{}
			writeSetting := func(root string, setting change.Setting) change.SettingWriting {
				roots = append(roots, root)
				return tt.writeSetting(root, setting)
			}

			readProcess := func(root string) change.ProcessFiles {
				files := change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
				if tt.readPolicies != nil {
					files.Policies = tt.readPolicies(root)
				}
				return files
			}
			got, err := Run(tt.args, nil, nil, nil, tt.topLevel, nil, nil, nil, nil, nil, readProcess, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, writeSetting, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.stdin), &stdout, &stderr)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr || !reflect.DeepEqual(slices.Compact(roots), tt.wantRoots) {
				t.Errorf("got %d, %q, %v, roots %q, stderr %q, want %d, %q, %s, roots %q", got, stdout.String(), err, roots, stderr.String(), tt.want, tt.wantStdout, tt.wantErr, tt.wantRoots)
			}
		})
	}
}

func TestRunWithFailingStdio(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		head      func() (change.Branches, error)
		commonDir func() (string, error)
		creation  func(string) (change.Creation, error)
		read      func(string, string, change.Known) change.LedgerRead
		asked     change.Count
		answered  change.Count
		rounds    change.Count
		reviewed  change.Count
		findings  change.LedgerRead
		stdin     io.Reader
		stdout    io.Writer
		want      int
		wantErr   error
	}{
		{name: "when Run with next on a change branch and an invalid stdout then returns 2 with the write error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, stdin: strings.NewReader(""), stdout: (*os.File)(nil), asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, want: 2, wantErr: errors.New("cannot write the state: invalid argument")},
		{name: "when Run with agree on a change branch and an invalid stdin then returns 2 with the read error", args: []string{"agree"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, stdin: (*os.File)(nil), stdout: io.Discard, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, want: 2, wantErr: errors.New("cannot read the decisions: invalid argument")},
		{name: "when Run with ask on a change branch and an invalid stdin then returns 2 with the read error", args: []string{"ask"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, stdin: (*os.File)(nil), stdout: io.Discard, want: 2, wantErr: errors.New("cannot read the question: invalid argument")},
		{name: "when Run with review --reply in HumanReview and an invalid stdin then returns 2 with the read error", args: []string{"review", "--reply", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[]}`)}, stdin: (*os.File)(nil), stdout: io.Discard, want: 2, wantErr: errors.New("cannot read the reply: invalid argument")},
		{name: "when Run with review --dispute in Editing and an invalid stdin then returns 2 with the read error", args: []string{"review", "--dispute", "1"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, reviewed: change.Counted{Entries: 1}, findings: change.Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`)}, stdin: (*os.File)(nil), stdout: io.Discard, want: 2, wantErr: errors.New("cannot read the dispute: invalid argument")},
		{name: "when Run with answer on a change branch and an invalid stdin then returns 2 with the read error", args: []string{"answer"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, asked: change.Counted{Entries: 1}, answered: change.Counted{}, rounds: change.Counted{}, stdin: (*os.File)(nil), stdout: io.Discard, want: 2, wantErr: errors.New("cannot read the answer: invalid argument")},
		{name: "when Run with review on a change branch and an invalid stdin then returns 2 with the read error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
		}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{Entries: 1}, stdin: (*os.File)(nil), stdout: io.Discard, want: 2, wantErr: errors.New("cannot read the review: invalid argument")},
		{name: "when Run with next --wait and an invalid stdout then returns 2 with the write error", args: []string{"next", "--wait"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Absent{}
		}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, stdin: strings.NewReader(""), stdout: (*os.File)(nil), want: 2, wantErr: errors.New("cannot write the state: invalid argument")},
		{name: "when Run with next --wait and decisions that cannot be read then returns 2 with the read error", args: []string{"next", "--wait"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: func(string, string, change.Known) change.LedgerRead {
			return change.Unreadable{Err: errors.New("permission denied")}
		}, asked: change.Counted{}, answered: change.Counted{}, rounds: change.Counted{}, stdin: strings.NewReader(""), stdout: io.Discard, want: 2, wantErr: errors.New("cannot read the ledger: permission denied")},
		{name: "when Run with help and an invalid stdout then returns 2 with the write error", args: []string{"help"}, stdin: strings.NewReader(""), stdout: (*os.File)(nil), want: 2, wantErr: errors.New("cannot write the help: invalid argument")},
		{name: "when Run with version and an invalid stdout then returns 2 with the write error", args: []string{"version"}, stdin: strings.NewReader(""), stdout: (*os.File)(nil), want: 2, wantErr: errors.New("cannot write the version: invalid argument")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			open := func(dir string, branch string, creation change.Known) ledger.Ledger {
				return ledger.Ledger{
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return tt.read(dir, branch, creation)
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked: func() change.Count {
						return tt.asked
					},
					Answered: func() change.Count {
						return tt.answered
					},
					Stopped: func() change.Count {
						return change.Counted{}
					},
					Directed: func() change.Count {
						return change.Counted{}
					},
					Rounds: func() change.Count {
						return tt.rounds
					},
					Reviewed: func() change.Count {
						return cmp.Or[change.Count](tt.reviewed, change.Counted{})
					},
					Findings: func(change.ReviewIndex) change.LedgerRead {
						return tt.findings
					},
					Resolved: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Disputed: func(change.ReviewIndex, change.FindingID) change.LedgerRead {
						return change.Absent{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					Record: func(change.Decisions) change.Recording {
						return change.Recorded{}
					},
					Ask: func(change.NextQuestion, change.Question) change.Recording {
						return change.Recorded{}
					},
					Answer: func(change.OpenQuestion, change.Answer) change.Recording {
						return change.Recorded{}
					},
				}
			}

			lookupEnv := func(string) (value string, set bool) {
				return value, set
			}

			topLevel := func() (string, error) {
				return tt.name, nil
			}
			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
			}

			got, err := Run(tt.args, tt.head, tt.commonDir, tt.creation, topLevel, nil, nil, nil, nil, nil, readProcess, open, nil, nil, nil, nil, nil, nil, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, func(time.Duration) (context.Context, context.CancelFunc) { return context.WithCancel(t.Context()) }, func(context.Context, change.RemoteHeads) ([]change.RemoteSharing, error) { return nil, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, time.Now, nil, rand.Float64, lookupEnv, nil, nil, nil, nil, tt.stdin, tt.stdout, io.Discard)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %d, %v, want %d, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestRunSetupWithFailingStdio(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		root        string
		policies    change.DirectoryListed
		stdin       io.Reader
		stdout      io.Writer
		stderr      io.Writer
		want        int
		wantErr     string
		wantSettled bool
	}{
		{name: "when Run with policies and an invalid stdout then returns 2 with the write error", args: []string{"policies"}, root: "/repo", stdin: strings.NewReader(""), stdout: (*os.File)(nil), stderr: io.Discard, want: 2, wantErr: "cannot write the policies: invalid argument", wantSettled: false},
		{name: "when Run with init and an invalid stdin then returns 2 with the read error writing no setting", args: []string{"init"}, root: "/repo", stdin: (*os.File)(nil), stdout: io.Discard, stderr: io.Discard, want: 2, wantErr: "cannot read the input of init: invalid argument", wantSettled: false},
		{name: "when Run with init and an invalid stdout then returns 2 with the write error after the settings", args: []string{"init"}, root: "/repo", stdin: strings.NewReader(""), stdout: (*os.File)(nil), stderr: io.Discard, want: 2, wantErr: "cannot write the report of init: invalid argument", wantSettled: true},
		{name: "when Run with init and an invalid stderr for the notice of no policy marked for review then returns 2 with the write error after the settings", args: []string{"init"}, root: "/repo", policies: change.DirectoryListed{{Name: "naming", Reading: change.FileContent("text = \"Name things.\"\n")}}, stdin: strings.NewReader(""), stdout: io.Discard, stderr: (*os.File)(nil), want: 2, wantErr: "cannot write the notice of no policy marked for review: invalid argument", wantSettled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			topLevel := func() (string, error) {
				return tt.root, nil
			}
			settled := false
			writeSetting := func(root string, _ change.Setting) change.SettingWriting {
				settled = root == tt.root
				return change.SettingKept{Path: root}
			}

			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: tt.policies}
			}
			got, err := Run(tt.args, nil, nil, nil, topLevel, nil, nil, nil, nil, nil, readProcess, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, writeSetting, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, tt.stdin, tt.stdout, tt.stderr)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || settled != tt.wantSettled {
				t.Errorf("got %d, %v, settings written %v, want %d, %s, settings written %v", got, err, settled, tt.want, tt.wantErr, tt.wantSettled)
			}
		})
	}
}

func TestRunGuardTaskLeavingNoDeclaration(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		of            change.ChangeName
		decisions     string
		tree          string
		diff          string
		checks        change.DirectoryListed
		rules         change.DirectoryListed
		exited        change.Exited
		settings      string
		failures      change.Count
		ruleRecording change.Recording
		stderr        io.Writer
		want          int
		wantErr       string
		wantRecorded  []any
	}{
		{name: "when Run with guard task and a rule at its budget that stderr cannot take then returns 2 with the write error declaring nothing", args: []string{"guard", "task"}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, rules: change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 3 = \"budget\", other = \"workflow-failure\" } }\nbudget = { violations = 1, runs = 20 }\n")}}, exited: change.Exited{Code: 3}, failures: change.Counted{}, ruleRecording: change.Recorded{}, stderr: (*os.File)(nil), want: 2, wantErr: "cannot report the budget of a rule: invalid argument", wantRecorded: []any{change.TransitionRun{Transition: "task", Rules: change.RuleRun{"coverage": change.RuleViolated{}}}}},
		{name: "when Run with guard task and a check at the budget of its time that stderr cannot take then returns 2 with the write error declaring nothing", args: []string{"guard", "task"}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\nsize = \"small\"\n")}}, exited: change.Exited{Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.budget = { violations = 1, runs = 20 }\n", failures: change.Counted{}, ruleRecording: change.Recorded{}, stderr: (*os.File)(nil), want: 2, wantErr: "cannot report the budget of a time budget: invalid argument", wantRecorded: []any{change.Overruns{"lint": true}}},
		{name: "when Run with guard task and a failing check and failed runs that cannot be counted then returns 2 with the failure of the check and the error", args: []string{"guard", "task"}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, exited: change.Exited{Code: 1, Output: []byte("found TODO")}, failures: change.Uncountable{Err: errors.New("permission denied")}, ruleRecording: change.Recorded{}, stderr: io.Discard, want: 2, wantErr: "the check \"lint\" failed:\nfound TODO\nwarning: no rule is set for the check \"lint\"\ncannot count the failed runs in the ledger: permission denied"},
		{name: "when Run with guard task and a failing check and a rule run that cannot be recorded then returns 2 with the failure of the check and the error charging no failed run", args: []string{"guard", "task"}, of: change.ChangeName{Branch: "add-greeting", ID: "c0"}, decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", diff: "main.go\x00", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"lint\"\n")}}, rules: change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, exited: change.Exited{Code: 1, Output: []byte("found TODO")}, failures: change.Counted{}, ruleRecording: change.RecordFailed{Err: errors.New("disk full")}, stderr: io.Discard, want: 2, wantErr: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\ncannot record the violations and the workflow failures of the rules: disk full", wantRecorded: []any{change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			none := func() change.Count {
				return change.Counted{}
			}
			var recorded []any
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Name: tt.of.ID,
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return change.Present{Content: []byte(tt.decisions)}
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked:    none,
					Answered: none,
					Stopped:  none,
					Directed: none,
					Rounds:   none,
					Reviewed: none,
					RuleRuns: ledger.RuleRuns{
						Count: func(change.NextDirection) change.Count {
							return change.Counted{}
						},
						Record: func(_ change.NextDirection, _ change.RuleRunIndex, run change.TransitionRun) change.Recording {
							recorded = append(recorded, run)
							return tt.ruleRecording
						},
					},
					Timings: func(change.NextDirection) change.Count {
						return change.Counted{}
					},
					Time: func(_ change.NextDirection, _ change.TimingIndex, overruns change.Overruns) change.Recording {
						recorded = append(recorded, overruns)
						return change.Recorded{}
					},
					Declare: func(round change.Round) change.Recording {
						recorded = append(recorded, round)
						return change.Recorded{}
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						return tt.failures
					},
					Fail: func(_ change.Round, _ change.NextDirection, failure change.FailedRun) change.Recording {
						recorded = append(recorded, failure)
						return change.Recorded{}
					},
				}
			}
			head := func() (change.Branches, error) {
				return change.Branches{Current: tt.of.Branch}, nil
			}
			commonDir := func() (string, error) {
				return tt.name, nil
			}
			creation := func(string) (change.Creation, error) {
				return change.Known{}, nil
			}
			tree := func() (string, error) {
				return tt.tree, nil
			}
			changed := func(change.Known, change.Tree) (string, error) {
				return tt.diff, nil
			}
			runCheck := func(string, change.Command) (change.Exited, error) {
				return tt.exited, nil
			}
			recordHappening := func(string, change.ChangeName, change.Happening, ...change.Happening) error {
				return nil
			}

			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.FileContent(tt.settings), Rules: tt.rules, Checks: tt.checks, Policies: change.DirectoryListed{}}
			}
			got, err := Run(tt.args, head, commonDir, creation, commonDir, tree, nil, nil, nil, nil, readProcess, open, changed, nil, nil, nil, nil, runCheck, nil, recordHappening, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), io.Discard, tt.stderr)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr || !reflect.DeepEqual(recorded, tt.wantRecorded) {
				t.Errorf("got %d, %q, recorded %v, want %d, %q, recorded %v", got, fmt.Sprint(err), recorded, tt.want, tt.wantErr, tt.wantRecorded)
			}
		})
	}
}

func TestRunNextSharing(t *testing.T) {
	type sent struct {
		Remote  string
		Since   change.Instant
		Limit   time.Duration
		Printed string
		Held    bool
	}
	tests := []struct {
		name       string
		args       []string
		branches   []change.Branches
		entry      string
		decisions  string
		review     string
		approval   string
		tree       string
		numstat    string
		states     []change.State
		sharings   []change.RemoteSharing
		listErr    error
		failures   map[string]error
		stderr     io.Writer
		want       int
		wantErr    string
		wantStdout string
		wantStderr string
		wantSent   []sent
	}{
		{name: "when Run with next in PR and remotes that share then returns 0 sending to each once the state is printed with the ledger released", args: []string{"next"}, branches: []change.Branches{{Current: "add-greeting"}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", states: []change.State{change.PR{Approval: change.Approval{Tree: "4b82"}, Action: change.Wait{For: change.ChecksPending{First: "build"}}}}, sharings: []change.RemoteSharing{{Remote: "origin", Sharing: change.SharedSince(1)}, {Remote: "fork", Sharing: change.Unshared{}}, {Remote: "upstream", Sharing: change.SharedSince(2)}}, want: 0, wantErr: "<nil>", wantStdout: "{\"state\":\"PR\",\"approval\":\"4b82\",\"action\":\"wait\"}\n", wantSent: []sent{
			{Remote: "origin", Since: 1, Limit: 10 * time.Second, Printed: "{\"state\":\"PR\",\"approval\":\"4b82\",\"action\":\"wait\"}\n"}, {Remote: "upstream", Since: 2, Limit: 10 * time.Second, Printed: "{\"state\":\"PR\",\"approval\":\"4b82\",\"action\":\"wait\"}\n"},
		}},
		{name: "when Run with next in Abandoned and a remote that fails then returns 0 as without the failure telling it on stderr", args: []string{"next"}, branches: []change.Branches{{Current: "add-greeting"}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", states: []change.State{change.Abandoned{}}, sharings: []change.RemoteSharing{{Remote: "origin", Sharing: change.SharedSince(1)}}, failures: map[string]error{"origin": errors.New("no route")}, want: 0, wantErr: "<nil>", wantStdout: "{\"state\":\"Abandoned\"}\n", wantStderr: "cannot share the telemetry, which changes nothing else: the remote \"origin\": no route\n", wantSent: []sent{{Remote: "origin", Since: 1, Limit: 10 * time.Second, Printed: "{\"state\":\"Abandoned\"}\n"}}},
		{name: "when Run with next in Merged and a remote that shares then returns 0 sending to it", args: []string{"next"}, branches: []change.Branches{{Current: "add-greeting"}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", states: []change.State{change.Merged{By: change.ApprovedByHuman{}}}, sharings: []change.RemoteSharing{{Remote: "origin", Sharing: change.SharedSince(1)}}, want: 0, wantErr: "<nil>", wantStdout: "{\"state\":\"Merged\",\"action\":\"merged\"}\n", wantSent: []sent{{Remote: "origin", Since: 1, Limit: 10 * time.Second, Printed: "{\"state\":\"Merged\",\"action\":\"merged\"}\n"}}},
		{name: "when Run with next in Abandoned and settings that cannot be read then returns 0 as without the failure telling it on stderr", args: []string{"next"}, branches: []change.Branches{{Current: "add-greeting"}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", states: []change.State{change.Abandoned{}}, listErr: errors.New("exit status 128"), want: 0, wantErr: "<nil>", wantStdout: "{\"state\":\"Abandoned\"}\n", wantStderr: "cannot share the telemetry, which changes nothing else: cannot read share-since of the remotes: exit status 128\n"},
		{name: "when Run with next in Abandoned and settings that cannot be read with an invalid stderr then returns 2 with the write error", args: []string{"next"}, branches: []change.Branches{{Current: "add-greeting"}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", states: []change.State{change.Abandoned{}}, listErr: errors.New("exit status 128"), stderr: (*os.File)(nil), want: 2, wantErr: "cannot report that the telemetry was not shared: invalid argument", wantStdout: "{\"state\":\"Abandoned\"}\n"},
		{name: "when Run with next back in Editing and a remote that shares then returns 0 sending nothing", args: []string{"next"}, branches: []change.Branches{{Current: "add-greeting"}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", states: []change.State{change.Failing{Fault: change.ChecksFailed{First: change.Failure{Workflow: "build", URL: "u"}}}}, sharings: []change.RemoteSharing{{Remote: "origin", Sharing: change.SharedSince(1)}}, want: 0, wantErr: "<nil>", wantStdout: "{\"state\":\"Editing\",\"action\":\"fix-pr\",\"failures\":[{\"workflow\":\"build\",\"url\":\"u\"}],\"reviews\":[],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with next in Editing after the first review and a remote that shares then returns 0 sending nothing", args: []string{"next"}, branches: []change.Branches{{Current: "add-greeting"}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", states: []change.State{change.Failing{Fault: change.ChecksFailed{First: change.Failure{Workflow: "build", URL: "u"}}}}, sharings: []change.RemoteSharing{{Remote: "origin", Sharing: change.SharedSince(1)}}, want: 0, wantErr: "<nil>", wantStdout: "{\"state\":\"Editing\",\"findings\":[{\"at\":[{\"commit\":\"abcdef0\"}],\"evidence\":\"e\",\"fix\":\"f\",\"id\":1,\"policy\":\"p\",\"severity\":\"must\"}],\"decisions\":{\"scope\":\"s\",\"done_when\":[\"d\"],\"approach\":\"a\",\"commit_plan\":[\"c\"],\"skip_human_review\":false,\"answers\":[],\"directions\":[]}}\n"},
		{name: "when Run with next --wait in PR and a remote that shares then returns 0 sending once when the wait ends", args: []string{"next", "--wait"}, branches: []change.Branches{{Current: "add-greeting"}, {Current: "add-greeting"}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", states: []change.State{change.PR{Approval: change.Approval{Tree: "4b82"}, Action: change.Wait{For: change.ChecksPending{First: "build"}}}, change.Abandoned{}}, sharings: []change.RemoteSharing{{Remote: "origin", Sharing: change.SharedSince(1)}}, want: 0, wantErr: "<nil>", wantStdout: "{\"state\":\"Abandoned\"}\n", wantStderr: "waiting for the expected workflows that have not completed: build; checking again in 15s\n", wantSent: []sent{{Remote: "origin", Since: 1, Limit: 10 * time.Second, Printed: "{\"state\":\"Abandoned\"}\n"}}},
		{name: "when Run with next --wait in PR on a branch left during the wait then returns 1 sending nothing", args: []string{"next", "--wait"}, branches: []change.Branches{{Current: "add-greeting"}, {Current: "trunk", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[]}`, approval: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", states: []change.State{change.PR{Approval: change.Approval{Tree: "4b82"}, Action: change.Wait{For: change.ChecksPending{First: "build"}}}, change.Abandoned{}}, sharings: []change.RemoteSharing{{Remote: "origin", Sharing: change.SharedSince(1)}}, want: 1, wantErr: "the default branch \"trunk\" holds no change; switch to the branch of a change", wantStderr: "waiting for the expected workflows that have not completed: build; checking again in 15s\n"},
		{name: "when Run with next in PR with a broken approval then returns 2 sending nothing", args: []string{"next"}, branches: []change.Branches{{Current: "add-greeting"}}, entry: "0000 aoni <> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", decisions: `{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`, review: `{"findings":[]}`, approval: `{`, tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", sharings: []change.RemoteSharing{{Remote: "origin", Sharing: change.SharedSince(1)}}, want: 2, wantErr: "the ledger is broken: the approval is not one JSON object: unexpected end of JSON input"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := false
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Hold: func() change.Holding {
						held = true
						return change.Held{Release: func() error {
							held = false
							return nil
						}}
					},
					Read:       func() change.LedgerRead { return change.Present{Content: []byte(tt.decisions)} },
					LegacyDone: func() change.Declaration { return change.Undeclared{} },
					Asked:      func() change.Count { return change.Counted{} },
					Answered:   func() change.Count { return change.Counted{} },
					Stopped:    func() change.Count { return change.Counted{} },
					Directed:   func() change.Count { return change.Counted{} },
					Rounds:     func() change.Count { return change.Counted{Entries: len([]string{tt.review})} },
					Reviewed:   func() change.Count { return change.Counted{Entries: len([]string{tt.review})} },
					Findings:   func(change.ReviewIndex) change.LedgerRead { return change.Present{Content: []byte(tt.review)} },
					Resolved:   func(change.ReviewIndex) change.Count { return change.Counted{} },
					Disputed:   func(change.ReviewIndex, change.FindingID) change.LedgerRead { return change.Absent{} },
					Threads:    func(change.ReviewIndex) change.Count { return change.Counted{} },
					Failures:   func(change.Round, change.NextDirection) change.Count { return change.Counted{} },
					Statistics: func() change.Count { return change.Counted{} },
					Measure:    func(change.StatisticIndex, change.Records) change.Recording { return change.Recorded{} },
					Spent:      func() ([][]byte, error) { return nil, nil },
					Approval:   func(change.ReviewIndex) change.LedgerRead { return change.Present{Content: []byte(tt.approval)} },
				}
			}
			next, stop := iter.Pull(slices.Values(tt.states))
			defer stop()
			branches, leave := iter.Pull(slices.Values(tt.branches))
			defer leave()
			head := func() (change.Branches, error) {
				read, _ := branches()
				return read, nil
			}
			approvedOnTrunk := func(string, change.Known, change.Approval) (change.Decision, change.AttemptsRead, error) {
				state, _ := next()
				return change.Settled{State: state}, change.AttemptsRead{}, nil
			}
			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
			}
			var stdout, stderr bytes.Buffer
			var got []sent
			type limited struct{}
			network := func(limit time.Duration) (context.Context, context.CancelFunc) {
				return context.WithCancel(context.WithValue(t.Context(), limited{}, limit))
			}
			readSharings := func(context.Context, change.RemoteHeads) ([]change.RemoteSharing, error) {
				return tt.sharings, tt.listErr
			}
			send := func(ctx context.Context, _ string, remote string, since change.Instant, _ time.Time, _ func(change.Whose) ([]change.Event, error)) change.Delivering {
				limit, _ := ctx.Value(limited{}).(time.Duration)
				got = append(got, sent{Remote: remote, Since: since, Limit: limit, Printed: stdout.String(), Held: held})
				if err := errors.Join(ctx.Err(), tt.failures[remote]); err != nil {
					return change.DeliveryFailed{Err: err}
				}
				return change.Delivered{}
			}

			code, err := Run(tt.args, head, func() (string, error) { return tt.name, nil }, func(string) (change.Creation, error) { return change.Known{Entry: tt.entry}, nil }, func() (string, error) { return tt.name, nil }, nil, func() (string, error) { return tt.tree, nil }, approvedOnTrunk, nil, nil, readProcess, open, nil, func(change.Known) (string, error) { return tt.numstat, nil }, nil, nil, nil, nil, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, network, readSharings, send, nil, nil, nil, nil, nil, nil, nil, nil, func(string, string) change.Dropping { return change.Dropped{} }, time.Now, func(time.Duration) {}, func() float64 { return float64(len(tt.failures)) }, func(string) (value string, set bool) { return }, nil, nil, nil, nil, bytes.NewReader(nil), &stdout, cmp.Or[io.Writer](tt.stderr, &stderr))

			if code != tt.want || fmt.Sprint(err) != tt.wantErr || stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr || !slices.Equal(got, tt.wantSent) {
				t.Errorf("got %d, %v, %q, stderr %q, sending %+v, want %d, %s, %q, stderr %q, sending %+v", code, err, stdout.String(), stderr.String(), got, tt.want, tt.wantErr, tt.wantStdout, tt.wantStderr, tt.wantSent)
			}
		})
	}
}

func TestRunHoldingTheLedger(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		head       func() (change.Branches, error)
		commonDir  func() (string, error)
		creation   func(string) (change.Creation, error)
		read       change.LedgerRead
		hold       func() change.Holding
		wantStdout string
		want       int
		wantErr    error
	}{
		{name: "when Run with next on a change branch whose ledger cannot be held then returns 2 with the error reading nothing", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, hold: func() change.Holding {
			return change.Unheld{Err: errors.New("permission denied")}
		}, want: 2, wantErr: errors.New("cannot hold the ledger: permission denied")},
		{name: "when Run with next on a change branch whose ledger is not held then returns 2 reading nothing", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, hold: func() change.Holding {
			return nil
		}, want: 2, wantErr: errors.New("the ledger was not held: <nil>")},
		{name: "when Run with next on a change branch whose ledger cannot be released then returns 2 with the error", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Absent{}, hold: func() change.Holding {
			return change.Held{Release: func() error {
				return errors.New("bad file descriptor")
			}}
		}, wantStdout: "{\"state\":\"Scoping\"}\n", want: 2, wantErr: errors.New("cannot release the ledger: bad file descriptor")},
		{name: "when Run with next on a change branch whose broken ledger cannot be released then returns 2 with both errors", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Unreadable{Err: errors.New("permission denied")}, hold: func() change.Holding {
			return change.Held{Release: func() error {
				return errors.New("bad file descriptor")
			}}
		}, want: 2, wantErr: errors.New("cannot read the ledger: permission denied\ncannot release the ledger: bad file descriptor")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Hold: tt.hold,
					Read: func() change.LedgerRead {
						return tt.read
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked: func() change.Count {
						return change.Counted{}
					},
					Answered: func() change.Count {
						return change.Counted{}
					},
					Stopped: func() change.Count {
						return change.Counted{}
					},
					Directed: func() change.Count {
						return change.Counted{}
					},
					Rounds: func() change.Count {
						return change.Counted{}
					},
					Reviewed: func() change.Count {
						return change.Counted{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
				}
			}

			topLevel := func() (string, error) {
				return tt.name, nil
			}
			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
			}

			got, err := Run(tt.args, tt.head, tt.commonDir, tt.creation, topLevel, nil, nil, nil, nil, nil, readProcess, open, nil, nil, nil, nil, nil, nil, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), &stdout, io.Discard)

			if got != tt.want || stdout.String() != tt.wantStdout || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %d, %q, %v, want %d, %q, %v", got, stdout.String(), err, tt.want, tt.wantStdout, tt.wantErr)
			}
		})
	}
}

func TestRunGuardTaskChecks(t *testing.T) {
	tests := []struct {
		name          string
		head          func() (change.Branches, error)
		commonDir     func() (string, error)
		creation      func(string) (change.Creation, error)
		read          change.LedgerRead
		topLevel      func() (string, error)
		readChecks    func(string) change.DirectoryReading
		readRules     func(string) change.DirectoryReading
		workingTree   func() (string, error)
		changed       func(change.Known, change.Tree) (string, error)
		runCheck      func(string, change.Command) (change.Exited, error)
		settings      string
		settingsErr   error
		failures      int
		recording     change.Recording
		want          int
		wantErr       error
		wantRuns      []string
		wantDeclared  bool
		wantFailed    []any
		wantTimed     []any
		ruleRuns      []change.LedgerRead
		ruleRecording change.Recording
		exceptions    change.LedgerRead
		clearErr      error
		wantRuled     []any
		wantStopped   []any
		wantCleared   []string
		wantStderr    string
	}{
		{name: "when Run with guard task in Editing with every check passing then returns 0 declaring the work done after running each from the root", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"go test ./...\"\nsize = \"small\"\n")}}}[root]
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("ok\n")}, nil
		}, want: 0, wantErr: nil, wantRuns: []string{"/repo", "scripts/lint.sh", "/repo", "go test ./..."}, wantDeclared: true, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"test": false}}},
		{name: "when Run with guard task in Editing with the cost check among the checks no rule points to then returns 0 declaring the work done without running it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"go test ./...\"\nsize = \"small\"\n")}}}[root]
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("ok\n")}, nil
		}, settings: "[state-machine.workflow-review]\ncost-check = \"lint\"\n", want: 0, wantErr: nil, wantRuns: []string{"/repo", "go test ./..."}, wantDeclared: true, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"test": false}}},
		{name: "when Run with guard task in Editing with a failing check then returns 1 naming it with its output declaring nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 1, wantErr: errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\""), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}},
		{name: "when Run with guard task in Editing with a failing check within the budget of failed runs then returns 1 recording the failed run", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, settings: "[state-machine.harness-repair]\nmax-failed-attempts = 2\n", failures: 1, recording: change.Recorded{}, want: 1, wantErr: errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\""), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(1)}},
		{name: "when Run with guard task in Editing with a failing check beyond the budget of failed runs then returns 1 recording the change stopped", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, settings: "[state-machine.harness-repair]\nmax-failed-attempts = 2\n", failures: 2, recording: change.Recorded{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\""), errors.New("the failed runs of aoni guard task ran over their budget of 2; the change is in Stuck, for a human to direct through aoni answer")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, wantFailed: []any{change.NextDirection(0)}},
		{name: "when Run with guard task in Editing with a failing check whose failed run another aoni guard task recorded first then returns 1 naming both", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, failures: 0, recording: change.Preempted{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\""), errors.New("another aoni guard task recorded a failed run of this change first")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}},
		{name: "when Run with guard task in Editing with a failing check whose failed run cannot be recorded then returns 2 with the write error", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, failures: 0, recording: change.RecordFailed{Err: errors.New("permission denied")}, want: 2, wantErr: errors.Join(errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\""), errors.New("cannot record the failed run: permission denied")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}},
		{name: "when Run with guard task in Editing with a check no rule points to and settings that cannot be read then returns 2 running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, settingsErr: errors.New("permission denied"), recording: change.Recorded{}, want: 2, wantErr: errors.New("cannot read .shampoo/settings.toml: permission denied"), wantRuns: nil, wantDeclared: false, wantFailed: nil},
		{name: "when Run with guard task in Editing with a failing check and a negative budget in the settings then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, settings: "[state-machine.harness-repair]\nmax-failed-attempts = -1\n", recording: change.Recorded{}, want: 2, wantErr: errors.Join(errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\""), errors.New("[state-machine.harness-repair] max-failed-attempts -1 of .shampoo/settings.toml is negative")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, wantFailed: nil},
		{name: "when Run with guard task in Editing with a failing check among passing ones then returns 1 naming it after running every check", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\n")}, {Name: "vet", Reading: change.FileContent("command = \"scripts/vet.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/lint.sh": {Code: 0}, "scripts/test.sh": {Code: 1, Output: []byte("1 failed\n")}, "scripts/vet.sh": {Code: 0}}[command], nil
		}, want: 1, wantErr: errors.New("the check \"test\" failed:\n1 failed\n\nwarning: no rule is set for the check \"test\""), wantRuns: []string{"/repo", "scripts/lint.sh", "/repo", "scripts/test.sh", "/repo", "scripts/vet.sh"}, wantDeclared: false, recording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}},
		{name: "when Run with guard task in Editing with a misbehaving check then returns 2 naming it with its code and output declaring nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 127, Output: []byte("sh: 1: scripts/lint.sh: not found\n")}, nil
		}, want: 2, wantErr: errors.New("the check \"lint\" exited 127, which is neither 0 nor 1, so it misbehaved:\nsh: 1: scripts/lint.sh: not found\n\nwarning: no rule is set for the check \"lint\""), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}},
		{name: "when Run with guard task in Editing with a misbehaving check before a failing one then returns 2 naming both", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/lint.sh": {Code: 2, Output: []byte("usage\n")}, "scripts/test.sh": {Code: 1, Output: []byte("1 failed\n")}}[command], nil
		}, want: 2, wantErr: errors.New("the check \"lint\" exited 2, which is neither 0 nor 1, so it misbehaved:\nusage\n\nwarning: no rule is set for the check \"lint\"\nthe check \"test\" failed:\n1 failed\n\nwarning: no rule is set for the check \"test\""), wantRuns: []string{"/repo", "scripts/lint.sh", "/repo", "scripts/test.sh"}, wantDeclared: false, recording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}},
		{name: "when Run with guard task in Editing with a failing check before a misbehaving one then returns 2 naming both", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/lint.sh": {Code: 1, Output: []byte("found TODO\n")}, "scripts/test.sh": {Code: 3, Output: []byte("crashed\n")}}[command], nil
		}, want: 2, wantErr: errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\"\nthe check \"test\" exited 3, which is neither 0 nor 1, so it misbehaved:\ncrashed\n\nwarning: no rule is set for the check \"test\""), wantRuns: []string{"/repo", "scripts/lint.sh", "/repo", "scripts/test.sh"}, wantDeclared: false, recording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}},
		{name: "when Run with guard task in Editing with a malformed check configuration then returns 2 naming it running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("the configuration of the check \"test\" has no command, or an empty one"), wantRuns: nil, wantDeclared: false},
		{name: "when Run with guard task in Editing whose root cannot be found then returns 2 with git's error running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "", errors.New("exit status 128")
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("cannot find the root of the repository: exit status 128"), wantRuns: nil, wantDeclared: false, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: cannot find the root of the repository: exit status 128\n"},
		{name: "when Run with guard task in Editing whose check configuration cannot be read then returns 2 with the read error running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryUnlisted{Err: &fs.PathError{Op: "open", Path: "lint.toml", Err: fs.ErrPermission}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("cannot read the configuration of the checks: open lint.toml: permission denied"), wantRuns: nil, wantDeclared: false},
		{name: "when Run with guard task in Editing with a check whose shell cannot start then returns 2 naming it declaring nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{}, errors.New("exec: \"sh\": executable file not found in $PATH")
		}, want: 2, wantErr: errors.New("cannot run the check \"lint\": exec: \"sh\": executable file not found in $PATH"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false},
		{name: "when Run with guard task in Editing with a check exiting 1 that a rule judges not-applies then returns 0 declaring the work done", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("command = \"scripts/dependency-bump.sh\"\n")}}
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "dependency-updates", Reading: change.FileContent("check = \"dependency-bump\"\nhuman_review = \"never\"\njudge = { exit = { 0 = \"applies\", 1 = \"not-applies\", other = \"workflow-failure\" } }\n")}}}[root]
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("major bump\n")}, nil
		}, want: 0, wantErr: nil, wantRuns: []string{"/repo", "scripts/dependency-bump.sh"}, wantDeclared: true, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"dependency-updates": change.RulePassed{}}}}},
		{name: "when Run with guard task in Editing with a check exiting 2 that a rule judges workflow-failure then returns 2 naming the rule declaring nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("command = \"scripts/dependency-bump.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("check = \"dependency-bump\"\nhuman_review = \"never\"\njudge = { exit = { 0 = \"applies\", 1 = \"not-applies\", other = \"workflow-failure\" } }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 2, Output: []byte("usage\n")}, nil
		}, want: 2, wantErr: errors.New("the check \"dependency-bump\" exited 2, which the judge of the rule \"dependency-updates\" maps to workflow-failure, so it misbehaved:\nusage\n"), wantRuns: []string{"/repo", "scripts/dependency-bump.sh"}, wantDeclared: false, recording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"dependency-updates": change.RuleWorkflowFailed{}}}}},
		{name: "when Run with guard task in Editing with a malformed rule configuration then returns 2 naming it running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("command = \"scripts/dependency-bump.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("check = \"dependency-bump\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("")}, nil
		}, want: 2, wantErr: errors.New("the judge of the rule \"dependency-updates\" maps no other exit"), wantRuns: nil, wantDeclared: false},
		{name: "when Run with guard task in Editing whose rule configuration cannot be read then returns 2 with the read error running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("command = \"scripts/dependency-bump.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryUnlisted{Err: &fs.PathError{Op: "open", Path: "dependency-updates.toml", Err: fs.ErrPermission}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("")}, nil
		}, want: 2, wantErr: errors.New("cannot read the configuration of the rules: open dependency-updates.toml: permission denied"), wantRuns: nil, wantDeclared: false},
		{name: "when Run with guard task in Editing whose working tree cannot be hashed then returns 2 with git's error running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "", errors.New("exit status 128")
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("cannot compute the hash of the working tree: exit status 128"), wantRuns: nil, wantDeclared: false},
		{name: "when Run with guard task in Editing whose working tree hash is no object id then returns 2 running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("git gave no hash of the working tree: \"\" is not a hex object id of 40 or 64 digits"), wantRuns: nil, wantDeclared: false},
		{name: "when Run with guard task in Editing whose changes cannot be read then returns 2 with git's error running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return "", errors.New("exit status 128")
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("cannot read what changed since the branch was created: exit status 128"), wantRuns: nil, wantDeclared: false},
		{name: "when Run with guard task in Editing with a check needing one not configured then returns 2 running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "acceptance", Reading: change.FileContent("command = \"scripts/test-acceptance.sh\"\nneeds = [\"build\"]\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("the check \"acceptance\" needs the check \"build\", which is not configured"), wantRuns: nil, wantDeclared: false},
		{name: "when Run with guard task in Editing with a rule whose paths cover what changed since the creation in the working tree then returns 1 naming the rule", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "0000"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\npaths = [\"**.go\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return map[[2]string]string{{"0000", "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}: "internal/x.go\x00"}[[2]string{string(created.Start), string(tree)}], nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}},
		{name: "when Run with guard task in Editing with a rule whose paths miss what changed then returns 0 running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\npaths = [\"**.go\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return "README.md\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return change.Exited{Code: 1}, nil
		}, want: 0, wantErr: nil, wantRuns: nil, wantDeclared: true},
		{name: "when Run with guard task in Editing with a judge command exiting 1 then returns 1 with the judge's output after running the check then the judge", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"test\"\ntransitions = [\"task\"]\njudge = { command = \"scripts/judge.sh\", exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/test.sh": {Code: 0}, "scripts/judge.sh": {Code: 1, Output: []byte("too low\n")}}[command], nil
		}, want: 1, wantErr: errors.New("the judge of the rule \"coverage\" exited 1 after the check \"test\", which it maps to task-failure, so the check failed:\ntoo low\n"), wantRuns: []string{"/repo", "scripts/test.sh", "/repo", "scripts/judge.sh"}, wantDeclared: false, recording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"coverage": change.RuleViolated{}}}}},
		{name: "when Run with guard task in Editing with a judge command exiting 0 after a failing check then returns 0 declaring the work done", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"test\"\ntransitions = [\"task\"]\njudge = { command = \"scripts/judge.sh\", exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/test.sh": {Code: 1}, "scripts/judge.sh": {Code: 0, Output: []byte("high enough\n")}}[command], nil
		}, want: 0, wantErr: nil, wantRuns: []string{"/repo", "scripts/test.sh", "/repo", "scripts/judge.sh"}, wantDeclared: true, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"coverage": change.RulePassed{}}}}},
		{name: "when Run with guard task in Editing with a judge command whose shell cannot start then returns 2 naming the rule declaring nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"test\"\ntransitions = [\"task\"]\njudge = { command = \"scripts/judge.sh\", exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/test.sh": {Code: 0}}[command], map[change.Command]error{"scripts/judge.sh": errors.New("exec: \"sh\": executable file not found in $PATH")}[command]
		}, want: 2, wantErr: errors.New("cannot run the judge of the rule \"coverage\": exec: \"sh\": executable file not found in $PATH"), wantRuns: []string{"/repo", "scripts/test.sh", "/repo", "scripts/judge.sh"}, wantDeclared: false},
		{name: "when Run with guard task in Editing with a first violation of a rule under a stop of 1 then returns 1 stopping the change over the rule", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 1, runs = 1 }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}},
		{name: "when Run with guard task in Editing with a violation of a rule reaching its stop on a check then returns 1 stopping the change without running the checks after it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\nneeds = [\"lint\"]\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 1, runs = 1 }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}},
		{name: "when Run with guard task in Editing with a violation of a rule within its stop on a check then returns 1 running the check that does not need it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 2, runs = 2 }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/lint.sh": {Code: 1, Output: []byte("found TODO\n")}, "scripts/test.sh": {Code: 0}}[command], nil
		}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"), wantRuns: []string{"/repo", "scripts/lint.sh", "/repo", "scripts/test.sh"}, wantDeclared: false, recording: change.Recorded{}, ruleRecording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}},
		{name: "when Run with guard task in Editing with a violation of a rule within its stop on a check then returns 1 skipping the checks that need it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\nneeds = [\"lint\"]\n")}, {Name: "vet", Reading: change.FileContent("command = \"scripts/vet.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 2, runs = 2 }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/lint.sh": {Code: 1, Output: []byte("found TODO\n")}, "scripts/vet.sh": {Code: 0}}[command], nil
		}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe check \"test\" is skipped: the check \"lint\" failed"), wantRuns: []string{"/repo", "scripts/lint.sh", "/repo", "scripts/vet.sh"}, wantDeclared: false, recording: change.Recorded{}, ruleRecording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}},
		{name: "when Run with guard task in Editing with a violation of every rule of a check reaching its stop then returns 1 stopping the change over each rule without running the checks after it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\nneeds = [\"lint\"]\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 1, runs = 1 }\n")}, {Name: "no-fixme", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 1, runs = 1 }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe check \"lint\" exited 1, which the judge of the rule \"no-fixme\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-fixme\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-fixme": change.RuleViolated{}, "no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-fixme", "no-todo"}}}},
		{name: "when Run with guard task in Editing with a check over the time of its size reaching the stop of its time budget then returns 1 stopping the change without running the checks after it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\nneeds = [\"lint\"]\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, nil
		}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", want: 1, wantErr: errors.Join(errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard task in Editing with a workflow failure reaching the stop of [workflow-failure] on a check then returns 2 stopping the change without running the checks after it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\nneeds = [\"lint\"]\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 2, Output: []byte("cannot measure\n")}, nil
		}, settings: "[workflow-failure]\nstop = { violations = 1, runs = 1 }\n", want: 2, wantErr: errors.New("the check \"lint\" exited 2, which the judge of the rule \"coverage\" maps to workflow-failure, so it misbehaved:\ncannot measure\n\nthe workflow of the rule \"coverage\" failed in 1 of its latest 1 runs, which reaches the stop of [workflow-failure], { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"coverage": change.RuleWorkflowFailed{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"coverage"}}}},
		{name: "when Run with guard task in Editing with more exceptions than the limit of their rule on a check then returns 1 stopping the change without running the checks after it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\nneeds = [\"lint\"]\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "linter", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nexceptions = { file = \"out/lint.txt\" }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 1, wantErr: errors.New("the check of the rule \"linter\" wrote 4 exceptions to \"out/lint.txt\", 1 more than the limit of its exceptions, 3\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, exceptions: change.Present{Content: []byte("a\nb\nc\nd\n")}, wantCleared: []string{"/repo", "out/lint.txt"}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"linter": change.RulePassed{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"linter"}}}},
		{name: "when Run with guard task in Editing with a first violation of a rule reaching its budget and its stop then returns 1 stopping the change over the rule once", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nbudget = { violations = 0, runs = 1 }\nstop = { violations = 1, runs = 1 }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its budget, { violations = 0, runs = 1 }\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}},
		{name: "when Run with guard task in Editing with a violation of a rule within the stop of its earlier runs then returns 1 stopping the change over the rule", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 2, runs = 5 }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 2 of its latest 2 runs, which reaches its stop, { violations = 2, runs = 5 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, ruleRuns: []change.LedgerRead{change.Present{Content: []byte(`{"transition":"task","rules":{"no-todo":"violated"}}`)}}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(1), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}, wantStderr: "the rule \"no-todo\" was violated in 2 of its latest 2 runs, which reaches its budget, { violations = 2, runs = 20 }\n"},
		{name: "when Run with guard task in Editing with a judgment of budget reaching the budget of its rule then returns 0 declaring the work done with the budget reported", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 3 = \"budget\", other = \"workflow-failure\" } }\nbudget = { violations = 1, runs = 20 }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 3}, nil
		}, want: 0, wantErr: nil, wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: true, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"coverage": change.RuleViolated{}}}}, wantStderr: "the rule \"coverage\" was violated in 1 of its latest 1 runs, which reaches its budget, { violations = 1, runs = 20 }\n"},
		{name: "when Run with guard task in Editing with a check that did not write the exceptions file of its rule then returns 2 naming the rule and the file", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "linter", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nexceptions = { file = \"out/lint.txt\" }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 2, wantErr: errors.New("the check \"lint\" did not write \"out/lint.txt\", the exceptions file of the rule \"linter\", so the judgment of the rule is workflow-failure"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, wantFailed: []any{change.Round(0), change.NextDirection(0), change.FailedRun(0)}, exceptions: change.Absent{}, wantCleared: []string{"/repo", "out/lint.txt"}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"linter": change.RuleWorkflowFailed{}}}}},
		{name: "when Run with guard task in Editing with more exceptions than the limit of their rule then returns 1 stopping the change over the rule", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "linter", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nexceptions = { file = \"out/lint.txt\" }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 1, wantErr: errors.New("the check of the rule \"linter\" wrote 4 exceptions to \"out/lint.txt\", 1 more than the limit of its exceptions, 3\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, recording: change.Recorded{}, exceptions: change.Present{Content: []byte("a\nb\nc\nd\n")}, wantCleared: []string{"/repo", "out/lint.txt"}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"linter": change.RulePassed{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"linter"}}}},
		{name: "when Run with guard task in Editing with an exceptions file that cannot be removed then returns 2 running no check", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "linter", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nexceptions = { file = \"out/lint.txt\" }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("cannot remove \"out/lint.txt\", the exceptions file of the rule \"linter\", before its check runs: permission denied"), wantRuns: nil, wantDeclared: false, clearErr: errors.New("permission denied"), wantCleared: []string{"/repo", "out/lint.txt"}},
		{name: "when Run with guard task in Editing with an exceptions file that cannot be read then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "linter", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nexceptions = { file = \"out/lint.txt\" }\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("cannot read \"out/lint.txt\", the exceptions file of the rule \"linter\": permission denied"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, exceptions: change.Unreadable{Err: errors.New("permission denied")}, wantCleared: []string{"/repo", "out/lint.txt"}},
		{name: "when Run with guard task in Editing with a workflow failure reaching the stop of [workflow-failure] then returns 2 stopping the change over the rule", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 2, Output: []byte("cannot measure\n")}, nil
		}, want: 2, wantErr: errors.New("the check \"lint\" exited 2, which the judge of the rule \"coverage\" maps to workflow-failure, so it misbehaved:\ncannot measure\n\nthe workflow of the rule \"coverage\" failed in 1 of its latest 1 runs, which reaches the stop of [workflow-failure], { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, settings: "[workflow-failure]\nstop = { violations = 1, runs = 1 }\n", recording: change.Recorded{}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"coverage": change.RuleWorkflowFailed{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"coverage"}}}},
		{name: "when Run with guard task in Editing with a workflow failure and a [workflow-failure] aoni cannot read then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 2, Output: []byte("cannot measure\n")}, nil
		}, want: 2, wantErr: errors.New("[workflow-failure] of .shampoo/settings.toml is 3, not a table"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, settings: "workflow-failure = 3\n"},
		{name: "when Run with guard task in Editing with a check over the time of its size and a [workflow-failure] aoni cannot read then returns 2 recording no overrun", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 2, Output: []byte("cannot measure\n"), Took: 2 * time.Second}, nil
		}, want: 2, wantErr: errors.New("[workflow-failure] of .shampoo/settings.toml is 3, not a table"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, settings: "test-sizes.small.max-seconds = 1\nworkflow-failure = 3\n", wantTimed: nil},
		{name: "when Run with guard task in Editing with a failing check over the time of its size and a budget of failed runs aoni cannot read then returns 2 recording no overrun", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n"), Took: 2 * time.Second}, nil
		}, want: 2, wantErr: errors.Join(errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\""), errors.New("[state-machine.harness-repair] max-failed-attempts of .shampoo/settings.toml is not an integer")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, settings: "test-sizes.small.max-seconds = 1\nstate-machine.harness-repair.max-failed-attempts = \"x\"\n", wantTimed: nil},
		{name: "when Run with guard task in Editing with a workflow failure and settings that cannot be read then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 2, Output: []byte("cannot measure\n")}, nil
		}, want: 2, wantErr: errors.New("cannot read .shampoo/settings.toml: permission denied"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, settingsErr: errors.New("permission denied")},
		{name: "when Run with guard task in Editing with a rule on a check with a size and settings that cannot be read then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("all clean\n")}, nil
		}, want: 2, wantErr: errors.New("cannot read .shampoo/settings.toml: permission denied"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, settingsErr: errors.New("permission denied")},
		{name: "when Run with guard task in Editing with a violation of a rule and settings that cannot be read then returns 2 with its report recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "coverage", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 2, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"coverage\" maps to task-failure, so it failed:\nfound TODO\n\ncannot read .shampoo/settings.toml: permission denied"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, settingsErr: errors.New("permission denied")},
		{name: "when Run with guard task in Editing with a ledger of rule runs that is broken then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, want: 2, wantErr: errors.New("the ledger is broken: it holds no rule run 0"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, ruleRuns: []change.LedgerRead{change.Absent{}}},
		{name: "when Run with guard task in Editing with the rules of a run recorded first by another run then returns 1", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 1, wantErr: errors.New("another run of aoni guard recorded the rule run 0 of this change first"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, ruleRecording: change.Preempted{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RulePassed{}}}}},
		{name: "when Run with guard task in Editing with the rules of a run that cannot be recorded then returns 2", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, want: 2, wantErr: errors.New("cannot record the violations and the workflow failures of the rules: disk full"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantDeclared: false, ruleRecording: change.RecordFailed{Err: errors.New("disk full")}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "task", Rules: change.RuleRun{"no-todo": change.RulePassed{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var runs []string
			var failed, timed, ruled, stopped []any
			var cleared []string
			declared, held, unheld := false, false, false
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Hold: func() change.Holding {
						held = true
						return change.Held{Release: func() error {
							held = false
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return tt.read
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked: func() change.Count {
						return change.Counted{}
					},
					Answered: func() change.Count {
						return change.Counted{}
					},
					Stopped: func() change.Count {
						return change.Counted{}
					},
					Directed: func() change.Count {
						return change.Counted{}
					},
					Rounds: func() change.Count {
						return change.Counted{}
					},
					Reviewed: func() change.Count {
						return change.Counted{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					Declare: func(change.Round) change.Recording {
						declared = true
						return change.Recorded{}
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						return change.Counted{Entries: tt.failures}
					},
					Fail: func(round change.Round, direction change.NextDirection, failure change.FailedRun) change.Recording {
						failed = []any{round, direction, failure}
						return tt.recording
					},
					Stop: func(direction change.NextDirection) change.Recording {
						failed = []any{direction}
						return tt.recording
					},
					Timings: func(change.NextDirection) change.Count {
						return change.Counted{}
					},
					Time: func(direction change.NextDirection, index change.TimingIndex, overruns change.Overruns) change.Recording {
						timed = []any{direction, index, overruns}
						return change.Recorded{}
					},
					RuleRuns: ledger.RuleRuns{
						Count: func(change.NextDirection) change.Count {
							return change.Counted{Entries: len(tt.ruleRuns)}
						},
						Read: func(_ change.NextDirection, index change.RuleRunIndex) change.LedgerRead {
							return tt.ruleRuns[index]
						},
						Record: func(direction change.NextDirection, index change.RuleRunIndex, run change.TransitionRun) change.Recording {
							ruled = []any{direction, index, run}
							return tt.ruleRecording
						},
					},
					StopOverBudget: func(direction change.NextDirection, over change.OverBudget) change.Recording {
						stopped = []any{direction, over}
						return tt.recording
					},
				}
			}
			runCheck := func(root string, command change.Command) (change.Exited, error) {
				unheld = unheld || !held
				runs = append(runs, root, string(command))
				return tt.runCheck(root, command)
			}

			workingTree := func() (string, error) {
				unheld = unheld || !held
				return tt.workingTree()
			}
			changed := func(created change.Known, tree change.Tree) (string, error) {
				unheld = unheld || !held
				return tt.changed(created, tree)
			}
			clearExceptions := func(root string, exceptions change.ExceptionsFile) error {
				unheld = unheld || !held
				cleared = append(cleared, root, exceptions.File)
				return tt.clearErr
			}
			readExceptions := func(string, change.ExceptionsFile) change.LedgerRead {
				unheld = unheld || !held
				return tt.exceptions
			}
			var stderr bytes.Buffer

			readProcess := func(root string) change.ProcessFiles {
				unheld = unheld || !held
				files := change.ProcessFiles{Settings: change.FileContent(tt.settings), Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
				if tt.readRules != nil {
					files.Rules = tt.readRules(root)
				}
				if tt.readChecks != nil {
					files.Checks = tt.readChecks(root)
				}
				if tt.settingsErr != nil {
					files.Settings = change.FileUnread{Err: tt.settingsErr}
				}
				return files
			}
			topLevel := func() (string, error) {
				return tt.name, nil
			}
			if tt.topLevel != nil {
				topLevel = tt.topLevel
			}

			got, err := Run([]string{"guard", "task"}, tt.head, tt.commonDir, tt.creation, topLevel, workingTree, nil, nil, nil, nil, readProcess, open, changed, nil, nil, nil, nil, runCheck, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, clearExceptions, readExceptions, nil, nil, nil, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), io.Discard, &stderr)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || fmt.Sprint(runs) != fmt.Sprint(tt.wantRuns) || declared != tt.wantDeclared || fmt.Sprint(failed) != fmt.Sprint(tt.wantFailed) || fmt.Sprint(timed) != fmt.Sprint(tt.wantTimed) || fmt.Sprint(ruled) != fmt.Sprint(tt.wantRuled) || fmt.Sprint(stopped) != fmt.Sprint(tt.wantStopped) || fmt.Sprint(cleared) != fmt.Sprint(tt.wantCleared) || stderr.String() != tt.wantStderr || held || unheld {
				t.Errorf("got %d, %v, runs %q, declared %v, failed %v, timed %v, ruled %v, stopped %v, cleared %q, stderr %q, held after the run %v, run while not held %v, want %d, %v, runs %q, declared %v, failed %v, timed %v, ruled %v, stopped %v, cleared %q, stderr %q, released, run only while held", got, err, runs, declared, failed, timed, ruled, stopped, cleared, stderr.String(), held, unheld, tt.want, tt.wantErr, tt.wantRuns, tt.wantDeclared, tt.wantFailed, tt.wantTimed, tt.wantRuled, tt.wantStopped, tt.wantCleared, tt.wantStderr)
			}
		})
	}
}

func TestRunGuardTaskTimes(t *testing.T) {
	tests := []struct {
		name          string
		head          func() (change.Branches, error)
		commonDir     func() (string, error)
		creation      func(string) (change.Creation, error)
		read          change.LedgerRead
		topLevel      func() (string, error)
		readChecks    func(string) change.DirectoryReading
		workingTree   func() (string, error)
		changed       func(change.Known, change.Tree) (string, error)
		exited        change.Exited
		settings      string
		settingsErr   error
		timings       []change.LedgerRead
		timeRecording change.Recording
		stopRecording change.Recording
		want          int
		wantErr       error
		wantStderr    string
		wantDeclared  bool
		wantTimed     []any
		wantStopped   []any
	}{
		{name: "when Run with guard task in Editing with a passing check over the stop of its time budget then returns 1 recording the change stopped declaring nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", timeRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer")), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard task in Editing with a failing check over the stop of its time budget then returns 1 with its output recording the change stopped", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 1, Output: []byte("found TODO\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", timeRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" failed:\nfound TODO\n\nwarning: no rule is set for the check \"lint\""), errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer")), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard task in Editing with a misbehaving check over the stop of its time budget then returns 2 recording the change stopped", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 2, Output: []byte("cannot run\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", timeRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 2, wantErr: errors.Join(errors.New("the check \"lint\" exited 2, which is neither 0 nor 1, so it misbehaved:\ncannot run\n\nwarning: no rule is set for the check \"lint\""), errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer")), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard task in Editing with a passing check reaching the budget of its time budget then returns 0 reporting it declaring the work done", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.budget = { violations = 1, runs = 20 }\n", timeRecording: change.Recorded{}, want: 0, wantErr: nil, wantStderr: "the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the budget of its time budget, { violations = 1, runs = 20 }\n", wantDeclared: true, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}},
		{name: "when Run with guard task in Editing with an overrun in the earlier runs of the check reaching the stop then returns 1 recording the change stopped", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\n", timings: []change.LedgerRead{change.Present{Content: []byte(`{"lint":true}`)}, change.Present{Content: []byte(`{"test":true}`)}}, timeRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" ran over the time of its size in 2 of its latest 2 runs, which reaches the stop of its time budget, { violations = 2, runs = 5 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer")), wantStderr: "the check \"lint\" ran over the time of its size in 2 of its latest 2 runs, which reaches the budget of its time budget, { violations = 2, runs = 20 }\n", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(2), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard task in Editing with an overrun of the check before its latest runs then returns 0 declaring the work done", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 2, runs = 2 }\n", timings: []change.LedgerRead{change.Present{Content: []byte(`{"lint":true}`)}, change.Present{Content: []byte(`{"lint":false}`)}}, timeRecording: change.Recorded{}, want: 0, wantErr: nil, wantStderr: "the check \"lint\" ran over the time of its size in 2 of its latest 3 runs, which reaches the budget of its time budget, { violations = 2, runs = 20 }\n", wantDeclared: true, wantTimed: []any{change.NextDirection(0), change.TimingIndex(2), change.Overruns{"lint": true}}},
		{name: "when Run with guard task in Editing with a time budget that is not valid then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n")}, settings: "time-budget = 3\n", want: 2, wantErr: errors.New("[time-budget] of .shampoo/settings.toml is not a table"), wantStderr: "", wantDeclared: false},
		{name: "when Run with guard task in Editing with settings that cannot be read after a check with a size then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n")}, settingsErr: errors.New("permission denied"), want: 2, wantErr: errors.New("cannot read .shampoo/settings.toml: permission denied"), wantStderr: "", wantDeclared: false},
		{name: "when Run with guard task in Editing with a timed run that cannot be read then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n")}, timings: []change.LedgerRead{change.Unreadable{Err: errors.New("permission denied")}}, want: 2, wantErr: errors.New("cannot read the timed run 0 in the ledger: permission denied"), wantStderr: "", wantDeclared: false},
		{name: "when Run with guard task in Editing with a timed run another aoni guard task recorded first then returns 1 declaring nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n")}, timeRecording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni guard task recorded a timed run of this change first"), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": false}}},
		{name: "when Run with guard task in Editing with a timed run that cannot be recorded then returns 2 declaring nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n")}, timeRecording: change.RecordFailed{Err: errors.New("disk full")}, want: 2, wantErr: errors.New("cannot record whether the checks ran over the time of their size: disk full"), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": false}}},
		{name: "when Run with guard task in Editing with no record of the timed run then returns 2 declaring nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n")}, timeRecording: nil, want: 2, wantErr: errors.New("the timed run was not recorded: <nil>"), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": false}}},
		{name: "when Run with guard task in Editing over the stop of a time budget that another aoni guard task stopped first then returns 1", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", timeRecording: change.Recorded{}, stopRecording: change.Preempted{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer"), errors.New("another aoni guard task stopped this change first")), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard task in Editing over the stop of a time budget that cannot be recorded then returns 2", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", timeRecording: change.Recorded{}, stopRecording: change.RecordFailed{Err: errors.New("disk full")}, want: 2, wantErr: errors.Join(errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer"), errors.New("cannot record the stop: disk full")), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard task in Editing over the stop of a time budget with a timed run that cannot be recorded then returns 2 stopping nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", timeRecording: change.RecordFailed{Err: errors.New("disk full")}, want: 2, wantErr: errors.Join(errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer"), errors.New("cannot record whether the checks ran over the time of their size: disk full")), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}},
		{name: "when Run with guard task in Editing over the stop of a time budget with no record of the stop then returns 2", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}
		}, workingTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "main.go\x00", nil
		}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", timeRecording: change.Recorded{}, stopRecording: nil, want: 2, wantErr: errors.Join(errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer"), errors.New("the stop was not recorded: <nil>")), wantStderr: "", wantDeclared: false, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var timed, stopped []any
			declared := false
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return tt.read
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked: func() change.Count {
						return change.Counted{}
					},
					Answered: func() change.Count {
						return change.Counted{}
					},
					Stopped: func() change.Count {
						return change.Counted{}
					},
					Directed: func() change.Count {
						return change.Counted{}
					},
					Rounds: func() change.Count {
						return change.Counted{}
					},
					Reviewed: func() change.Count {
						return change.Counted{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					Declare: func(change.Round) change.Recording {
						declared = true
						return change.Recorded{}
					},
					Failures: func(change.Round, change.NextDirection) change.Count {
						return change.Counted{}
					},
					Fail: func(change.Round, change.NextDirection, change.FailedRun) change.Recording {
						return change.Recorded{}
					},
					Timings: func(change.NextDirection) change.Count {
						return change.Counted{Entries: len(tt.timings)}
					},
					Timing: func(_ change.NextDirection, index change.TimingIndex) change.LedgerRead {
						return tt.timings[index]
					},
					Time: func(direction change.NextDirection, index change.TimingIndex, overruns change.Overruns) change.Recording {
						timed = []any{direction, index, overruns}
						return tt.timeRecording
					},
					StopOverBudget: func(direction change.NextDirection, over change.OverBudget) change.Recording {
						stopped = []any{direction, over}
						return tt.stopRecording
					},
				}
			}
			runCheck := func(string, change.Command) (change.Exited, error) {
				return tt.exited, nil
			}
			var stderr bytes.Buffer

			readProcess := func(root string) change.ProcessFiles {
				files := change.ProcessFiles{Settings: change.FileContent(tt.settings), Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
				if tt.readChecks != nil {
					files.Checks = tt.readChecks(root)
				}
				if tt.settingsErr != nil {
					files.Settings = change.FileUnread{Err: tt.settingsErr}
				}
				return files
			}
			topLevel := func() (string, error) {
				return tt.name, nil
			}
			if tt.topLevel != nil {
				topLevel = tt.topLevel
			}

			got, err := Run([]string{"guard", "task"}, tt.head, tt.commonDir, tt.creation, topLevel, tt.workingTree, nil, nil, nil, nil, readProcess, open, tt.changed, nil, nil, nil, nil, runCheck, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), io.Discard, &stderr)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || stderr.String() != tt.wantStderr || declared != tt.wantDeclared || fmt.Sprint(timed) != fmt.Sprint(tt.wantTimed) || fmt.Sprint(stopped) != fmt.Sprint(tt.wantStopped) {
				t.Errorf("got %d, %v, stderr %q, declared %v, timed %v, stopped %v, want %d, %v, stderr %q, declared %v, timed %v, stopped %v", got, err, stderr.String(), declared, timed, stopped, tt.want, tt.wantErr, tt.wantStderr, tt.wantDeclared, tt.wantTimed, tt.wantStopped)
			}
		})
	}
}

func TestRunGuardEditChecks(t *testing.T) {
	tests := []struct {
		name          string
		head          func() (change.Branches, error)
		commonDir     func() (string, error)
		creation      func(string) (change.Creation, error)
		read          change.LedgerRead
		topLevel      func() (string, error)
		readChecks    func(string) change.DirectoryReading
		readRules     func(string) change.DirectoryReading
		runCheck      func(string, change.Command) (change.Exited, error)
		unchecked     change.Edit
		uncheckedErr  error
		settings      string
		settingsErr   error
		recordErr     error
		ruleRuns      []change.LedgerRead
		ruleRecording change.Recording
		stopRecording change.Recording
		exceptions    change.LedgerRead
		want          int
		wantErr       error
		wantRuns      []string
		wantRecorded  any
		wantRuled     []any
		wantStopped   []any
		wantStderr    string
		wantCleared   []string
	}{
		{name: "when Run with guard edit in Editing with nothing unchecked then returns 0 running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, unchecked: change.Unedited{}, want: 0, wantErr: nil, wantRuns: nil, wantRecorded: nil},
		{name: "when Run with guard edit in Editing on the tree of a failed edit check then returns 1 with its report running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, unchecked: change.Refailed{Report: "found TODO"}, want: 1, wantErr: errors.New("found TODO"), wantRuns: nil, wantRecorded: nil},
		{name: "when Run with guard edit in Editing with the checks of edit passing then returns 0 recording the passed tree after running only them from the root", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, want: 0, wantErr: nil, wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditPass{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RulePassed{}}}}},
		{name: "when Run with guard edit in Editing with a check of edit failing then returns 1 recording the failed tree with the report", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}},
		{name: "when Run with guard edit in Editing with a passing check writing more exceptions than the limit of their rule then returns 1 moving the change to Stuck recording the tree as failed", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "linter", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nexceptions = { file = \"out/lint.txt\" }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exceptions: change.Present{Content: []byte("a\nb\nc\nd\n")}, ruleRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.New("the check of the rule \"linter\" wrote 4 exceptions to \"out/lint.txt\", 1 more than the limit of its exceptions, 3\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check of the rule \"linter\" wrote 4 exceptions to \"out/lint.txt\", 1 more than the limit of its exceptions, 3"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"linter": change.RulePassed{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"linter"}}}, wantCleared: []string{"/repo", "out/lint.txt"}},
		{name: "when Run with guard edit in Editing with a misbehaving check writing more exceptions than the limit of their rule then returns 2 moving the change to Stuck recording the tree as misbehaving with the exceptions", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "linter", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nexceptions = { file = \"out/lint.txt\" }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 3, Output: []byte("panic\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exceptions: change.Present{Content: []byte("a\nb\nc\nd\n")}, ruleRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 2, wantErr: errors.New("the check \"lint\" exited 3, which the judge of the rule \"linter\" maps to workflow-failure, so it misbehaved:\npanic\n\nthe check of the rule \"linter\" wrote 4 exceptions to \"out/lint.txt\", 1 more than the limit of its exceptions, 3\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditMisbehavior{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 3, which the judge of the rule \"linter\" maps to workflow-failure, so it misbehaved:\npanic\n\nthe check of the rule \"linter\" wrote 4 exceptions to \"out/lint.txt\", 1 more than the limit of its exceptions, 3"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"linter": change.RuleWorkflowFailed{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"linter"}}}, wantCleared: []string{"/repo", "out/lint.txt"}},
		{name: "when Run with guard edit in Editing with a passing check writing exceptions within the limit of their rule then returns 0 recording the passed tree", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "linter", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nexceptions = { file = \"out/lint.txt\" }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exceptions: change.Present{Content: []byte("a\n\nb\nc\n")}, ruleRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 0, wantErr: nil, wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditPass{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"linter": change.RulePassed{}}}}, wantStopped: nil, wantCleared: []string{"/repo", "out/lint.txt"}},
		{name: "when Run with guard edit in Editing with a check that did not write the exceptions file of its rule then returns 2 naming the rule and the file recording the tree as misbehaving", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "linter", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nexceptions = { file = \"out/lint.txt\" }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exceptions: change.Absent{}, ruleRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 2, wantErr: errors.New("the check \"lint\" did not write \"out/lint.txt\", the exceptions file of the rule \"linter\", so the judgment of the rule is workflow-failure"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditMisbehavior{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" did not write \"out/lint.txt\", the exceptions file of the rule \"linter\", so the judgment of the rule is workflow-failure"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"linter": change.RuleWorkflowFailed{}}}}, wantStopped: nil, wantCleared: []string{"/repo", "out/lint.txt"}},
		{name: "when Run with guard edit in Editing with a rule's first violation at edit reaching its stop then returns 1 moving the change to Stuck after recording the run", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 1, runs = 1 }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}},
		{name: "when Run with guard edit in Editing with a violation of a rule reaching its stop on a check then returns 1 moving the change to Stuck without running the checks after it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\nneeds = [\"lint\"]\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 1, runs = 1 }\n")}, {Name: "tests", Reading: change.FileContent("check = \"test\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}},
		{name: "when Run with guard edit in Editing with a violation of a rule within its stop on a check then returns 1 recording the tree as failed after running the check that does not need it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 2, runs = 2 }\n")}, {Name: "tests", Reading: change.FileContent("check = \"test\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/lint.sh": {Code: 1, Output: []byte("found TODO\n")}, "scripts/test.sh": {Code: 0}}[command], nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRecording: change.Recorded{}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"), wantRuns: []string{"/repo", "scripts/lint.sh", "/repo", "scripts/test.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}, "tests": change.RulePassed{}}}}},
		{name: "when Run with guard edit in Editing with a violation of a rule within its stop on a check then returns 1 recording the tree as failed skipping the check that needs it", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}, {Name: "test", Reading: change.FileContent("command = \"scripts/test.sh\"\nneeds = [\"lint\"]\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 2, runs = 2 }\n")}, {Name: "tests", Reading: change.FileContent("check = \"test\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(_ string, command change.Command) (change.Exited, error) {
			return map[change.Command]change.Exited{"scripts/lint.sh": {Code: 1, Output: []byte("found TODO\n")}, "scripts/test.sh": {Code: 0}}[command], nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRecording: change.Recorded{}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe check \"test\" is skipped: the check \"lint\" failed"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe check \"test\" is skipped: the check \"lint\" failed"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}},
		{name: "when Run with guard edit in Editing with a passing check judged as budget reaching the stop of its rule then returns 1 moving the change to Stuck recording the tree as failed with the stop", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 3 = \"budget\", other = \"workflow-failure\" } }\nstop = { violations = 1, runs = 1 }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 3, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.New("the rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}},
		{name: "when Run with guard edit in Editing with a rule's violation at edit after an earlier one reaching its stop then returns 1 moving the change to Stuck", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 2, runs = 5 }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRuns: []change.LedgerRead{change.Present{Content: []byte(`{"transition":"edit","rules":{"no-todo":"violated"}}`)}}, ruleRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 2 of its latest 2 runs, which reaches its stop, { violations = 2, runs = 5 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 2 of its latest 2 runs, which reaches its stop, { violations = 2, runs = 5 }"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(1), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}},
		{name: "when Run with guard edit in Editing with a rule's violation at edit reaching its budget then returns 1 reporting the budget in Editing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nbudget = { violations = 1, runs = 20 }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRecording: change.Recorded{}, want: 1, wantErr: errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStderr: "the rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its budget, { violations = 1, runs = 20 }\n"},
		{name: "when Run with guard edit in Editing with a broken rule run at edit in the ledger then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 2, runs = 5 }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRuns: []change.LedgerRead{change.Absent{}}, want: 2, wantErr: errors.New("the ledger is broken: it holds no rule run 0"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: nil},
		{name: "when Run with guard edit in Editing after a rule run at task with the rule run at edit recorded first by another run then returns 1 after recording the failed tree", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRuns: []change.LedgerRead{change.Present{Content: []byte(`{"transition":"task","rules":{"no-todo":"passed"}}`)}}, ruleRecording: change.Preempted{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"), errors.New("another run of aoni guard recorded the rule run 1 of this change first")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(1), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}},
		{name: "when Run with guard edit in Editing with the stop at edit recorded first by another run then returns 1 with the stop and the preemption", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\nstop = { violations = 1, runs = 1 }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, ruleRecording: change.Recorded{}, stopRecording: change.Preempted{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }\nthe change is in Stuck, for a human to direct through aoni answer"), errors.New("another aoni guard edit stopped this change first")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n\nthe rule \"no-todo\" was violated in 1 of its latest 1 runs, which reaches its stop, { violations = 1, runs = 1 }"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}},
		{name: "when Run with guard edit in Editing with a check of edit misbehaving then returns 2 recording its rules and its tree as misbehaving", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 3, Output: []byte("panic\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, want: 2, wantErr: errors.New("the check \"lint\" exited 3, which the judge of the rule \"no-todo\" maps to workflow-failure, so it misbehaved:\npanic\n"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditMisbehavior{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 3, which the judge of the rule \"no-todo\" maps to workflow-failure, so it misbehaved:\npanic\n"}, ruleRecording: change.Recorded{}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleWorkflowFailed{}}}}},
		{name: "when Run with guard edit in Editing on the tree of a misbehaving edit check then returns 2 with its report running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, unchecked: change.Remisbehaved{Report: "cannot measure"}, want: 2, wantErr: errors.New("cannot measure"), wantRuns: nil, wantRecorded: nil},
		{name: "when Run with guard edit in Editing with a check of edit misbehaving after a workflow failure at task reaching the stop of [workflow-failure] then returns 2 moving the change to Stuck", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 3, Output: []byte("panic\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, settings: "[workflow-failure]\nbudget = { violations = 3, runs = 20 }\nstop = { violations = 2, runs = 5 }\n", ruleRuns: []change.LedgerRead{change.Present{Content: []byte(`{"transition":"task","rules":{"no-todo":"workflow-failure"}}`)}}, ruleRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 2, wantErr: errors.New("the check \"lint\" exited 3, which the judge of the rule \"no-todo\" maps to workflow-failure, so it misbehaved:\npanic\n\nthe workflow of the rule \"no-todo\" failed in 2 of its latest 2 runs, which reaches the stop of [workflow-failure], { violations = 2, runs = 5 }\nthe change is in Stuck, for a human to direct through aoni answer"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditMisbehavior{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 3, which the judge of the rule \"no-todo\" maps to workflow-failure, so it misbehaved:\npanic\n\nthe workflow of the rule \"no-todo\" failed in 2 of its latest 2 runs, which reaches the stop of [workflow-failure], { violations = 2, runs = 5 }"}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(1), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleWorkflowFailed{}}}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Rules: []string{"no-todo"}}}},
		{name: "when Run with guard edit in Editing with a check of edit misbehaving under a [workflow-failure] that is not a table then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 3, Output: []byte("panic\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, settings: "workflow-failure = 3\n", want: 2, wantErr: errors.New("[workflow-failure] of .shampoo/settings.toml is 3, not a table"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: nil},
		{name: "when Run with guard edit in Editing with the passed tree not recordable then returns 2 with the write error leaving the run unrecorded to count once on the next run", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0, Output: []byte("")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, recordErr: errors.New("disk full"), want: 2, wantErr: errors.New("cannot record the edit check that passed: disk full"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: nil, ruleRecording: change.Recorded{}, wantRuled: nil},
		{name: "when Run with guard edit in Editing with the failed tree not recordable then returns 2 with the report and the write error leaving the run unrecorded to count once on the next run", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, recordErr: errors.New("disk full"), want: 2, wantErr: errors.Join(errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"), errors.New("cannot record the failed edit check: disk full")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: nil, ruleRecording: change.Recorded{}, wantRuled: nil},
		{name: "when Run with guard edit in Editing with the misbehaving tree not recordable then returns 2 with the report and the write error leaving the run unrecorded to count once on the next run", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 3, Output: []byte("panic\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, recordErr: errors.New("disk full"), want: 2, wantErr: errors.Join(errors.New("the check \"lint\" exited 3, which the judge of the rule \"no-todo\" maps to workflow-failure, so it misbehaved:\npanic\n"), errors.New("cannot record the misbehaving edit check: disk full")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: nil, ruleRecording: change.Recorded{}, wantRuled: nil},
		{name: "when Run with guard edit in Editing with the rule run not recordable after the failed tree then returns 2 with the report and the write error leaving the tree failed and the run uncounted", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 1, Output: []byte("found TODO\n")}, nil
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, want: 2, wantErr: errors.Join(errors.New("the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"), errors.New("cannot record the violations and the workflow failures of the rules: disk full")), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 1, which the judge of the rule \"no-todo\" maps to task-failure, so it failed:\nfound TODO\n"}, ruleRecording: change.RecordFailed{Err: errors.New("disk full")}, wantRuled: []any{change.NextDirection(0), change.RuleRunIndex(0), change.TransitionRun{Transition: "edit", Rules: change.RuleRun{"no-todo": change.RuleViolated{}}}}},
		{name: "when Run with guard edit in Editing with what is unchecked unreadable then returns 2 with the error running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, uncheckedErr: errors.New("cannot compute the hash of the working tree: exit status 128"), want: 2, wantErr: errors.New("cannot compute the hash of the working tree: exit status 128"), wantRuns: nil, wantRecorded: nil},
		{name: "when Run with guard edit in Editing with what is unchecked of no known case then returns 2 running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, unchecked: nil, want: 2, wantErr: errors.New("the edit was not read: <nil>"), wantRuns: nil, wantRecorded: nil},
		{name: "when Run with guard edit in Editing with the root of the repository unknown then returns 2 running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "", errors.New("exit status 128")
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, want: 2, wantErr: errors.New("cannot find the root of the repository: exit status 128"), wantRuns: nil, wantRecorded: nil, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: cannot find the root of the repository: exit status 128\n"},
		{name: "when Run with guard edit in Editing with the checks unreadable then returns 2 running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryUnlisted{Err: errors.New("permission denied")}
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, want: 2, wantErr: errors.New("cannot read the configuration of the checks: permission denied"), wantRuns: nil, wantRecorded: nil},
		{name: "when Run with guard edit in Editing with checks needing each other then returns 2 running nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, readChecks: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nneeds = [\"lint\"]\n")}}
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, want: 2, wantErr: errors.New("the checks \"lint\" need each other in a cycle"), wantRuns: nil, wantRecorded: nil},
		{name: "when Run with guard edit in Editing with a check whose shell cannot start then returns 2 recording nothing", head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, topLevel: func() (string, error) {
			return "/repo", nil
		}, readChecks: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "format", Reading: change.FileContent("command = \"scripts/format.sh\"\n")}, {Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\n")}}}[root]
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}}[root]
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{}, errors.New("exec: \"sh\": executable file not found in $PATH")
		}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, want: 2, wantErr: errors.New("cannot run the check \"lint\": exec: \"sh\": executable file not found in $PATH"), wantRuns: []string{"/repo", "scripts/lint.sh"}, wantRecorded: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var runs []string
			var recorded any
			var ruled, stopped []any
			held, unheld := false, false
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Hold: func() change.Holding {
						held = true
						return change.Held{Release: func() error {
							held = false
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return tt.read
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked: func() change.Count {
						return change.Counted{}
					},
					Answered: func() change.Count {
						return change.Counted{}
					},
					Stopped: func() change.Count {
						return change.Counted{}
					},
					Directed: func() change.Count {
						return change.Counted{}
					},
					Rounds: func() change.Count {
						return change.Counted{}
					},
					Reviewed: func() change.Count {
						return change.Counted{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					Unchecked: func() (change.Edit, error) {
						unheld = unheld || !held
						return tt.unchecked, tt.uncheckedErr
					},
					PassEdit: func(pass change.EditPass) error {
						unheld = unheld || !held
						if tt.recordErr == nil {
							recorded = pass
						}
						return tt.recordErr
					},
					FailEdit: func(failure change.EditFailure) error {
						unheld = unheld || !held
						if tt.recordErr == nil {
							recorded = failure
						}
						return tt.recordErr
					},
					MisbehaveEdit: func(misbehavior change.EditMisbehavior) error {
						unheld = unheld || !held
						if tt.recordErr == nil {
							recorded = misbehavior
						}
						return tt.recordErr
					},
					RuleRuns: ledger.RuleRuns{
						Count: func(change.NextDirection) change.Count {
							return change.Counted{Entries: len(tt.ruleRuns)}
						},
						Read: func(_ change.NextDirection, index change.RuleRunIndex) change.LedgerRead {
							return tt.ruleRuns[index]
						},
						Record: func(direction change.NextDirection, index change.RuleRunIndex, run change.TransitionRun) change.Recording {
							unheld = unheld || !held
							ruled = []any{direction, index, run}
							return tt.ruleRecording
						},
					},
					StopOverBudget: func(direction change.NextDirection, over change.OverBudget) change.Recording {
						unheld = unheld || !held
						stopped = []any{direction, over}
						return tt.stopRecording
					},
				}
			}
			runCheck := func(root string, command change.Command) (change.Exited, error) {
				unheld = unheld || !held
				runs = append(runs, root, string(command))
				return tt.runCheck(root, command)
			}
			var cleared []string
			clearExceptions := func(root string, exceptions change.ExceptionsFile) error {
				unheld = unheld || !held
				cleared = append(cleared, root, exceptions.File)
				return nil
			}
			readExceptions := func(string, change.ExceptionsFile) change.LedgerRead {
				unheld = unheld || !held
				return tt.exceptions
			}

			var stderr bytes.Buffer

			readProcess := func(root string) change.ProcessFiles {
				unheld = unheld || !held
				files := change.ProcessFiles{Settings: change.FileContent(tt.settings), Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}
				if tt.readRules != nil {
					files.Rules = tt.readRules(root)
				}
				if tt.readChecks != nil {
					files.Checks = tt.readChecks(root)
				}
				if tt.settingsErr != nil {
					files.Settings = change.FileUnread{Err: tt.settingsErr}
				}
				return files
			}
			topLevel := func() (string, error) {
				return tt.name, nil
			}
			if tt.topLevel != nil {
				topLevel = tt.topLevel
			}

			got, err := Run([]string{"guard", "edit"}, tt.head, tt.commonDir, tt.creation, topLevel, nil, nil, nil, nil, nil, readProcess, open, nil, nil, nil, nil, nil, runCheck, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, clearExceptions, readExceptions, nil, nil, nil, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), io.Discard, &stderr)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || fmt.Sprint(runs) != fmt.Sprint(tt.wantRuns) || !reflect.DeepEqual(recorded, tt.wantRecorded) || !reflect.DeepEqual(ruled, tt.wantRuled) || !reflect.DeepEqual(stopped, tt.wantStopped) || stderr.String() != tt.wantStderr || !reflect.DeepEqual(cleared, tt.wantCleared) || held || unheld {
				t.Errorf("got %d, %v, runs %q, recorded %#v, ruled %#v, stopped %#v, stderr %q, cleared %q, held after the run %v, run while not held %v, want %d, %v, runs %q, recorded %#v, ruled %#v, stopped %#v, stderr %q, cleared %q, released, run only while held", got, err, runs, recorded, ruled, stopped, stderr.String(), cleared, held, unheld, tt.want, tt.wantErr, tt.wantRuns, tt.wantRecorded, tt.wantRuled, tt.wantStopped, tt.wantStderr, tt.wantCleared)
			}
		})
	}
}

func TestRunGuardEditTimes(t *testing.T) {
	tests := []struct {
		name          string
		branches      change.Branches
		gitDir        string
		creation      change.Known
		read          change.LedgerRead
		root          string
		checks        change.DirectoryListed
		rules         change.DirectoryListed
		unchecked     change.Edit
		exited        change.Exited
		settings      string
		timings       []change.LedgerRead
		timeRecording change.Recording
		stopRecording change.Recording
		want          int
		wantErr       error
		wantStderr    string
		wantRecorded  any
		wantTimed     []any
		wantStopped   []any
	}{
		{name: "when Run with guard edit in Editing with a passing check over the stop of its time budget then returns 1 recording the tree as failed with the stop and the change stopped", branches: change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, gitDir: "/repo/.git", creation: change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, root: "/repo", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}, rules: change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", timeRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer")), wantStderr: "", wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"}, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard edit in Editing with a misbehaving check over the stop of its time budget then returns 2 recording the tree as misbehaving with the stop and the change stopped", branches: change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, gitDir: "/repo/.git", creation: change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, root: "/repo", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}, rules: change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exited: change.Exited{Code: 2, Output: []byte("cannot run\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.stop = { violations = 1, runs = 1 }\n", timeRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 2, wantErr: errors.Join(errors.New("the check \"lint\" exited 2, which the judge of the rule \"no-todo\" maps to workflow-failure, so it misbehaved:\ncannot run\n"), errors.New("the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer")), wantStderr: "", wantRecorded: change.EditMisbehavior{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" exited 2, which the judge of the rule \"no-todo\" maps to workflow-failure, so it misbehaved:\ncannot run\n\nthe check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }"}, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard edit in Editing with a passing check reaching the budget of its time budget then returns 0 reporting the budget recording the passed tree", branches: change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, gitDir: "/repo/.git", creation: change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, root: "/repo", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}, rules: change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\ntime-budget.budget = { violations = 1, runs = 20 }\n", timeRecording: change.Recorded{}, want: 0, wantErr: nil, wantStderr: "the check \"lint\" ran over the time of its size in 1 of its latest 1 runs, which reaches the budget of its time budget, { violations = 1, runs = 20 }\n", wantRecorded: change.EditPass{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": true}}},
		{name: "when Run with guard edit in Editing with a check over the time of its size after an earlier overrun then returns 1 counting both in the default stop", branches: change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, gitDir: "/repo/.git", creation: change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, root: "/repo", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}, rules: change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exited: change.Exited{Code: 0, Output: []byte("all clean\n"), Took: 2 * time.Second}, settings: "test-sizes.small.max-seconds = 1\n", timings: []change.LedgerRead{change.Present{Content: []byte(`{"lint":true}`)}}, timeRecording: change.Recorded{}, stopRecording: change.Recorded{}, want: 1, wantErr: errors.Join(errors.New("the check \"lint\" ran over the time of its size in 2 of its latest 2 runs, which reaches the stop of its time budget, { violations = 2, runs = 5 }"), errors.New("the change is in Stuck, for a human to direct through aoni answer")), wantStderr: "the check \"lint\" ran over the time of its size in 2 of its latest 2 runs, which reaches the budget of its time budget, { violations = 2, runs = 20 }\n", wantRecorded: change.EditFailure{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Report: "the check \"lint\" ran over the time of its size in 2 of its latest 2 runs, which reaches the stop of its time budget, { violations = 2, runs = 5 }"}, wantTimed: []any{change.NextDirection(0), change.TimingIndex(1), change.Overruns{"lint": true}}, wantStopped: []any{change.NextDirection(0), change.OverBudget{Checks: []string{"lint"}}}},
		{name: "when Run with guard edit in Editing with a time budget that is not a table then returns 2 recording nothing", branches: change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, gitDir: "/repo/.git", creation: change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, root: "/repo", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}, rules: change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exited: change.Exited{Code: 0, Output: []byte("all clean\n")}, settings: "time-budget = 3\n", want: 2, wantErr: errors.New("[time-budget] of .shampoo/settings.toml is not a table"), wantStderr: "", wantRecorded: nil},
		{name: "when Run with guard edit in Editing with a timed run another run recorded first then returns 1 naming aoni guard edit", branches: change.Branches{Current: "add-greeting", RemoteHeads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}}}, gitDir: "/repo/.git", creation: change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, read: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, root: "/repo", checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"scripts/lint.sh\"\nsize = \"small\"\n")}}, rules: change.DirectoryListed{{Name: "no-todo", Reading: change.FileContent("check = \"lint\"\ntransitions = [\"edit\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, unchecked: change.Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "main.go\x00"}, exited: change.Exited{Code: 0, Output: []byte("all clean\n")}, timeRecording: change.Preempted{}, want: 1, wantErr: errors.New("another aoni guard edit recorded a timed run of this change first"), wantStderr: "", wantRecorded: change.EditPass{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, wantTimed: []any{change.NextDirection(0), change.TimingIndex(0), change.Overruns{"lint": false}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var recorded any
			var timed, stopped []any
			open := func(string, string, change.Known) ledger.Ledger {
				return ledger.Ledger{
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Hold: func() change.Holding {
						return change.Held{Release: func() error {
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return tt.read
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked: func() change.Count {
						return change.Counted{}
					},
					Answered: func() change.Count {
						return change.Counted{}
					},
					Stopped: func() change.Count {
						return change.Counted{}
					},
					Directed: func() change.Count {
						return change.Counted{}
					},
					Rounds: func() change.Count {
						return change.Counted{}
					},
					Reviewed: func() change.Count {
						return change.Counted{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					Unchecked: func() (change.Edit, error) {
						return tt.unchecked, nil
					},
					PassEdit: func(pass change.EditPass) error {
						recorded = pass
						return nil
					},
					FailEdit: func(failure change.EditFailure) error {
						recorded = failure
						return nil
					},
					MisbehaveEdit: func(misbehavior change.EditMisbehavior) error {
						recorded = misbehavior
						return nil
					},
					RuleRuns: ledger.RuleRuns{
						Count: func(change.NextDirection) change.Count {
							return change.Counted{}
						},
						Read: func(change.NextDirection, change.RuleRunIndex) change.LedgerRead {
							return change.Absent{}
						},
						Record: func(change.NextDirection, change.RuleRunIndex, change.TransitionRun) change.Recording {
							return change.Recorded{}
						},
					},
					Timings: func(change.NextDirection) change.Count {
						return change.Counted{Entries: len(tt.timings)}
					},
					Timing: func(_ change.NextDirection, index change.TimingIndex) change.LedgerRead {
						return tt.timings[index]
					},
					Time: func(direction change.NextDirection, index change.TimingIndex, overruns change.Overruns) change.Recording {
						timed = []any{direction, index, overruns}
						return tt.timeRecording
					},
					StopOverBudget: func(direction change.NextDirection, over change.OverBudget) change.Recording {
						stopped = []any{direction, over}
						return tt.stopRecording
					},
				}
			}
			head := func() (change.Branches, error) {
				return tt.branches, nil
			}
			commonDir := func() (string, error) {
				return tt.gitDir, nil
			}
			creation := func(string) (change.Creation, error) {
				return tt.creation, nil
			}
			topLevel := func() (string, error) {
				return tt.root, nil
			}
			runCheck := func(string, change.Command) (change.Exited, error) {
				return tt.exited, nil
			}
			var stderr bytes.Buffer

			readProcess := func(string) change.ProcessFiles {
				return change.ProcessFiles{Settings: change.FileContent(tt.settings), Rules: tt.rules, Checks: tt.checks, Policies: change.DirectoryListed{}}
			}
			got, err := Run([]string{"guard", "edit"}, head, commonDir, creation, topLevel, nil, nil, nil, nil, nil, readProcess, open, nil, nil, nil, nil, nil, runCheck, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, bytes.NewReader(nil), io.Discard, &stderr)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || stderr.String() != tt.wantStderr || !reflect.DeepEqual(recorded, tt.wantRecorded) || !reflect.DeepEqual(timed, tt.wantTimed) || !reflect.DeepEqual(stopped, tt.wantStopped) {
				t.Errorf("got %d, %v, stderr %q, recorded %#v, timed %#v, stopped %#v, want %d, %v, stderr %q, recorded %#v, timed %#v, stopped %#v", got, err, stderr.String(), recorded, timed, stopped, tt.want, tt.wantErr, tt.wantStderr, tt.wantRecorded, tt.wantTimed, tt.wantStopped)
			}
		})
	}
}

func TestRunReviewDecidingHumanReview(t *testing.T) {
	tests := []struct {
		wantKept     []any
		name         string
		args         []string
		head         func() (change.Branches, error)
		commonDir    func() (string, error)
		creation     func(string) (change.Creation, error)
		decisions    change.LedgerRead
		rounds       change.Count
		reviews      [][]byte
		saw          change.Kept
		writtenErr   error
		stdin        string
		topLevel     func() (string, error)
		readSettings func(string) change.SettingsReading
		checks       change.DirectoryListed
		checksErr    error
		readRules    func(string) change.DirectoryReading
		headTree     func() (string, error)
		changed      func(change.Known, change.Tree) (string, error)
		runCheck     func(string, change.Command) (change.Exited, error)
		subjects     string
		approving    change.Recording
		stderr       io.Writer
		want         int
		wantErr      error
		wantApproval map[change.ReviewIndex]change.Approval
		wantRuns     []string
		wantStderr   string
	}{
		{name: "when Run with review with no findings under never rules on one check needing another then returns 0 approving after running the need, the check once and the judge", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, checks: change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("command = \"scripts/bump.sh\"\nneeds = [\"build\"]\n")}, {Name: "build", Reading: change.FileContent("command = \"go build ./...\"\n")}}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("check = \"dependency-bump\"\nhuman_review = \"never\"\njudge = { exit = { 0 = \"applies\", other = \"workflow-failure\" } }\n")}, {Name: "patch-updates", Reading: change.FileContent("check = \"dependency-bump\"\nhuman_review = \"never\"\njudge = { command = \"scripts/judge.sh\", exit = { 0 = \"applies\", other = \"workflow-failure\" } }\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{Code: 0}, nil
		}, approving: change.Recorded{}, want: 0, wantErr: nil, wantApproval: map[change.ReviewIndex]change.Approval{0: {Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: change.ApprovedByRule{Rules: []string{"dependency-updates", "patch-updates"}}}}, wantRuns: []string{"/repo", "go build ./...", "/repo", "scripts/bump.sh", "/repo", "scripts/judge.sh"}, wantStderr: "", wantKept: []any{"update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingReview{Review: 0}, "update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingApproval{Review: 0}}},
		{name: "when Run with review with no findings under a never rule whose check cannot run then returns 0 leaving it in HumanReview naming the rule and the error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, checks: change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("command = \"scripts/bump.sh\"\n")}}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("check = \"dependency-bump\"\nhuman_review = \"never\"\njudge = { exit = { 0 = \"applies\", other = \"workflow-failure\" } }\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{}, fs.ErrPermission
		}, approving: change.Recorded{}, want: 0, wantErr: nil, wantApproval: nil, wantRuns: []string{"/repo", "scripts/bump.sh"}, wantStderr: "the rule \"dependency-updates\" needs human review of its files, as its check did not run: cannot run the check \"dependency-bump\": permission denied\n", wantKept: []any{"update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingReview{Review: 0}}},
		{name: "when Run with review with no findings and a configuration of the checks that cannot be read then returns 2 with the read error approving nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, checks: change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("command = \"scripts/bump.sh\"\n")}}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("check = \"dependency-bump\"\nhuman_review = \"never\"\njudge = { exit = { 0 = \"applies\", other = \"workflow-failure\" } }\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{}, fs.ErrPermission
		}, checksErr: errors.New("permission denied"), approving: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the configuration of the checks: permission denied")},
		{name: "when Run with review with no findings and a check that did not run and an invalid stderr then returns 2 with the write error approving nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, checks: change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("command = \"scripts/bump.sh\"\n")}}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("check = \"dependency-bump\"\nhuman_review = \"never\"\njudge = { exit = { 0 = \"applies\", other = \"workflow-failure\" } }\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, runCheck: func(string, change.Command) (change.Exited, error) {
			return change.Exited{}, fs.ErrPermission
		}, approving: change.Recorded{}, stderr: (*os.File)(nil), want: 2, wantErr: errors.New("cannot write why the rule \"dependency-updates\" needs human review: invalid argument"), wantRuns: []string{"/repo", "scripts/bump.sh"}},
		{name: "when Run with review with no findings of a change only to the files of a never rule then returns 0 approving the tree of the branch head", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", Start: "1111111111111111111111111111111111111111"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "dependency-updates", Reading: change.FileContent("unchecked = \"Decided by its paths alone.\"\npaths = [\"go.sum\"]\nhuman_review = \"never\"\n")}}}[root]
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return map[[2]string]string{{"1111111111111111111111111111111111111111", "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}: "go.sum\x00"}[[2]string{string(created.Start), string(tree)}], nil
		}, approving: change.Recorded{}, want: 0, wantErr: nil, wantApproval: map[change.ReviewIndex]change.Approval{0: {Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: change.ApprovedByRule{Rules: []string{"dependency-updates"}}}}, wantKept: []any{"update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingReview{Review: 0}, "update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingApproval{Review: 0}}},
		{name: "when Run with review with no findings of a change only to the files of a never rule with a fixup commit on the branch then returns 1 naming it approving nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", Start: "1111111111111111111111111111111111111111"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(root string) change.DirectoryReading {
			return map[string]change.DirectoryListed{"/repo": {{Name: "dependency-updates", Reading: change.FileContent("unchecked = \"Decided by its paths alone.\"\npaths = [\"go.sum\"]\nhuman_review = \"never\"\n")}}}[root]
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(created change.Known, tree change.Tree) (string, error) {
			return map[[2]string]string{{"1111111111111111111111111111111111111111", "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}: "go.sum\x00"}[[2]string{string(created.Start), string(tree)}], nil
		}, subjects: "6ef19b41225c5369f1c104d45d8d85efa9b057b5 fixup! Update go.sum\n", approving: change.Recorded{}, want: 1, wantErr: errors.New(`the commit 6ef19b41225c5369f1c104d45d8d85efa9b057b5 "fixup! Update go.sum" on the branch is left to squash; the change moves into PR once git rebase --autosquash squashes it`), wantApproval: nil},
		{name: "when Run with review settling the last finding of a change only to the files of a never rule then returns 0 approving the tree of the branch head", args: []string{"review", "--resolve", "1", "accepted"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: [][]byte{[]byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}, stdin: ``, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("unchecked = \"Decided by its paths alone.\"\nhuman_review = \"never\"\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.Recorded{}, want: 0, wantErr: nil, wantApproval: map[change.ReviewIndex]change.Approval{0: {Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: change.ApprovedByRule{Rules: []string{"dependency-updates"}}}}, wantKept: []any{"update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingApproval{Review: 0}}},
		{name: "when Run with review with no findings of a change to a file no never rule concerns then returns 0 leaving it in HumanReview", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("unchecked = \"Decided by its paths alone.\"\npaths = [\"go.sum\"]\nhuman_review = \"never\"\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00greeting.go\x00", nil
		}, approving: change.Recorded{}, want: 0, wantErr: nil, wantApproval: nil, wantKept: []any{"update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingReview{Review: 0}}},
		{name: "when Run with review with a finding to settle then returns 0 reading no rules", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryUnlisted{Err: fs.ErrPermission}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "", errors.New("exit status 128")
		}, approving: change.Recorded{}, want: 0, wantErr: nil, wantApproval: nil, wantKept: []any{"update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingReview{Review: 0}}},
		{name: "when Run with review whose writing cannot be read then returns 2 with git's error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.NoFile{}
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryUnlisted{Err: fs.ErrPermission}
		}, writtenErr: errors.New("cannot read the tree of the branch head: exit status 128"), changed: func(change.Known, change.Tree) (string, error) {
			return "", errors.New("exit status 128")
		}, approving: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the tree of the branch head: exit status 128"), wantApproval: nil},
		{name: "when Run with review with no findings whose repository root cannot be found then returns 2 with git's error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "", errors.New("exit status 128")
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.Recorded{}, want: 2, wantErr: errors.New("cannot find the root of the repository: exit status 128"), wantApproval: nil, wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: cannot find the root of the repository: exit status 128\n"},
		{name: "when Run with review with no findings whose rule configuration cannot be read then returns 2 with the read error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryUnlisted{Err: &fs.PathError{Op: "open", Path: "dependency-updates.toml", Err: fs.ErrPermission}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the configuration of the rules: open dependency-updates.toml: permission denied"), wantApproval: nil},
		{name: "when Run with review with no findings and a malformed rule configuration then returns 2 naming it", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("unchecked = \"Decided by its paths alone.\"\nhuman_review = \"sometimes\"\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.Recorded{}, want: 2, wantErr: errors.New("the rule \"dependency-updates\" has the human_review \"sometimes\", which is none of always, agreed and never"), wantApproval: nil},
		{name: "when Run with review with no findings and a check with no command then returns 2 naming it", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, checks: change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("size = \"small\"\n")}}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("unchecked = \"Decided by its paths alone.\"\nhuman_review = \"never\"\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.Recorded{}, want: 2, wantErr: errors.New("the configuration of the check \"dependency-bump\" has no command, or an empty one"), wantApproval: nil},
		{name: "when Run with review with no findings and a check that needs one not configured then returns 2 naming both", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, checks: change.DirectoryListed{{Name: "dependency-bump", Reading: change.FileContent("command = \"scripts/bump.sh\"\nneeds = [\"build\"]\n")}}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("check = \"dependency-bump\"\nhuman_review = \"never\"\njudge = { exit = { 0 = \"applies\", other = \"workflow-failure\" } }\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.Recorded{}, want: 2, wantErr: errors.New("the check \"dependency-bump\" needs the check \"build\", which is not configured"), wantApproval: nil},
		{name: "when Run with review with no findings whose branch head has no tree then returns 2 with git's error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "", errors.New("exit status 128")
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.Recorded{}, want: 2, wantErr: errors.New("cannot read the tree of the branch head: exit status 128"), wantApproval: nil},
		{name: "when Run with review with no findings whose tree of the branch head is no object id then returns 2", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.Recorded{}, want: 2, wantErr: errors.New("git gave no tree of the branch head: \"\" is not a hex object id of 40 or 64 digits"), wantApproval: nil},
		{name: "when Run with review with no findings whose changes cannot be read then returns 2 with git's error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "", errors.New("exit status 128")
		}, approving: change.Recorded{}, want: 2, wantErr: errors.New("cannot read what changed since the branch was created: exit status 128"), wantApproval: nil},
		{name: "when Run with review with no findings under a never rule whose approval another run recorded first then returns 1", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("unchecked = \"Decided by its paths alone.\"\nhuman_review = \"never\"\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.Preempted{}, want: 1, wantErr: errors.New("another aoni approve or aoni review recorded the approval of this change first; it is in PR"), wantApproval: nil, wantKept: []any{"update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingReview{Review: 0}}},
		{name: "when Run with review with no findings under a never rule whose approval cannot be recorded then returns 2 with the write error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("unchecked = \"Decided by its paths alone.\"\nhuman_review = \"never\"\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: change.RecordFailed{Err: fs.ErrPermission}, want: 2, wantErr: errors.New("cannot record the approval: permission denied"), wantApproval: nil, wantKept: []any{"update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingReview{Review: 0}}},
		{name: "when Run with review with no findings under a never rule whose approval is recorded in no known way then returns 2", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "update-dependencies"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: change.Counted{Entries: 1}, reviews: nil, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": []}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readRules: func(string) change.DirectoryReading {
			return change.DirectoryListed{{Name: "dependency-updates", Reading: change.FileContent("unchecked = \"Decided by its paths alone.\"\nhuman_review = \"never\"\n")}}
		}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, changed: func(change.Known, change.Tree) (string, error) {
			return "go.sum\x00", nil
		}, approving: nil, want: 2, wantErr: errors.New("the approval was not recorded: <nil>"), wantApproval: nil, wantKept: []any{"update-dependencies", "0000 aoni <aoni@example.com> refs/heads/update-dependencies@{1700000000 +0000} branch: Created from master", change.KeepingReview{Review: 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			approvals := map[change.ReviewIndex]change.Approval{}
			reviews := tt.reviews
			resolutions := map[change.ReviewIndex][][]byte{}
			held, unheld := false, false
			open := func(_ string, _ string, creation change.Known) ledger.Ledger {
				return ledger.Ledger{
					Name: creation.Entry,
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Hold: func() change.Holding {
						held = true
						return change.Held{Release: func() error {
							held = false
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return tt.decisions
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked: func() change.Count {
						return change.Counted{}
					},
					Answered: func() change.Count {
						return change.Counted{}
					},
					Stopped: func() change.Count {
						return change.Counted{}
					},
					Directed: func() change.Count {
						return change.Counted{}
					},
					Rounds: func() change.Count {
						return tt.rounds
					},
					Reviewed: func() change.Count {
						return change.Counted{Entries: len(reviews)}
					},
					Findings: func(index change.ReviewIndex) change.LedgerRead {
						return change.Present{Content: reviews[index]}
					},
					Resolved: func(index change.ReviewIndex) change.Count {
						return change.Counted{Entries: len(resolutions[index])}
					},
					Settled: func(index change.ReviewIndex, at change.ResolutionIndex) change.LedgerRead {
						return change.Present{Content: resolutions[index][at]}
					},
					Disputed: func(change.ReviewIndex, change.FindingID) change.LedgerRead {
						return change.Absent{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					Review: func(_ change.ReviewIndex, review change.ReviewRecord) change.Recording {
						unheld = unheld || !held
						content, err := json.Marshal(review)
						reviews = append(reviews, content)
						return change.ParseRecording(err, nil)
					},
					Resolve: func(index change.ReviewIndex, _ change.ResolutionIndex, resolution change.Resolution) change.Recording {
						unheld = unheld || !held
						content, err := json.Marshal(resolution)
						resolutions[index] = append(resolutions[index], content)
						return change.ParseRecording(err, nil)
					},
					Approve: func(review change.ReviewIndex, approval change.Approval) change.Recording {
						unheld = unheld || !held
						if _, recorded := tt.approving.(change.Recorded); recorded {
							approvals[review] = approval
						}
						return tt.approving
					},
				}
			}

			subjects := func(change.Known) (string, error) {
				return tt.subjects, nil
			}

			writtenByChange := func(change.Known, change.Placement) (change.Locating, error) {
				return change.Locating{Saw: tt.saw}, tt.writtenErr
			}

			runs := []string{}
			runCheck := func(root string, command change.Command) (change.Exited, error) {
				runs = append(runs, root, string(command))
				return tt.runCheck(root, command)
			}
			var stderr bytes.Buffer

			var kept []any
			keep := func(branch string, name string, keeping change.Keeping) error {
				kept = append(kept, branch, name, keeping)
				return nil
			}

			readProcess := func(root string) change.ProcessFiles {
				files := change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: tt.checks, Policies: change.DirectoryListed{}}
				if tt.readSettings != nil {
					files.Settings = tt.readSettings(root)
				}
				if tt.readRules != nil {
					files.Rules = tt.readRules(root)
				}
				if tt.checksErr != nil {
					files.Checks = change.DirectoryUnlisted{Err: tt.checksErr}
				}
				return files
			}
			topLevel := func() (string, error) {
				return tt.name, nil
			}
			if tt.topLevel != nil {
				topLevel = tt.topLevel
			}

			got, err := Run(tt.args, tt.head, tt.commonDir, tt.creation, topLevel, nil, tt.headTree, nil, nil, nil, readProcess, open, tt.changed, nil, subjects, writtenByChange, nil, runCheck, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, keep, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.stdin), io.Discard, cmp.Or[io.Writer](tt.stderr, &stderr))

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || !maps.EqualFunc(approvals, tt.wantApproval, func(got, want change.Approval) bool { return reflect.DeepEqual(got, want) }) || fmt.Sprint(runs) != fmt.Sprint(tt.wantRuns) || stderr.String() != tt.wantStderr || !reflect.DeepEqual(kept, tt.wantKept) || held || unheld {
				t.Errorf("got %d, %v, approvals %v, runs %q, stderr %q, kept %v, held after the run %v, recorded while not held %v, want %d, %v, approvals %v, runs %q, stderr %q, kept %v, released, recorded only while held", got, err, approvals, runs, stderr.String(), kept, held, unheld, tt.want, tt.wantErr, tt.wantApproval, tt.wantRuns, tt.wantStderr, tt.wantKept)
			}
		})
	}
}

func TestRunReviewBudget(t *testing.T) {
	tests := []struct {
		wantKept     []any
		name         string
		args         []string
		head         func() (change.Branches, error)
		commonDir    func() (string, error)
		creation     func(string) (change.Creation, error)
		decisions    change.LedgerRead
		stopped      int
		directed     int
		direction    change.LedgerRead
		rounds       int
		reviews      []string
		stdin        string
		topLevel     func() (string, error)
		readSettings func(string) change.SettingsReading
		reviewing    change.Recording
		saw          change.Kept
		written      change.Extent
		since        map[[2]change.Tree]change.Lateness
		sinceErr     error
		stderr       io.Writer
		want         int
		wantErr      error
		wantReviews  []any
		wantStop     []any
		wantStderr   string
	}{
		{name: "when Run with review of no must finding then returns 0 recording it without reading the budget of reviews", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, stdin: `{"findings": [{"severity": "nit", "fix": "f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.max-reviews = 0\n")
		}, reviewing: change.Recorded{}, want: 0, wantReviews: []any{change.ReviewIndex(1), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{change.Nit{Fix: "f"}}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: change.Converging{}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 1}}},
		{name: "when Run with review of a charged must finding within the budget then returns 0 recording it alone", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.review]\nmax-failed-attempts = 1\n")
		}, reviewing: change.Recorded{}, want: 0, wantReviews: []any{change.ReviewIndex(1), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{change.Must{Policy: "functions", At: []change.Place{change.FileLine{File: "a.go", Line: 1, Side: change.NewSide{}}}, Evidence: "e", Fix: "f", Repeats: change.RepeatsNothing{}}}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: change.Converging{}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 1}}},
		{name: "when Run with review of a must finding at a line the change since the kept tree of the latest review adds then returns 0 recording it", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}],"tree":"1111111111111111111111111111111111111111"}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, since: map[[2]change.Tree]change.Lateness{{"1111111111111111111111111111111111111111", "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}: {Since: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("")
		}, reviewing: change.Recorded{}, want: 0, wantReviews: []any{change.ReviewIndex(1), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{change.Must{Policy: "functions", At: []change.Place{change.FileLine{File: "a.go", Line: 1, Side: change.NewSide{}}}, Evidence: "e", Fix: "f", Repeats: change.RepeatsNothing{}}}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: change.Converging{}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 1}}},
		{name: "when Run with review of a must finding at a line the change since the kept tree of the latest review has not touched then returns 1 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}],"tree":"1111111111111111111111111111111111111111"}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("")
		}, reviewing: change.Recorded{}, want: 1, wantErr: errors.New("findings[0].at is late: none of its places is touched by the change since the latest review, which is the lines the diff from the tree the latest review recorded to the tree of the branch head adds, the lines it removes that were in the file when the branch was created, and the commits of the change; a must finding is found in the round its place is shown, or names in repeats the must finding of the latest review it finds left unfixed")},
		{name: "when Run with review of a must finding and what was written since the latest review that cannot be read then returns 2 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}],"tree":"1111111111111111111111111111111111111111"}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, sinceErr: errors.New("cannot diff the change since the latest review: bad object"), stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("")
		}, reviewing: change.Recorded{}, want: 2, wantErr: errors.New("cannot diff the change since the latest review: bad object")},
		{name: "when Run with review of a late must finding with the refusal turned off then returns 0 recording it", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}],"tree":"1111111111111111111111111111111111111111"}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.review.findings]\nno-late-must = false\n")
		}, reviewing: change.Recorded{}, want: 0, wantReviews: []any{change.ReviewIndex(1), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{change.Must{Policy: "functions", At: []change.Place{change.FileLine{File: "a.go", Line: 1, Side: change.NewSide{}}}, Evidence: "e", Fix: "f", Repeats: change.RepeatsNothing{}}}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: change.Converging{}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 1}}},
		{name: "when Run with review of a must finding with a refusal of late must findings that is not a boolean then returns 2 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}],"tree":"1111111111111111111111111111111111111111"}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.review.findings]\nno-late-must = 1\n")
		}, reviewing: change.Recorded{}, want: 2, wantErr: errors.New("[state-machine.review.findings] no-late-must of .shampoo/settings.toml is not a boolean")},
		{name: "when Run with review of a charged must finding beyond the budget then returns 0 recording it diverged naming its policies in the same record", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.review]\nmax-failed-attempts = 0\n")
		}, reviewing: change.Recorded{}, want: 0, wantReviews: []any{change.ReviewIndex(1), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{change.Must{Policy: "functions", At: []change.Place{change.FileLine{File: "a.go", Line: 1, Side: change.NewSide{}}}, Evidence: "e", Fix: "f", Repeats: change.RepeatsNothing{}}}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: change.Diverged{Policies: []string{"functions"}}}}, wantStderr: "the must findings of the reviews did not converge within their budget of 5 reviews and 0 charged reviews; the change is in Stuck, for a human to direct through aoni answer\n", wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 1}}},
		{name: "when Run with review of a must finding after a direction then returns 0 recording it under the direction counting no review before it", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, stopped: 1, directed: 1, direction: change.Present{Content: []byte(`{"answer":"a"}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("[state-machine.review]\nmax-failed-attempts = 0\n")
		}, reviewing: change.Recorded{}, want: 0, wantReviews: []any{change.ReviewIndex(1), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{change.Must{Policy: "functions", At: []change.Place{change.FileLine{File: "a.go", Line: 1, Side: change.NewSide{}}}, Evidence: "e", Fix: "f", Repeats: change.RepeatsNothing{}}}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Direction: 1, Convergence: change.Converging{}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 1}}},
		{name: "when Run with review of a must finding and no root of the repository then returns 2 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 1, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "", errors.New("not a git repository")
		}, want: 2, wantErr: errors.New("cannot find the root of the repository: not a git repository"), wantStderr: "cannot record the version of the process in the telemetry, which changes nothing else: cannot find the root of the repository: not a git repository\n"},
		{name: "when Run with review of a must finding and settings that cannot be read then returns 2 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 1, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileUnread{Err: fs.ErrPermission}
		}, want: 2, wantErr: errors.New("cannot read .shampoo/settings.toml: permission denied")},
		{name: "when Run with review of a must finding and a budget that is not valid then returns 2 recording nothing", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 1, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.max-reviews = 0\n")
		}, want: 2, wantErr: errors.New("[state-machine.review] max-reviews 0 of .shampoo/settings.toml is less than one")},
		{name: "when Run with review beyond the budget that another aoni review recorded first then returns 1 recording no stop", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 1, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.max-reviews = 1\n")
		}, reviewing: change.Preempted{}, want: 1, wantErr: errors.New("another aoni review recorded a review of this change first; its findings stay in the ledger")},
		{name: "when Run with review beyond the budget and an invalid stderr then returns 2 with the write error", args: []string{"review"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting"}, nil
		}, commonDir: func() (string, error) {
			return "/repo/.git", nil
		}, creation: func(string) (change.Creation, error) {
			return change.Known{Entry: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"}, nil
		}, decisions: change.Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, rounds: 2, reviews: []string{`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`}, saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, written: change.Extent{Lines: change.Lines{{File: "a.go", Line: 1, Side: change.NewSide{}}: {}}}, stdin: `{"findings": [{"severity":"must","policy":"functions","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"}]}`, topLevel: func() (string, error) {
			return "/repo", nil
		}, readSettings: func(string) change.SettingsReading {
			return change.FileContent("state-machine.review.max-reviews = 1\n")
		}, reviewing: change.Recorded{}, stderr: (*os.File)(nil), want: 2, wantErr: errors.New("cannot write that the change is in Stuck: invalid argument"), wantReviews: []any{change.ReviewIndex(1), change.ReviewRecord{Review: change.Review{Findings: []change.Finding{change.Must{Policy: "functions", At: []change.Place{change.FileLine{File: "a.go", Line: 1, Side: change.NewSide{}}}, Evidence: "e", Fix: "f", Repeats: change.RepeatsNothing{}}}}, Saw: change.Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: change.Diverged{Policies: []string{"functions"}}}}, wantKept: []any{"add-greeting", "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", change.KeepingReview{Review: 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reviewed, stopped []any
			held, unheld := false, false
			open := func(_ string, _ string, creation change.Known) ledger.Ledger {
				return ledger.Ledger{
					Name: creation.Entry,
					Threads: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Hold: func() change.Holding {
						held = true
						return change.Held{Release: func() error {
							held = false
							return nil
						}}
					},
					Read: func() change.LedgerRead {
						return tt.decisions
					},
					LegacyDone: func() change.Declaration {
						return change.Undeclared{}
					},
					Asked: func() change.Count {
						return change.Counted{}
					},
					Answered: func() change.Count {
						return change.Counted{}
					},
					Stopped: func() change.Count {
						return change.Counted{Entries: tt.stopped}
					},
					Directed: func() change.Count {
						return change.Counted{Entries: tt.directed}
					},
					Direction: func(change.NextDirection) change.LedgerRead {
						return tt.direction
					},
					Stops: func(change.NextDirection) change.LedgerRead {
						return change.Present{Content: []byte{}}
					},
					Rounds: func() change.Count {
						return change.Counted{Entries: tt.rounds}
					},
					Reviewed: func() change.Count {
						return change.Counted{Entries: len(tt.reviews)}
					},
					Findings: func(index change.ReviewIndex) change.LedgerRead {
						return change.Present{Content: []byte(tt.reviews[index])}
					},
					Resolved: func(change.ReviewIndex) change.Count {
						return change.Counted{}
					},
					Disputed: func(change.ReviewIndex, change.FindingID) change.LedgerRead {
						return change.Absent{}
					},
					LegacyApproval: func() change.LedgerRead {
						return change.Absent{}
					},
					Approval: func(change.ReviewIndex) change.LedgerRead {
						return change.Absent{}
					},
					Review: func(index change.ReviewIndex, review change.ReviewRecord) change.Recording {
						unheld = unheld || !held
						if _, recorded := tt.reviewing.(change.Recorded); recorded {
							reviewed = []any{index, review}
						}
						return tt.reviewing
					},
					Stop: func(direction change.NextDirection) change.Recording {
						unheld = unheld || !held
						stopped = []any{direction}
						return change.Recorded{}
					},
				}
			}
			var buffer bytes.Buffer
			stderr := tt.stderr
			if stderr == nil {
				stderr = &buffer
			}

			var kept []any
			keep := func(branch string, name string, keeping change.Keeping) error {
				kept = append(kept, branch, name, keeping)
				return nil
			}

			writtenByChange := func(_ change.Known, places change.Placement) (change.Locating, error) {
				placed, _ := places.(change.Placed)
				return change.Locating{Saw: tt.saw, Outside: tt.written.Judge(placed)}, nil
			}

			writtenSince := func(_ change.Known, seen change.Kept, written change.Locating) (change.Lateness, error) {
				return tt.since[[2]change.Tree{seen.Tree, written.Saw.Tree}], tt.sinceErr
			}

			readProcess := func(root string) change.ProcessFiles {
				files := change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed([]change.ProcessFile{{Name: "functions", Reading: change.FileContent("review = true\ntext = 'The policy functions.'")}})}
				if tt.readSettings != nil {
					files.Settings = tt.readSettings(root)
				}
				return files
			}
			topLevel := func() (string, error) {
				return tt.name, nil
			}
			if tt.topLevel != nil {
				topLevel = tt.topLevel
			}

			got, err := Run(tt.args, tt.head, tt.commonDir, tt.creation, topLevel, nil, nil, nil, nil, nil, readProcess, open, nil, nil, nil, writtenByChange, writtenSince, nil, nil, func(string, change.ChangeName, change.Happening, ...change.Happening) error { return nil }, func(string, change.ChangeName, change.Seen) (change.Telling, error) { return change.AlreadyTold{}, nil }, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, keep, nil, time.Now, nil, nil, nil, nil, nil, nil, nil, strings.NewReader(tt.stdin), io.Discard, stderr)

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || !reflect.DeepEqual(reviewed, tt.wantReviews) || !reflect.DeepEqual(stopped, tt.wantStop) || buffer.String() != tt.wantStderr || !reflect.DeepEqual(kept, tt.wantKept) || held || unheld {
				t.Errorf("got %d, %v, reviewed %v, stopped %v, stderr %q, kept %v, held after the run %v, recorded while not held %v, want %d, %v, reviewed %v, stopped %v, stderr %q, kept %v, released, recorded only while held", got, err, reviewed, stopped, buffer.String(), kept, held, unheld, tt.want, tt.wantErr, tt.wantReviews, tt.wantStop, tt.wantStderr, tt.wantKept)
			}
		})
	}
}
