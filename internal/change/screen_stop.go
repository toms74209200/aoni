package change

import "fmt"

//sumtype:decl
type LastScreen interface {
	lastScreen()
}

type NoLastScreen struct{}

type RecordedScreen struct {
	Review ReviewIndex
	Index  ScreenIndex
	Opened Opened
}

func (NoLastScreen) lastScreen()   {}
func (RecordedScreen) lastScreen() {}

//sumtype:decl
type Stopping interface {
	stopping()
}

type StopSkipped struct{}

type StopTried struct{}

type StopFailed struct {
	Err error
}

func (StopSkipped) stopping() {}
func (StopTried) stopping()   {}
func (StopFailed) stopping()  {}

func ParseLastScreen(before ReviewIndex, screens func(ReviewIndex) Count, opened func(ReviewIndex, ScreenIndex) LedgerRead) (LastScreen, error) {
	for earlier := before - 1; earlier >= 0; earlier-- {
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
			return RecordedScreen{Review: earlier, Index: last, Opened: screen}, nil
		case Absent:
			return nil, fmt.Errorf("the ledger is broken: it holds no review screen %d of the round of the review %d", last, earlier)
		case Unreadable:
			return nil, fmt.Errorf("cannot read the review screen %d of the round of the review %d in the ledger: %w", last, earlier, r.Err)
		}
	}
	return NoLastScreen{}, nil
}

func StopScreen(answers func(Port) error, signal func(Pid) error) func(Opened) error {
	return func(screen Opened) error {
		if answers(screen.Port) != nil {
			return nil
		}
		return signal(screen.Pid)
	}
}

func StopOnce(claim func(RecordedScreen) Recording, stop func(Opened) error, screen RecordedScreen) (Stopping, error) {
	claimed := claim(screen)
	switch c := claimed.(type) {
	case Preempted:
		return StopSkipped{}, nil
	case RecordFailed:
		return nil, fmt.Errorf("cannot mark in the ledger that aoni stops the review screen at %s: %w", screen.Opened.URL, c.Err)
	case Recorded:
		if err := stop(screen.Opened); err != nil {
			return StopFailed{Err: err}, nil
		}
		return StopTried{}, nil
	}
	return nil, fmt.Errorf("the stop of the review screen at %s was marked in no known way: %v", screen.Opened.URL, claimed)
}
