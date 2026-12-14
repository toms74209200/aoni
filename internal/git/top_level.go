package git

import (
	"os"
	"os/exec"
	"strings"
)

func TopLevel() (string, error) {
	command := exec.Command("git", "rev-parse", "--show-toplevel")
	command.Stderr = os.Stderr
	dir, err := command.Output()
	return strings.TrimSuffix(string(dir), "\n"), err
}
