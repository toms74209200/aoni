package change

import "fmt"

func ParseLeftScreen(state State, reviews Count, screens func(ReviewIndex) Count, opened func(ReviewIndex, ScreenIndex) LedgerRead) (LastScreen, error) {
	switch state.(type) {
	case HumanReview:
		return NoLastScreen{}, nil
	case Scoping, Editing, Asking, AgentReview, PR, Failing, Overtaken, Merged, Stuck, Abandoned:
		reviewed, err := entries("reviews", reviews)
		if err != nil {
			return nil, err
		}
		return ParseLastScreen(ReviewIndex(reviewed), screens, opened)
	}
	return nil, fmt.Errorf("the change is in no state: %v", state)
}

func LeftScreen(last LastScreen, claim func(RecordedScreen) Recording, stop func(Opened) error) ([]string, error) {
	switch l := last.(type) {
	case NoLastScreen:
		return nil, nil
	case RecordedScreen:
		stopping, err := StopOnce(claim, stop, l)
		if err != nil {
			return nil, err
		}
		switch s := stopping.(type) {
		case StopSkipped:
			return nil, nil
		case StopTried:
			return []string{fmt.Sprintf("the review screen at %s is stopped, as the change has left HumanReview, and what the human wrote there since its last sync is not recorded; the human says it in the conversation if it is still meant", l.Opened.URL)}, nil
		case StopFailed:
			return []string{fmt.Sprintf("the review screen at %s, of the process %d, cannot be stopped (%v), so it still takes what the human writes there, which aoni does not record; close it and say in the conversation what is still meant", l.Opened.URL, l.Opened.Pid, s.Err)}, nil
		}
		return nil, fmt.Errorf("the review screen at %s was stopped in no known way: %v", l.Opened.URL, stopping)
	}
	return nil, fmt.Errorf("the last review screen was found in no known way: %v", last)
}
