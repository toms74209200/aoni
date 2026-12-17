package change

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

//sumtype:decl
type Cause interface {
	fmt.Stringer
	cause()
}

type FailedRuns struct{}

type Diverged struct {
	Policies []string
}

type OverTime struct {
	Checks []string `json:"checks"`
}

func (FailedRuns) cause() {}
func (Diverged) cause()   {}
func (OverTime) cause()   {}

func (FailedRuns) String() string {
	return "the failed runs of aoni guard task in this change ran over their budget"
}

func (Diverged) String() string {
	return "the must findings of the reviews of this change did not converge within their budget"
}

func (o OverTime) String() string {
	quoted := make([]string, 0, len(o.Checks))
	for _, check := range o.Checks {
		quoted = append(quoted, fmt.Sprintf("%q", check))
	}
	return fmt.Sprintf("the runs of the checks %s in this change reached the stop of their time budget", strings.Join(quoted, ", "))
}

func ParseStop(stop LedgerRead) (Cause, error) {
	var content []byte
	switch s := stop.(type) {
	case Present:
		content = s.Content
	case Absent:
		return nil, errors.New("the ledger is broken: it counts the stop but holds none")
	case Unreadable:
		return nil, fmt.Errorf("cannot read the stop in the ledger: %w", s.Err)
	default:
		return nil, fmt.Errorf("the stop in the ledger was not read: %v", stop)
	}
	if len(content) == 0 {
		return FailedRuns{}, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(content, &fields); err != nil {
		return nil, fmt.Errorf("the ledger is broken: the stop is neither empty nor one JSON object: %w", err)
	}
	if fields == nil {
		return nil, fmt.Errorf("the ledger is broken: the stop is neither empty nor one JSON object: %s", content)
	}
	if _, timed := fields["checks"]; timed {
		var over OverTime
		if err := parseObject("the stop", "", "the stop", fields, map[string]field{
			"checks": func(path string, value json.RawMessage) error {
				checks, err := parseList(path, value, func(path string, input json.RawMessage) (string, error) {
					var check string
					if err := text(&check)(path, input); err != nil {
						return "", err
					}
					return check, nil
				})
				if err != nil {
					return err
				}
				if len(checks) == 0 {
					return fmt.Errorf("%s holds no check", path)
				}
				over.Checks = checks
				return nil
			},
		}); err != nil {
			return nil, fmt.Errorf("the ledger is broken: %w", err)
		}
		return over, nil
	}
	var diverged Diverged
	if err := parseObject("the stop", "", "the stop", fields, divergedFields(&diverged)); err != nil {
		return nil, fmt.Errorf("the ledger is broken: %w", err)
	}
	return diverged, nil
}

func divergedFields(diverged *Diverged) map[string]field {
	return map[string]field{
		"policies": func(path string, value json.RawMessage) error {
			policies, err := parseList(path, value, func(path string, input json.RawMessage) (string, error) {
				var policy string
				if err := text(&policy)(path, input); err != nil {
					return "", err
				}
				return policy, nil
			})
			if err != nil {
				return err
			}
			if len(policies) == 0 {
				return fmt.Errorf("%s holds no policy", path)
			}
			diverged.Policies = policies
			return nil
		},
	}
}
