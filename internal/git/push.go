package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Push(branch string) (change.Push, error) {
	remote := exec.Command("git", "for-each-ref", "--format=%(push:remotename)", "refs/heads/"+branch)
	remote.Stderr = os.Stderr
	return change.ParsePush(branch, remote.Output, func(name string) ([]byte, error) {
		url := exec.Command("git", "remote", "get-url", "--push", name)
		url.Stderr = os.Stderr
		return url.Output()
	})
}
