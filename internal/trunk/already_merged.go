package trunk

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func AlreadyMerged(branch string, created change.Known, pr change.PR) (change.Decision, error) {
	pushRemote := exec.Command("git", "for-each-ref", "--format=%(push:remotename)", "refs/heads/"+branch)
	pushRemote.Stderr = os.Stderr
	pullRequests := exec.Command("gh", "pr", "list", "--head", branch, "--state", "all", "--json", "state,isCrossRepository,headRepositoryOwner,headRepository,createdAt")
	pullRequests.Stderr = os.Stderr
	return change.ParseAlreadyMerged(branch, created, pr, pushRemote.Output, func(remote string) ([]byte, error) {
		url := exec.Command("git", "remote", "get-url", "--push", remote)
		url.Stderr = os.Stderr
		return url.Output()
	}, pullRequests.Output)
}
