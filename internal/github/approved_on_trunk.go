package github

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/toms74209200/aoni/internal/change"
)

func ApprovedOnTrunk(branch string, created change.Known, approval change.Approval, settings func() (change.Settings, error)) (change.State, error) {
	pushRemote := exec.Command("git", "for-each-ref", "--format=%(push:remotename)", "refs/heads/"+branch)
	pushRemote.Stderr = os.Stderr
	pullRequests := exec.Command("gh", "pr", "list", "--head", branch, "--state", "all", "--json", "number,state,isCrossRepository,headRepositoryOwner,headRepository,createdAt,commits,baseRefName,files,mergeable,reviewRequests,author")
	pullRequests.Stderr = os.Stderr
	headCommit := exec.Command("git", "rev-parse", "--verify", "HEAD")
	headCommit.Stderr = os.Stderr
	topLevel := exec.Command("git", "rev-parse", "--show-toplevel")
	topLevel.Stderr = os.Stderr
	runs := exec.Command("gh", "run", "list", "--branch", branch, "--limit", "200", "--json", "workflowName,headSha,status,conclusion,url,createdAt,updatedAt")
	runs.Stderr = os.Stderr
	decision, err := change.ParseMerge(branch, created, approval, pushRemote.Output, func(remote string) ([]byte, error) {
		url := exec.Command("git", "remote", "get-url", "--push", remote)
		url.Stderr = os.Stderr
		return url.Output()
	}, pullRequests.Output, headCommit.Output, func() (fs.FS, error) {
		root, err := topLevel.Output()
		return os.DirFS(strings.TrimSuffix(string(root), "\n")), err
	}, runs.Output, func(pullRequest change.PullRequestNumber) ([]byte, error) {
		reviews := exec.Command("gh", "api", "--paginate", fmt.Sprintf("repos/{owner}/{repo}/pulls/%d/reviews", pullRequest))
		reviews.Stderr = os.Stderr
		return reviews.Output()
	})
	if err != nil {
		return nil, err
	}
	return decision.Settle(branch, settings, time.Now, func(pullRequest change.PullRequestNumber, method change.MergeMethod) error {
		merge := exec.Command("gh", "pr", "merge", strconv.Itoa(int(pullRequest)), method.Flag())
		merge.Stderr = os.Stderr
		return merge.Run()
	})
}
