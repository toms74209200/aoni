package change

import (
	"fmt"
	"path/filepath"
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

func parseExceptions(rule string, fields map[string]any) (Exceptions, error) {
	value, given := fields["exceptions"]
	if !given {
		return Unexcepted{}, nil
	}
	table, isTable := value.(map[string]any)
	if !isTable {
		return nil, fmt.Errorf("the exceptions of the rule %q are %#v, not a table of a file and its limit", rule, value)
	}
	file, isText := table["file"].(string)
	if !isText || !filepath.IsLocal(file) {
		return nil, fmt.Errorf("the exceptions of the rule %q have the file %#v, not a path inside the repository", rule, table["file"])
	}
	limit, given := table["limit"]
	if !given {
		return ExceptionsFile{File: file, Limit: 3}, nil
	}
	whole, integer := limit.(int64)
	if !integer || whole < 0 {
		return nil, fmt.Errorf("the exceptions of the rule %q have the limit %#v, not an integer of 0 or more", rule, limit)
	}
	return ExceptionsFile{File: file, Limit: int(whole)}, nil
}
