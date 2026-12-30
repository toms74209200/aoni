package sharing

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"syscall"

	"github.com/toms74209200/aoni/internal/change"
)

func run(ctx context.Context, command *exec.Cmd) change.GitRun {
	var told bytes.Buffer
	command.Stderr = &told
	printed, err := command.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return change.ParseGitExit(command.Args[1], exit.Sys().(syscall.WaitStatus), string(printed), told.String(), context.Cause(ctx))
	}
	if err != nil {
		return change.GitUnfinished{Err: fmt.Errorf("git %s: %w: %s", command.Args[1], errors.Join(context.Cause(ctx), err), strings.TrimSpace(told.String()))}
	}
	return change.ParseGitExit(command.Args[1], 0, string(printed), told.String(), nil)
}
