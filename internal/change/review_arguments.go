package change

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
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
	resolve := flags.Bool("resolve", false, "settle a finding of the latest review")
	reply := flags.Uint("reply", 0, "reply in a thread of HumanReview")
	dispute := flags.Uint("dispute", 0, "dispute a must finding of the latest review")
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
	case given["dispute"] && *dispute > math.MaxInt:
		return nil, UsageError{fmt.Errorf("usage: aoni review --dispute <id>: the id %d is too large to name a finding", *dispute)}
	case given["dispute"] && *dispute < 1:
		return nil, fmt.Errorf("the id %d names no finding: ids count the findings of the review from 1", *dispute)
	case given["dispute"]:
		return DisputeFinding{ID: FindingID(*dispute)}, nil
	case given["reply"] && (*resolve || flags.NArg() > 0):
		return nil, UsageError{errors.New("usage: aoni review --reply <thread>: a thread is needed, and nothing more")}
	case given["reply"] && *reply > math.MaxInt:
		return nil, UsageError{fmt.Errorf("usage: aoni review --reply <thread>: the thread %d is too large to name a thread", *reply)}
	case given["reply"] && *reply < 1:
		return nil, fmt.Errorf("the thread %d names no thread: threads count from 1", *reply)
	case given["reply"]:
		return ReplyInThread{Thread: ThreadID(*reply)}, nil
	case !*resolve && flags.NArg() == 0:
		return ReadFindings{}, nil
	case !*resolve:
		return nil, UsageError{fmt.Errorf("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: aoni review reads the findings from stdin and takes no argument %q", flags.Arg(0))}
	case flags.NArg() != 2:
		return nil, UsageError{errors.New("usage: aoni review --resolve <id> accepted|declined: an id and a resolution are needed, and nothing more")}
	}
	id, err := strconv.ParseUint(flags.Arg(0), 10, strconv.IntSize-1)
	if err != nil {
		return nil, UsageError{fmt.Errorf("usage: aoni review --resolve <id> accepted|declined: the id %q is not a whole number of 0 or more: %w", flags.Arg(0), err)}
	}
	settled, err := parseSettlement(flags.Arg(1))
	if err != nil {
		return nil, UsageError{fmt.Errorf("usage: aoni review --resolve <id> accepted|declined: %w", err)}
	}
	if id < 1 {
		return nil, fmt.Errorf("the id %d names no finding: ids count the findings of the review from 1", id)
	}
	return ResolveFinding{Resolution: Resolution{ID: FindingID(id), Settlement: settled}}, nil
}
