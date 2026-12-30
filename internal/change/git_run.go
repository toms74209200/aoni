package change

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
)

//sumtype:decl
type GitRun interface {
	Output() (string, error)
	gitRun()
}

type GitSucceeded struct {
	Printed string
}

type GitExited struct {
	Command string
	Code    int
	Printed string
	Told    string
}

type GitUnfinished struct {
	Err error
}

func (GitSucceeded) gitRun()  {}
func (GitExited) gitRun()     {}
func (GitUnfinished) gitRun() {}

func ParseGitExit(command string, status syscall.WaitStatus, printed string, told string, stopped error) GitRun {
	if status.Signaled() {
		stopped = errors.Join(stopped, fmt.Errorf("signal: %s", status.Signal()))
	}
	if stopped != nil {
		return GitUnfinished{Err: fmt.Errorf("git %s: %w: %s", command, stopped, strings.TrimSpace(told))}
	}
	if status.ExitStatus() == 0 {
		return GitSucceeded{Printed: printed}
	}
	return GitExited{Command: command, Code: status.ExitStatus(), Printed: printed, Told: strings.TrimSpace(told)}
}

func (s GitSucceeded) Output() (string, error) {
	return s.Printed, nil
}

func (e GitExited) Output() (string, error) {
	return "", fmt.Errorf("git %s: exit status %d: %s", e.Command, e.Code, e.Told)
}

func (u GitUnfinished) Output() (string, error) {
	return "", u.Err
}
