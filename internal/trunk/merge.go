package trunk

import (
	"os"
	"os/exec"
	"strconv"

	"github.com/toms74209200/aoni/internal/change"
)

func Merge(pullRequest change.PullRequestNumber, method change.MergeMethod) error {
	merge := exec.Command("gh", "pr", "merge", strconv.Itoa(int(pullRequest)), method.Flag())
	merge.Stderr = os.Stderr
	return merge.Run()
}
