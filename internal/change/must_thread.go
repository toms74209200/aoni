package change

import "encoding/json"

type MustThread struct {
	At      Position `json:"at"`
	Entries []Turn   `json:"entries"`
	Policy  Breaking `json:"policy,omitzero"`
}

func (t *MustThread) UnmarshalJSON(content []byte) error {
	fields, err := parseFields("must thread", content)
	if err != nil {
		return err
	}
	thread := MustThread{Policy: NoPolicy{}}
	if err := parseObject("the must thread", "", "a must thread", fields, map[string]field{
		"at": func(path string, value json.RawMessage) error {
			at, err := parsePosition(path, value)
			thread.At = at
			return err
		},
		"entries": func(path string, value json.RawMessage) error {
			entries, err := parseList(path, value, func(_ string, entry json.RawMessage) (Turn, error) {
				return ParseTurn(entry)
			})
			thread.Entries = entries
			return err
		},
		"policy": policyOf(&thread.Policy),
	}, "policy"); err != nil {
		return err
	}
	*t = thread
	return nil
}
