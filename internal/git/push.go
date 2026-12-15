package git

import (
	"errors"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Push(branch string) (change.Push, error) {
	ref := exec.Command("git", "for-each-ref", "--format=%(push:remotename)", "refs/heads/"+branch)
	ref.Stderr = os.Stderr
	remote, err := ref.Output()
	push, parseErr := change.ParsePush(string(remote), func(name string) (string, error) {
		getURL := exec.Command("git", "remote", "get-url", "--push", name)
		getURL.Stderr = os.Stderr
		url, err := getURL.Output()
		return string(url), err
	})
	return push, errors.Join(err, parseErr)
}
