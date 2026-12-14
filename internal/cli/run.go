package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func Run(args []string, head func() (change.Branches, error), commonDir func() (string, error), creation func(string) (change.Creation, error), open func(string, string, change.Known) ledger.Ledger, stdin io.Reader, stdout io.Writer) (int, error) {
	flags := flag.NewFlagSet("aoni", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args); err != nil {
		return 2, err
	}
	commands := map[string]func(change.Change, ledger.Ledger) (int, error){
		"next": func(current change.Change, _ ledger.Ledger) (int, error) {
			if err := json.NewEncoder(stdout).Encode(struct {
				State change.State `json:"state"`
			}{current.State}); err != nil {
				return 2, fmt.Errorf("cannot write the state: %w", err)
			}
			return 0, nil
		},
		"agree": func(current change.Change, changeLedger ledger.Ledger) (int, error) {
			switch s := current.State.(type) {
			case change.Scoping:
				input, err := io.ReadAll(stdin)
				if err != nil {
					return 2, fmt.Errorf("cannot read the decisions: %w", err)
				}
				decisions, err := change.ParseDecisions(input)
				if err != nil {
					return 1, err
				}
				recording := changeLedger.Record(decisions)
				switch r := recording.(type) {
				case change.Recorded:
					return 0, nil
				case change.Preempted:
					return 1, errors.New("another aoni agree recorded the scope of this change first; its decisions stay in the ledger")
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record the decisions: %w", r.Err)
				}
				return 2, fmt.Errorf("the decisions were not recorded: %v", recording)
			case change.Editing:
				return 1, errors.New("the scope of this change is already agreed; aoni agree leaves Scoping only")
			case change.Asking:
				return 1, fmt.Errorf("a question asked in %s is open; aoni agree waits for aoni answer", s.From)
			}
			return 2, fmt.Errorf("the change is in no state: %v", current.State)
		},
		"ask": func(current change.Change, changeLedger ledger.Ledger) (int, error) {
			switch s := current.State.(type) {
			case change.Scoping, change.Editing:
				input, err := io.ReadAll(stdin)
				if err != nil {
					return 2, fmt.Errorf("cannot read the question: %w", err)
				}
				question, err := change.ParseQuestion(input)
				if err != nil {
					return 1, err
				}
				recording := changeLedger.Ask(current.Answered, question)
				switch r := recording.(type) {
				case change.Recorded:
					return 0, nil
				case change.Preempted:
					return 1, errors.New("another aoni ask recorded a question for this change first; its question stays open")
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record the question: %w", r.Err)
				}
				return 2, fmt.Errorf("the question was not recorded: %v", recording)
			case change.Asking:
				return 1, fmt.Errorf("a question asked in %s is already open; aoni ask waits for aoni answer", s.From)
			}
			return 2, fmt.Errorf("the change is in no state: %v", current.State)
		},
		"answer": func(current change.Change, changeLedger ledger.Ledger) (int, error) {
			switch s := current.State.(type) {
			case change.Asking:
				input, err := io.ReadAll(stdin)
				if err != nil {
					return 2, fmt.Errorf("cannot read the answer: %w", err)
				}
				answer, err := change.ParseAnswer(input)
				if err != nil {
					return 1, err
				}
				recording := changeLedger.Answer(current.Answered, answer)
				switch r := recording.(type) {
				case change.Recorded:
					return 0, nil
				case change.Preempted:
					return 1, errors.New("another aoni answer recorded the answer to this question first; its answer stays in the ledger")
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record the answer: %w", r.Err)
				}
				return 2, fmt.Errorf("the answer was not recorded: %v", recording)
			case change.Scoping, change.Editing:
				return 1, fmt.Errorf("no question is open in %s; aoni answer leaves Asking only", s)
			}
			return 2, fmt.Errorf("the change is in no state: %v", current.State)
		},
	}
	command, known := commands[flags.Arg(0)]
	if flags.NArg() != 1 || !known {
		return 2, errors.New("usage: aoni next|agree|ask|answer")
	}
	branches, err := head()
	if err != nil {
		return 2, fmt.Errorf("cannot read HEAD from git: %w", err)
	}
	var where string
	switch h := change.ParseHead(branches).(type) {
	case change.ChangeBranch:
		dir, err := commonDir()
		if err != nil {
			return 2, fmt.Errorf("cannot find the git directory: %w", err)
		}
		created, err := creation(h.Name)
		if err != nil {
			return 2, fmt.Errorf("cannot read the creation of the branch from its reflog: %w", err)
		}
		switch c := created.(type) {
		case change.Known:
			changeLedger := open(dir, h.Name, c)
			current, err := change.ParseChange(changeLedger.Read(), changeLedger.Asked(), changeLedger.Answered())
			if err != nil {
				return 2, err
			}
			return command(current, changeLedger)
		case change.Lost:
			return 1, fmt.Errorf("the reflog of the branch %q does not hold its creation, so this change cannot be told from an earlier branch of its name: the reflog is disabled (core.logAllRefUpdates) or has expired", h.Name)
		}
		return 2, fmt.Errorf("the creation of the branch %q was not read: %v", h.Name, created)
	case change.DefaultBranch:
		where = fmt.Sprintf("the default branch %q", h.Name)
	case change.Detached:
		where = "a detached HEAD"
	}
	return 1, fmt.Errorf("%s holds no change; switch to the branch of a change", where)
}
