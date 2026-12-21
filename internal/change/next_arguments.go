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
	var limit WaitLimit = Unlimited{}
	flags.Func("timeout", "bound the wait", func(text string) error {
		timeout, err := time.ParseDuration(text)
		if err != nil {
			return err
		}
		if timeout <= 0 {
			return fmt.Errorf("%s is not longer than zero", text)
		}
		limit = TimeLimit{After: timeout}
		return nil
	})
	const usage = "usage: aoni next [--wait [--timeout <duration>]]"
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("%s: %w", usage, err)
	}
	switch {
	case flags.NArg() > 0:
		return nil, errors.New(usage + ": aoni next takes no arguments")
	case *wait:
		return CheckUntilSettled{Limit: limit}, nil
	}
	if _, bounded := limit.(TimeLimit); bounded {
		return nil, errors.New(usage + ": --timeout bounds --wait, and is given without it")
	}
	return CheckOnce{}, nil
}
