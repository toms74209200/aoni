package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/toms74209200/aoni/internal/change"
)

func Run(args []string, repository func() error, stdout io.Writer) error {
	flags := flag.NewFlagSet("aoni", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 || flags.Arg(0) != "next" {
		return errors.New("usage: aoni next")
	}
	if err := repository(); err != nil {
		return fmt.Errorf("cannot find the git repository: %w", err)
	}
	return json.NewEncoder(stdout).Encode(struct {
		State change.State `json:"state"`
	}{change.Scoping{}})
}
