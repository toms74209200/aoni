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
	commands := map[string]func(ledger.Ledger) (int, error){
		"next": func(changeLedger ledger.Ledger) (int, error) {
			state, err := change.ParseState(changeLedger.Read())
			if err != nil {
				return 2, err
			}
			if err := json.NewEncoder(stdout).Encode(struct {
				State change.State `json:"state"`
			}{state}); err != nil {
				return 2, fmt.Errorf("cannot write the state: %w", err)
			}
			return 0, nil
		},
		"agree": func(changeLedger ledger.Ledger) (int, error) {
			state, err := change.ParseState(changeLedger.Read())
			if err != nil {
				return 2, err
			}
			switch state.(type) {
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
				case change.AlreadyAgreed:
					return 1, errors.New("another aoni agree recorded the scope of this change first; its decisions stay in the ledger")
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record the decisions: %w", r.Err)
				}
				return 2, fmt.Errorf("the decisions were not recorded: %v", recording)
			case change.Editing:
				return 1, errors.New("the scope of this change is already agreed; aoni agree leaves Scoping only")
			}
			return 2, fmt.Errorf("the change is in no state: %v", state)
		},
	}
	command, known := commands[flags.Arg(0)]
	if flags.NArg() != 1 || !known {
		return 2, errors.New("usage: aoni next|agree")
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
			return command(open(dir, h.Name, c))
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
