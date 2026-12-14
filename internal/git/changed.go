package git

import (
	"os"
	"os/exec"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func Changed(created change.Known, tree change.Tree) (string, error) {
	commit, _, _ := strings.Cut(created.Entry, " ")
	diff := exec.Command("git", "diff", "--name-only", "-z", "--no-renames", commit, string(tree), "--")
	diff.Stderr = os.Stderr
	names, err := diff.Output()
	return string(names), err
}
