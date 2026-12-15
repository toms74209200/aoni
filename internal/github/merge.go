package github

import (
	"os"
	"os/exec"
	"strconv"

	"github.com/toms74209200/aoni/internal/change"
)

func Merge(number change.PullRequestNumber) error {
	command := exec.Command("gh", "pr", "merge", strconv.Itoa(int(number)), "--merge")
	command.Stderr = os.Stderr
	return command.Run()
}
