package git

import (
	"os"
	"os/exec"
)

func Repository() error {
	command := exec.Command("git", "rev-parse", "--git-dir")
	command.Stderr = os.Stderr
	return command.Run()
}
