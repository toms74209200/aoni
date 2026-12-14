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

func (ReadFindings) reviewArguments()   {}
func (ResolveFinding) reviewArguments() {}

func ParseReviewArguments(args []string) (ReviewArguments, error) {
	flags := flag.NewFlagSet("aoni review", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	resolve := flags.Bool("resolve", false, "settle a finding of the latest review")
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("usage: aoni review [--resolve <id> accepted|declined]: %w", err)
	}
	switch {
	case !*resolve && flags.NArg() == 0:
		return ReadFindings{}, nil
	case !*resolve:
		return nil, fmt.Errorf("usage: aoni review [--resolve <id> accepted|declined]: aoni review reads the findings from stdin and takes no argument %q", flags.Arg(0))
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
