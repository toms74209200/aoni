package change

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
)

//sumtype:decl
type ReviewArguments interface {
	reviewArguments()
}

type ReadFindings struct{}

type ResolveFinding struct {
	Resolution Resolution
}

type ReplyInThread struct {
	Thread ThreadID
}

type DisputeFinding struct {
	ID FindingID
}

func (ReadFindings) reviewArguments()   {}
func (ResolveFinding) reviewArguments() {}
func (ReplyInThread) reviewArguments()  {}
func (DisputeFinding) reviewArguments() {}

type UsageError struct {
	error
}

func ParseReviewArguments(args []string) (ReviewArguments, error) {
	flags := flag.NewFlagSet("aoni review", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	count := func(into *int) func(string) error {
		return func(text string) error {
			parsed, err := strconv.ParseUint(text, 10, strconv.IntSize-1)
			if errors.Is(err, strconv.ErrRange) {
				return fmt.Errorf("%s is too large to name a finding or a thread", text)
			}
			if err != nil {
				return fmt.Errorf("%q is not a whole number of 0 or more", text)
			}
			*into = int(parsed)
			return nil
		}
	}
	resolve := flags.Bool("resolve", false, "settle a finding of the latest review")
	var reply, dispute int
	flags.Func("reply", "reply in a thread of HumanReview", count(&reply))
	flags.Func("dispute", "dispute a must finding of the latest review", count(&dispute))
	if err := flags.Parse(args); err != nil {
		return nil, UsageError{fmt.Errorf("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: %w", err)}
	}
	given := map[string]bool{}
	flags.Visit(func(set *flag.Flag) {
		given[set.Name] = true
	})
	switch {
	case given["dispute"] && (given["reply"] || *resolve || flags.NArg() > 0):
		return nil, UsageError{errors.New("usage: aoni review --dispute <id>: an id is needed, and nothing more")}
	case given["dispute"]:
		found, err := parseFindingID(dispute)
		if err != nil {
			return nil, err
		}
		return DisputeFinding{ID: found}, nil
	case given["reply"] && (*resolve || flags.NArg() > 0):
		return nil, UsageError{errors.New("usage: aoni review --reply <thread>: a thread is needed, and nothing more")}
	case given["reply"] && reply < 1:
		return nil, fmt.Errorf("the thread %d names no thread: threads count from 1", reply)
	case given["reply"]:
		return ReplyInThread{Thread: ThreadID(reply)}, nil
	case !*resolve && flags.NArg() == 0:
		return ReadFindings{}, nil
	case !*resolve:
		return nil, UsageError{fmt.Errorf("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: aoni review reads the findings from stdin and takes no argument %q", flags.Arg(0))}
	case flags.NArg() != 2:
		return nil, UsageError{errors.New("usage: aoni review --resolve <id> accepted|declined: an id and a resolution are needed, and nothing more")}
	}
	var id int
	if err := count(&id)(flags.Arg(0)); err != nil {
		return nil, UsageError{fmt.Errorf("usage: aoni review --resolve <id> accepted|declined: %w", err)}
	}
	settled, err := parseSettlement(flags.Arg(1))
	if err != nil {
		return nil, UsageError{fmt.Errorf("usage: aoni review --resolve <id> accepted|declined: %w", err)}
	}
	found, err := parseFindingID(id)
	if err != nil {
		return nil, err
	}
	return ResolveFinding{Resolution: Resolution{ID: found, Settlement: settled}}, nil
}
