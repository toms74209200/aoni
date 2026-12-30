package change

import (
	"fmt"
	"strings"
)

//sumtype:decl
type Pushing interface {
	pushing()
}

type PushTaken struct{}

type RefMoved struct{}

type PushFailed struct {
	Err error
}

func (PushTaken) pushing()  {}
func (RefMoved) pushing()   {}
func (PushFailed) pushing() {}

func ParsePushing(push GitRun) Pushing {
	_, err := push.Output()
	switch p := push.(type) {
	case GitSucceeded:
		return PushTaken{}
	case GitExited:
		for line := range strings.Lines(p.Printed) {
			refused, isRefused := strings.CutPrefix(strings.TrimSuffix(line, "\n"), "!\t")
			if !isRefused {
				continue
			}
			_, why, _ := strings.Cut(refused, "\t")
			if strings.HasPrefix(why, "[rejected] ") {
				return RefMoved{}
			}
			return PushFailed{Err: fmt.Errorf("%w: %s", err, why)}
		}
	case GitUnfinished:
	}
	return PushFailed{Err: err}
}
