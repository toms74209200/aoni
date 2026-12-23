package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Written(created change.Known, places change.Placement) (change.Locating, error) {
	head := exec.Command("git", "log", "-1", "--no-show-signature", "--format=%H %T", "HEAD", "--")
	head.Stderr = os.Stderr
	return change.ParseLocating(places, head.Output, func(at change.CommitID) ([]byte, error) {
		diff := exec.Command("git", "diff", "--unified=0", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv", "--no-relative", "--src-prefix=a/", "--dst-prefix=b/", string(created.Start), string(at), "--")
		diff.Stderr = os.Stderr
		return diff.Output()
	}, func(at change.CommitID) ([]byte, error) {
		commits := exec.Command("git", "log", "--no-show-signature", "--format=%H %s", string(created.Start)+".."+string(at), "--")
		commits.Stderr = os.Stderr
		return commits.Output()
	})
}
