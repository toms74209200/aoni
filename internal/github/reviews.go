package github

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Reviews(number change.PullRequestNumber) ([]byte, error) {
	command := exec.Command("gh", "api", "--paginate", fmt.Sprintf("repos/{owner}/{repo}/pulls/%d/reviews", number))
	command.Stderr = os.Stderr
	return command.Output()
}
