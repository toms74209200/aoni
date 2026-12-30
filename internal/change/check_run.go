package change

import (
	"errors"
	"unicode/utf8"
)

type ChangeName struct {
	Branch string
	ID     string
}

type CheckRun struct {
	Started    Instant
	Check      string
	Transition Transition
	End        ShellEnd
	DurationMS int64
}

func ParseCheckRun(check string, transition Transition, exited Exited) (CheckRun, error) {
	if !utf8.ValidString(check) {
		return CheckRun{}, errors.New("the name of the check is no UTF-8, which a record is written in")
	}
	return CheckRun{Started: Instant(exited.Started.UnixMilli()), Check: check, Transition: transition, End: exited.end, DurationMS: exited.Took.Milliseconds()}, nil
}
