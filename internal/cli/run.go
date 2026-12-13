package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

func Run(args []string, head func() (change.Branches, error), commonDir func() (string, error), readFile func(string) ([]byte, error), stdout io.Writer) (int, error) {
	flags := flag.NewFlagSet("aoni", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args); err != nil {
		return 2, err
	}
	if flags.NArg() != 1 || flags.Arg(0) != "next" {
		return 2, errors.New("usage: aoni next")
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
		state, err := change.ParseState(readFile(filepath.Join(dir, "aoni", "changes", h.Name, "decisions.json")))
		if err != nil {
			return 2, err
		}
		if err := json.NewEncoder(stdout).Encode(struct {
			State change.State `json:"state"`
		}{state}); err != nil {
			return 2, fmt.Errorf("cannot write the state: %w", err)
		}
		return 0, nil
	case change.DefaultBranch:
		where = fmt.Sprintf("the default branch %q", h.Name)
	case change.Detached:
		where = "a detached HEAD"
	}
	return 1, fmt.Errorf("%s holds no change; switch to the branch of a change", where)
}
