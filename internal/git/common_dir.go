package git

import (
	"os"
	"os/exec"
	"strings"
)

func CommonDir() (string, error) {
	command := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	command.Stderr = os.Stderr
	dir, err := command.Output()
	return strings.TrimSuffix(string(dir), "\n"), err
}
