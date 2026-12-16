package change

import "fmt"

//sumtype:decl
type Replacing interface {
	replacing()
}

type ReplacingNone struct{}

type ReplacingRestarted struct {
	Earlier RecordedScreen
}

type ReplacingRound struct {
	Earlier RecordedScreen
}

func (ReplacingNone) replacing()      {}
func (ReplacingRestarted) replacing() {}
func (ReplacingRound) replacing()     {}

func ParseEarlierRound(review ReviewIndex, screens func(ReviewIndex) Count, opened func(ReviewIndex, ScreenIndex) LedgerRead) (Replacing, error) {
	last, err := ParseLastScreen(review, screens, opened)
	if err != nil {
		return nil, err
	}
	switch l := last.(type) {
	case NoLastScreen:
		return ReplacingNone{}, nil
	case RecordedScreen:
		return ReplacingRound{Earlier: l}, nil
	}
	return nil, fmt.Errorf("the last review screen of the earlier rounds was found in no known way: %v", last)
}

func Replaced(replacing Replacing, claim func(RecordedScreen) Recording, answers func(Port) error, signal func(Pid) error, opened Opened) ([]string, error) {
	stop := func(earlier Opened) error {
		if earlier.Port == opened.Port {
			return nil
		}
		return StopScreen(answers, signal)(earlier)
	}
	unstopped := func(earlier Opened, err error) []string {
		return []string{fmt.Sprintf("the earlier review screen at %s, of the process %d, cannot be stopped (%v), so it still takes what the human writes there, which aoni does not record; close it and go on in the new review screen at %s", earlier.URL, earlier.Pid, err, opened.URL)}
	}
	replaced := func(earlier RecordedScreen, stopped []string) ([]string, error) {
		stopping, err := StopOnce(claim, stop, earlier)
		if err != nil {
			return nil, err
		}
		switch s := stopping.(type) {
		case StopSkipped:
			return nil, nil
		case StopTried:
			return stopped, nil
		case StopFailed:
			return unstopped(earlier.Opened, s.Err), nil
		}
		return nil, fmt.Errorf("the earlier review screen at %s was stopped in no known way: %v", earlier.Opened.URL, stopping)
	}
	switch r := replacing.(type) {
	case ReplacingNone:
		return nil, nil
	case ReplacingRestarted:
		return replaced(r.Earlier, nil)
	case ReplacingRound:
		return replaced(r.Earlier, []string{fmt.Sprintf("the review screen of the earlier round at %s is stopped, and what the human wrote there since its last sync is not recorded; the human writes it again in the new review screen at %s if it is still meant", r.Earlier.Opened.URL, opened.URL)})
	}
	return nil, fmt.Errorf("the earlier review screen is replaced in no known way: %v", replacing)
}
