package git

import (
	"os"
	"os/exec"
)

func CurrentBranch() ([]byte, error) {
	command := exec.Command("git", "symbolic-ref", "--short", "HEAD")
	command.Stderr = os.Stderr
	return command.Output()
}
