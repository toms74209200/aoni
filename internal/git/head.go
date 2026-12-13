package git

import (
	"os"
	"os/exec"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func Head() (change.Branches, error) {
	branch := exec.Command("git", "branch", "--show-current")
	branch.Stderr = os.Stderr
	current, err := branch.Output()
	if err != nil {
		return change.Branches{}, err
	}
	remote := exec.Command("git", "for-each-ref", "--format=%(symref:lstrip=3)", "refs/remotes/origin/HEAD")
	remote.Stderr = os.Stderr
	remoteHead, err := remote.Output()
	return change.Branches{Current: strings.TrimSuffix(string(current), "\n"), RemoteHead: strings.TrimSuffix(string(remoteHead), "\n")}, err
}
