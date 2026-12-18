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

type HelpAsked struct {
	error
}

func ParseReviewArguments(args []string) (ReviewArguments, error) {
	flags := flag.NewFlagSet("aoni review", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	resolve := flags.Bool("resolve", false, "settle a finding of the latest review")
	reply := flags.Int("reply", 0, "reply in a thread of HumanReview")
	dispute := flags.Int("dispute", 0, "dispute a must finding of the latest review")
	err := flags.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return nil, HelpAsked{fmt.Errorf("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: %w", err)}
	}
	if err != nil {
		return nil, fmt.Errorf("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: %w", err)
	}
	given := map[string]bool{}
	flags.Visit(func(set *flag.Flag) {
		given[set.Name] = true
	})
	switch {
	case given["dispute"] && (given["reply"] || *resolve || flags.NArg() > 0):
		return nil, errors.New("usage: aoni review --dispute <id>: an id is needed, and nothing more")
	case given["dispute"] && *dispute < 1:
		return nil, fmt.Errorf("the id %d names no finding: ids count the findings of the review from 1", *dispute)
	case given["dispute"]:
		return DisputeFinding{ID: FindingID(*dispute)}, nil
	case given["reply"] && (*resolve || flags.NArg() > 0):
		return nil, errors.New("usage: aoni review --reply <thread>: a thread is needed, and nothing more")
	case given["reply"] && *reply < 1:
		return nil, fmt.Errorf("the thread %d names no thread: threads count from 1", *reply)
	case given["reply"]:
		return ReplyInThread{Thread: ThreadID(*reply)}, nil
	case !*resolve && flags.NArg() == 0:
		return ReadFindings{}, nil
	case !*resolve:
		return nil, fmt.Errorf("usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: aoni review reads the findings from stdin and takes no argument %q", flags.Arg(0))
	case flags.NArg() != 2:
		return nil, errors.New("usage: aoni review --resolve <id> accepted|declined: an id and a resolution are needed, and nothing more")
	}
	id, err := strconv.Atoi(flags.Arg(0))
	if err != nil {
		return nil, fmt.Errorf("the id %q is not a number: %w", flags.Arg(0), err)
	}
	resolution, err := resolution(id, flags.Arg(1))
	if err != nil {
		return nil, err
	}
	return ResolveFinding{Resolution: resolution}, nil
}
