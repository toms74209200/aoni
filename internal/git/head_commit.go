package git

import (
	"os"
	"os/exec"
	"strings"
)

func HeadCommit() (string, error) {
	command := exec.Command("git", "rev-parse", "--verify", "HEAD")
	command.Stderr = os.Stderr
	commit, err := command.Output()
	return strings.TrimSuffix(string(commit), "\n"), err
}
