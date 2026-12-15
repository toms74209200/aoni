package git

import (
	"os"
	"os/exec"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func Tree(commit change.Hash) (string, error) {
	command := exec.Command("git", "rev-parse", "--verify", string(commit)+"^{tree}")
	command.Stderr = os.Stderr
	tree, err := command.Output()
	return strings.TrimSuffix(string(tree), "\n"), err
}
