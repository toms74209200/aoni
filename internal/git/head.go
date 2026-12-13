package git

import (
	"os"
	"os/exec"
)

func Head() (string, string, error) {
	branch := exec.Command("git", "branch", "--show-current")
	branch.Stderr = os.Stderr
	current, err := branch.Output()
	if err != nil {
		return "", "", err
	}
	remote := exec.Command("git", "for-each-ref", "--format=%(symref:lstrip=3)", "refs/remotes/origin/HEAD")
	remote.Stderr = os.Stderr
	remoteHead, err := remote.Output()
	return string(current), string(remoteHead), err
}
