package git

import (
	"errors"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Creation(branch string) (change.Creation, error) {
	log := exec.Command("git", "log", "--walk-reflogs", "--ignore-missing", "--date=raw", "--format=%gD %H %gn <%ge> %gD %gs", "refs/heads/"+branch, "--")
	log.Stderr = os.Stderr
	reflog, err := log.Output()
	creation, parseErr := change.ParseCreation(string(reflog), func(at string) (string, error) {
		revParse := exec.Command("git", "rev-parse", "--verify", "-q", "refs/heads/"+branch+"@{"+at+"}")
		revParse.Stderr = os.Stderr
		value, err := revParse.Output()
		return string(value), err
	})
	return creation, errors.Join(err, parseErr)
}
