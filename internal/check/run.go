package check

import (
	"errors"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Run(root string, command change.Command) (change.Exited, error) {
	shell := exec.Command("sh", "-c", string(command))
	shell.Dir = root
	output, err := shell.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return change.Exited{Code: exit.ExitCode(), Output: output}, nil
	}
	return change.Exited{Output: output}, err
}
