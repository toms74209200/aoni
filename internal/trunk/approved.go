package trunk

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Approved(branch string, created change.Known, approval change.Approval) (change.Decision, change.AttemptsRead, error) {
	pushRemote := exec.Command("git", "for-each-ref", "--format=%(push:remotename)", "refs/heads/"+branch)
	pushRemote.Stderr = os.Stderr
	pullRequests := exec.Command("gh", "pr", "list", "--head", branch, "--state", "all", "--json", "number,state,isCrossRepository,headRepositoryOwner,headRepository,createdAt,commits,baseRefName,files,mergeable,reviewRequests,author")
	pullRequests.Stderr = os.Stderr
	headCommit := exec.Command("git", "rev-parse", "--verify", "HEAD")
	headCommit.Stderr = os.Stderr
	topLevel := exec.Command("git", "rev-parse", "--show-toplevel")
	topLevel.Stderr = os.Stderr
	runs := exec.Command("gh", "run", "list", "--branch", branch, "--limit", "200", "--json", "workflowName,headSha,status,conclusion,url,createdAt,updatedAt,databaseId,startedAt,event")
	runs.Stderr = os.Stderr
	return change.ParseMerge(branch, created, approval, pushRemote.Output, func(remote string) ([]byte, error) {
		url := exec.Command("git", "remote", "get-url", "--push", remote)
		url.Stderr = os.Stderr
		return url.Output()
	}, pullRequests.Output, headCommit.Output, topLevel.Output, os.ReadDir, os.ReadFile, runs.Output, func(pullRequest change.PullRequestNumber) ([]byte, error) {
		reviews := exec.Command("gh", "api", "--paginate", fmt.Sprintf("repos/{owner}/{repo}/pulls/%d/reviews", pullRequest))
		reviews.Stderr = os.Stderr
		return reviews.Output()
	})
}
