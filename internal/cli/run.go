package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/toms74209200/aoni/internal/change"
)

type OffChangeBranchError struct {
	Where string
}

func (e OffChangeBranchError) Error() string {
	return e.Where + " holds no change; switch to the branch of a change"
}

func Run(args []string, head func() (string, string, error), stdout io.Writer) error {
	flags := flag.NewFlagSet("aoni", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 || flags.Arg(0) != "next" {
		return errors.New("usage: aoni next")
	}
	current, remoteHead, err := head()
	if err != nil {
		return fmt.Errorf("cannot read HEAD from git: %w", err)
	}
	var where string
	switch h := change.ParseHead(current, remoteHead).(type) {
	case change.ChangeBranch:
		return json.NewEncoder(stdout).Encode(struct {
			State change.State `json:"state"`
		}{change.Scoping{}})
	case change.DefaultBranch:
		where = fmt.Sprintf("the default branch %q", h.Name)
	case change.Detached:
		where = "a detached HEAD"
	}
	return OffChangeBranchError{Where: where}
}
