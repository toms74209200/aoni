package change

import "fmt"

//sumtype:decl
type Replacing interface {
	replacing()
}

type ReplacingNone struct{}

type ReplacingRestarted struct {
	Earlier Opened
}

type ReplacingRound struct {
	Earlier Opened
}

//sumtype:decl
type ScreenStopping interface {
	screenStopping()
}

type ScreenGone struct{}

type ScreenStopped struct{}

type ScreenUnstopped struct {
	Err error
}

func (ReplacingNone) replacing()      {}
func (ReplacingRestarted) replacing() {}
func (ReplacingRound) replacing()     {}

func (ScreenGone) screenStopping()      {}
func (ScreenStopped) screenStopping()   {}
func (ScreenUnstopped) screenStopping() {}

func ParseEarlierRound(review ReviewIndex, screens func(ReviewIndex) Count, opened func(ReviewIndex, ScreenIndex) LedgerRead) (Replacing, error) {
	for earlier := review - 1; earlier >= 0; earlier-- {
		started, err := entries(fmt.Sprintf("review screens of the round of the review %d", earlier), screens(earlier))
		if err != nil {
			return nil, err
		}
		if started == 0 {
			continue
		}
		last := ScreenIndex(started - 1)
		switch r := opened(earlier, last).(type) {
		case Present:
			screen, err := ParseOpened(r.Content)
			if err != nil {
				return nil, fmt.Errorf("the ledger is broken: the review screen %d of the round of the review %d: %w", last, earlier, err)
			}
			return ReplacingRound{Earlier: screen}, nil
		case Absent:
			return nil, fmt.Errorf("the ledger is broken: it holds no review screen %d of the round of the review %d", last, earlier)
		case Unreadable:
			return nil, fmt.Errorf("cannot read the review screen %d of the round of the review %d in the ledger: %w", last, earlier, r.Err)
		}
	}
	return ReplacingNone{}, nil
}

func Replaced(replacing Replacing, stop func(Opened) ScreenStopping, url string) ([]string, error) {
	unstopped := func(earlier Opened, err error) ([]string, error) {
		return []string{fmt.Sprintf("the earlier review screen at %s, of the process %d, cannot be stopped (%v), so it still takes what the human writes there, which aoni does not record; close it and go on in the new review screen at %s", earlier.URL, earlier.Pid, err, url)}, nil
	}
	switch r := replacing.(type) {
	case ReplacingNone:
		return nil, nil
	case ReplacingRestarted:
		switch s := stop(r.Earlier).(type) {
		case ScreenGone, ScreenStopped:
			return nil, nil
		case ScreenUnstopped:
			return unstopped(r.Earlier, s.Err)
		}
		return nil, fmt.Errorf("the earlier review screen at %s was stopped in no known way", r.Earlier.URL)
	case ReplacingRound:
		switch s := stop(r.Earlier).(type) {
		case ScreenGone, ScreenStopped:
			return []string{fmt.Sprintf("the review screen of the earlier round at %s is stopped, and what the human wrote there since its last sync is not recorded; the human writes it again in the new review screen at %s if it is still meant", r.Earlier.URL, url)}, nil
		case ScreenUnstopped:
			return unstopped(r.Earlier, s.Err)
		}
		return nil, fmt.Errorf("the earlier review screen at %s was stopped in no known way", r.Earlier.URL)
	}
	return nil, fmt.Errorf("the earlier review screen is replaced in no known way: %v", replacing)
}
