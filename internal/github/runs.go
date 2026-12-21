package github

import (
	"os"
	"os/exec"
)

func Runs(branch string) ([]byte, error) {
	command := exec.Command("gh", "run", "list", "--branch", branch, "--limit", "200", "--json", "workflowName,headSha,status,conclusion,url,createdAt,updatedAt")
	command.Stderr = os.Stderr
	return command.Output()
}
