package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/toms74209200/aoni/internal/change"
)

func Run(args []string, branch func() ([]byte, error), stdout io.Writer) error {
	flags := flag.NewFlagSet("aoni", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 || flags.Arg(0) != "next" {
		return errors.New("usage: aoni next")
	}
	output, err := branch()
	if err != nil {
		return fmt.Errorf("cannot read the current branch: %w", err)
	}
	current, err := change.ParseBranch(output)
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(struct {
		State change.State `json:"state"`
	}{change.Next(current)})
}
