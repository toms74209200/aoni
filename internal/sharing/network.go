package sharing

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/toms74209200/aoni/internal/change"
)

const farewell = 500 * time.Millisecond

func Within(limit time.Duration) (context.Context, context.CancelFunc) {
	uninterrupted, listen := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	limited, stop := context.WithTimeoutCause(uninterrupted, limit-farewell, fmt.Errorf("no answer within %s", limit))
	return limited, func() {
		stop()
		listen()
	}
}

func overNetwork(ctx context.Context, input string, args ...string) change.GitRun {
	command := exec.CommandContext(ctx, "git", args...)
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.Cancel = func() error {
		err := syscall.Kill(-command.Process.Pid, syscall.SIGTERM)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		time.Sleep(farewell / 2)
		killErr := syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		if errors.Is(killErr, syscall.ESRCH) {
			return err
		}
		return errors.Join(err, killErr)
	}
	command.WaitDelay = farewell / 2
	command.Stdin = strings.NewReader(input)
	return run(ctx, command)
}
