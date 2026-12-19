package github

import (
	"os"
	"os/exec"
	"strconv"

	"github.com/toms74209200/aoni/internal/change"
)

func Merge(number change.PullRequestNumber, method change.MergeMethod) error {
	command := exec.Command("gh", "pr", "merge", strconv.Itoa(int(number)), method.Flag())
	command.Stderr = os.Stderr
	return command.Run()
}
