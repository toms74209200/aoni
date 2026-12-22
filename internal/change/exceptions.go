package change

import (
	"fmt"
	"path/filepath"
	"strings"
)

//sumtype:decl
type Exceptions interface {
	exceptions()
}

type Unexcepted struct{}

type ExceptionsFile struct {
	File  string
	Limit int
}

func (Unexcepted) exceptions()     {}
func (ExceptionsFile) exceptions() {}

type LocalFile string

func parseLocalFile(value any) (LocalFile, bool) {
	file, isText := value.(string)
	return LocalFile(file), isText && filepath.IsLocal(file)
}

func parseExceptions(rule string, fields map[string]any) (Exceptions, error) {
	value, given := fields["exceptions"]
	if !given {
		return Unexcepted{}, nil
	}
	table, isTable := value.(map[string]any)
	if !isTable {
		return nil, fmt.Errorf("the exceptions of the rule %q are %#v, not a table of a file and its limit", rule, value)
	}
	file, local := parseLocalFile(table["file"])
	if !local {
		return nil, fmt.Errorf("the exceptions of the rule %q have the file %#v, not a path inside the repository", rule, table["file"])
	}
	limit, given := table["limit"]
	if !given {
		return ExceptionsFile{File: string(file), Limit: 3}, nil
	}
	whole, integer := limit.(int64)
	if !integer || whole < 0 {
		return nil, fmt.Errorf("the exceptions of the rule %q have the limit %#v, not an integer of 0 or more", rule, limit)
	}
	return ExceptionsFile{File: string(file), Limit: int(whole)}, nil
}

type Written struct {
	Check      string
	Exceptions RuleExceptions
	Read       LedgerRead
}

type Excepting struct {
	Judged   []Judged
	Exceeded []Exceeded
}

type Exceeded struct {
	Rule       string
	File       string
	Exceptions int
	Limit      int
}

func ParseExceptions(written []Written, judged []Judged) (Excepting, error) {
	unwritten := map[string]UnwrittenJudged{}
	excepting := Excepting{Judged: make([]Judged, 0, len(judged)), Exceeded: []Exceeded{}}
	for _, w := range written {
		rule, file := w.Exceptions.Rule, w.Exceptions.Exceptions.File
		switch r := w.Read.(type) {
		case Absent:
			unwritten[rule] = UnwrittenJudged{Check: w.Check, Rule: rule, File: file}
		case Present:
			exceeded := Exceeded{Rule: rule, File: file, Limit: w.Exceptions.Exceptions.Limit}
			for _, line := range strings.Split(string(r.Content), "\n") {
				if strings.TrimSpace(line) != "" {
					exceeded.Exceptions++
				}
			}
			if exceeded.Exceptions > exceeded.Limit {
				excepting.Exceeded = append(excepting.Exceeded, exceeded)
			}
		case Unreadable:
			return Excepting{}, fmt.Errorf("cannot read %q, the exceptions file of the rule %q: %w", file, rule, r.Err)
		default:
			return Excepting{}, fmt.Errorf("%q, the exceptions file of the rule %q, was not read: %v", file, rule, r)
		}
	}
	for _, judging := range judged {
		var rule string
		switch j := judging.(type) {
		case ExitJudged:
			rule = j.Judge.Rule
		case CommandJudged:
			rule = j.Judge.Rule
		case DefaultJudged, UnwrittenJudged, SkippedCheck:
		}
		if u, found := unwritten[rule]; found {
			judging = u
		}
		excepting.Judged = append(excepting.Judged, judging)
	}
	return excepting, nil
}
