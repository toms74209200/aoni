package change

import "encoding/json"

type MustThread struct {
	At      Position `json:"at"`
	Entries []Turn   `json:"entries"`
}

type ListedMustThread struct {
	Change string `json:"change"`
	MustThread
}

func (t *MustThread) UnmarshalJSON(content []byte) error {
	fields, err := parseFields("must thread", content)
	if err != nil {
		return err
	}
	thread := MustThread{}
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
	}); err != nil {
		return err
	}
	*t = thread
	return nil
}

func (l ListedMustThread) MarshalJSON() ([]byte, error) {
	classified := unclassified
	for _, entry := range l.Entries {
		switch e := entry.(type) {
		case ThreadAnswer:
			classified.Take(e.Classification)
		case Reply:
			classified.Take(e.Classification)
		case Resolve:
			classified.Take(e.Classification)
		}
	}
	return json.Marshal(struct {
		Change string `json:"change"`
		MustThread
		Policy Breaking `json:"policy,omitzero"`
	}{Change: l.Change, MustThread: l.MustThread, Policy: classified.policy()})
}

func (m Measured) MustThreads(branch string) []ListedMustThread {
	changes := []MergedChange{}
	for _, record := range m.Earlier {
		switch r := record.(type) {
		case MergedChange:
			changes = append(changes, r)
		case WorkflowReview:
			changes = []MergedChange{}
		case HumanDirection:
		}
	}
	changes = append(changes, MergedChange{Change: branch, Listed: m.Listed})
	listed := []ListedMustThread{}
	for _, merged := range changes[len(changes)-min(len(changes), controlWindow):] {
		for _, thread := range merged.Listed {
			listed = append(listed, ListedMustThread{Change: merged.Change, MustThread: thread})
		}
	}
	return listed
}
