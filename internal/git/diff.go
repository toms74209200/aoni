package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Diff[From change.Hash | change.Tree](from From, tree change.Tree) (string, error) {
	diff := exec.Command("git", "diff", "--unified=0", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv", "--no-relative", "--src-prefix=a/", "--dst-prefix=b/", string(from), string(tree), "--")
	diff.Stderr = os.Stderr
	patch, err := diff.Output()
	return string(patch), err
}
