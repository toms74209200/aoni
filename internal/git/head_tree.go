package git

import (
	"os"
	"os/exec"
	"strings"
)

func HeadTree() (string, error) {
	command := exec.Command("git", "rev-parse", "--verify", "HEAD^{tree}")
	command.Stderr = os.Stderr
	tree, err := command.Output()
	return strings.TrimSuffix(string(tree), "\n"), err
}
