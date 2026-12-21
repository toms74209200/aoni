package change

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"time"
)

//sumtype:decl
type NextArguments interface {
	nextArguments()
}

type CheckOnce struct{}

type CheckUntilSettled struct {
	Limit WaitLimit
}

func (CheckOnce) nextArguments()         {}
func (CheckUntilSettled) nextArguments() {}

func ParseNextArguments(args []string) (NextArguments, error) {
	flags := flag.NewFlagSet("aoni next", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	wait := flags.Bool("wait", false, "check again while the action is wait")
	timeout := flags.String("timeout", "", "bound the wait")
	const usage = "usage: aoni next [--wait [--timeout <duration>]]"
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("%s: %w", usage, err)
	}
	switch {
	case flags.NArg() > 0:
		return nil, errors.New(usage + ": aoni next takes no arguments")
	case *wait && *timeout == "":
		return CheckUntilSettled{Limit: Unlimited{}}, nil
	case *wait:
		after, err := time.ParseDuration(*timeout)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid value %q for flag -timeout: %w", usage, *timeout, err)
		}
		if after <= 0 {
			return nil, fmt.Errorf("%s: invalid value %q for flag -timeout: %s is not longer than zero", usage, *timeout, *timeout)
		}
		return CheckUntilSettled{Limit: TimeLimit{After: after}}, nil
	case *timeout != "":
		return nil, errors.New(usage + ": --timeout bounds --wait, and is given without it")
	}
	return CheckOnce{}, nil
}
