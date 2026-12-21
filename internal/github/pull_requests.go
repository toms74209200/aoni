package github

import (
	"os"
	"os/exec"
)

func PullRequests(branch string) ([]byte, error) {
	command := exec.Command("gh", "pr", "list", "--head", branch, "--state", "all", "--json", "number,state,isCrossRepository,headRepositoryOwner,headRepository,createdAt,commits,baseRefName,files,mergeable,reviewRequests,author")
	command.Stderr = os.Stderr
	return command.Output()
}
