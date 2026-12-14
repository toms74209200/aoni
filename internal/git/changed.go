package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Changed(created change.Known, tree change.Tree) (string, error) {
	diff := exec.Command("git", "diff", "--name-only", "-z", "--no-renames", string(created.Start), string(tree), "--")
	diff.Stderr = os.Stderr
	names, err := diff.Output()
	return string(names), err
}
