package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Creation(branch string) (change.Creation, error) {
	command := exec.Command("git", "log", "--walk-reflogs", "--ignore-missing", "--date=raw", "--format=%H %gn <%ge> %gD %gs", "refs/heads/"+branch, "--")
	command.Stderr = os.Stderr
	reflog, err := command.Output()
	return change.ParseCreation(string(reflog)), err
}
