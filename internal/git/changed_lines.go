package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func ChangedLines(created change.Known) (string, error) {
	diff := exec.Command("git", "diff", "--numstat", string(created.Start), "HEAD", "--")
	diff.Stderr = os.Stderr
	numstat, err := diff.Output()
	return string(numstat), err
}
