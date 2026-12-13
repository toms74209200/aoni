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
	remote := exec.Command("git", "remote")
	remote.Stderr = os.Stderr
	remotes, err := remote.Output()
	if err != nil {
		return change.Branches{}, err
	}
	ref := exec.Command("git", "for-each-ref", "--format=%(refname) %(symref)", "refs/remotes/")
	ref.Stderr = os.Stderr
	refs, err := ref.Output()
	return change.Branches{Current: strings.TrimSuffix(string(current), "\n"), RemoteHeads: change.ParseRemoteHeads(string(remotes), string(refs))}, err
}
