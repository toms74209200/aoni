package check

import (
	"errors"
	"os/exec"
	"syscall"
	"time"

	"github.com/toms74209200/aoni/internal/change"
)

func Run(root string, command change.Command) (change.Exited, error) {
	shell := exec.Command("sh", "-c", string(command))
	shell.Dir = root
	start := time.Now()
	output, err := shell.CombinedOutput()
	took := time.Since(start)
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return change.ParseExited(exit.Sys().(syscall.WaitStatus), output, took), nil
	}
	if err != nil {
		return change.Exited{}, err
	}
	return change.ParseExited(0, output, took), nil
}
