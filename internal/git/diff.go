package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Diff(created change.Known, tree change.Tree) (string, error) {
	diff := exec.Command("git", "diff", "--unified=0", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv", "--no-relative", "--src-prefix=a/", "--dst-prefix=b/", string(created.Start), string(tree), "--")
	diff.Stderr = os.Stderr
	patch, err := diff.Output()
	return string(patch), err
}
