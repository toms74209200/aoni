package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/toms74209200/aoni/internal/change"
)

func (o outside) policies(arguments []string) (int, error) {
	options := flag.NewFlagSet("aoni policies", flag.ContinueOnError)
	options.SetOutput(io.Discard)
	sessionStart := options.Bool("json", false, "answer the SessionStart hook of Claude Code")
	if err := options.Parse(arguments); err != nil {
		return 2, fmt.Errorf("usage: aoni policies [--json]: %w", err)
	}
	write := map[bool]func(string) error{
		false: func(text string) error {
			_, err := io.WriteString(o.stdout, text)
			return err
		},
		true: func(text string) error {
			type context struct {
				HookEventName     string `json:"hookEventName"`
				AdditionalContext string `json:"additionalContext"`
			}
			return json.NewEncoder(o.stdout).Encode(struct {
				HookSpecificOutput context `json:"hookSpecificOutput"`
				AdditionalContext  string  `json:"additional_context"`
			}{HookSpecificOutput: context{HookEventName: "SessionStart", AdditionalContext: text}, AdditionalContext: text})
		},
	}[*sessionStart]
	if options.NArg() > 0 {
		return 2, fmt.Errorf("usage: aoni policies [--json]: aoni policies takes no argument %q", options.Arg(0))
	}
	root, err := o.topLevel()
	if err != nil {
		return 2, fmt.Errorf("cannot find the root of the repository: %w", err)
	}
	files, err := o.readPolicies(root)
	if err != nil {
		return 2, fmt.Errorf("cannot read the policies: %w", err)
	}
	policies, err := change.ParsePolicies(files)
	if err != nil {
		return 2, err
	}
	if err := write(policies.Text()); err != nil {
		return 2, fmt.Errorf("cannot write the policies: %w", err)
	}
	return 0, nil
}
