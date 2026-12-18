package git

import (
	"os"
	"os/exec"
	"strings"
)

func GitDir() (string, error) {
	command := exec.Command("git", "rev-parse", "--absolute-git-dir")
	command.Stderr = os.Stderr
	dir, err := command.Output()
	return strings.TrimSuffix(string(dir), "\n"), err
}
