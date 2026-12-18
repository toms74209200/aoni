package github

import (
	"os"
	"os/exec"
	"strconv"

	"github.com/toms74209200/aoni/internal/change"
)

func Merge(number change.PullRequestNumber, method change.MergeMethod, body change.MergeBody) error {
	command := exec.Command("gh", append([]string{"pr", "merge", strconv.Itoa(int(number)), method.Flag()}, body.Arguments()...)...)
	command.Stderr = os.Stderr
	return command.Run()
}
