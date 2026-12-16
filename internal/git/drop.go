package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Drop(branch string, ledger string) change.Dropping {
	listing := exec.Command("git", "for-each-ref", "--format=delete %(refname)", fmt.Sprintf("refs/aoni/changes/%s/%s/", branch, ledger))
	listing.Stderr = os.Stderr
	deletes, err := listing.Output()
	if err != nil {
		return change.DropFailed{Err: err}
	}
	command := exec.Command("git", "update-ref", "--stdin")
	command.Stdin = bytes.NewReader(deletes)
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return change.DropFailed{Err: err}
	}
	return change.Dropped{}
}
