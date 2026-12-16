package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func AddedLines(commits change.Commits) (string, error) {
	diff := exec.Command("git", "diff", "--numstat", "-z", "--no-renames", string(commits.From), string(commits.To), "--")
	diff.Stderr = os.Stderr
	numstat, err := diff.Output()
	return string(numstat), err
}
