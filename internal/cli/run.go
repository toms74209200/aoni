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

func Run(args []string, head func() (change.Branches, error), commonDir func() (string, error), open func(string, string) ledger.Ledger, stdin io.Reader, stdout io.Writer) (int, error) {
	flags := flag.NewFlagSet("aoni", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args); err != nil {
		return 2, err
	}
	var changeLedger ledger.Ledger
	commands := map[string]func(change.State) (int, error){
		"next": func(state change.State) (int, error) {
			if err := json.NewEncoder(stdout).Encode(struct {
				State change.State `json:"state"`
			}{state}); err != nil {
				return 2, fmt.Errorf("cannot write the state: %w", err)
			}
			return 0, nil
		},
		"agree": func(state change.State) (int, error) {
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
				if err := changeLedger.Record(decisions); err != nil {
					return 2, fmt.Errorf("cannot record the decisions: %w", err)
				}
				return 0, nil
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
		changeLedger = open(dir, h.Name)
		state, err := change.ParseState(changeLedger.Read())
		if err != nil {
			return 2, err
		}
		return command(state)
	case change.DefaultBranch:
		where = fmt.Sprintf("the default branch %q", h.Name)
	case change.Detached:
		where = "a detached HEAD"
	}
	return 1, fmt.Errorf("%s holds no change; switch to the branch of a change", where)
}
