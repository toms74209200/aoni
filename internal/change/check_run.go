package change

import "time"

type ChangeName struct {
	Branch string `json:"branch"`
	ID     string `json:"id"`
}

type EndedBy string

const (
	EndedByExit   EndedBy = "exit"
	EndedBySignal EndedBy = "signal"
)

type CheckRun struct {
	Change     ChangeName
	Started    time.Time
	Check      string
	Transition Transition
	End        ShellEnd
	Took       time.Duration
}

func ParseCheckRun(of ChangeName, check string, transition Transition, exited Exited) CheckRun {
	return CheckRun{Change: of, Started: exited.Started, Check: check, Transition: transition, End: exited.end, Took: exited.Took}
}
