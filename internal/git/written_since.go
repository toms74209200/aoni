package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func WrittenSince(created change.Known, seen change.Kept, written change.Locating) (change.Lateness, error) {
	since := exec.Command("git", "diff", "--unified=0", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv", "--no-relative", "--src-prefix=a/", "--dst-prefix=b/", string(seen.Tree), string(written.Saw.Tree), "--")
	since.Stderr = os.Stderr
	before := exec.Command("git", "diff", "--unified=0", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv", "--no-relative", "--src-prefix=a/", "--dst-prefix=b/", string(created.Start), string(seen.Tree), "--")
	before.Stderr = os.Stderr
	return change.ParseLateness(since.Output, before.Output)
}
