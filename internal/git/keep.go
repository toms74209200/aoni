package git

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Keep(branch string, ledger string, keeping change.Keeping) error {
	ref := fmt.Sprintf("refs/aoni/changes/%s/%s/", branch, ledger)
	switch k := keeping.(type) {
	case change.KeepingReview:
		ref += fmt.Sprintf("reviews/%d", k.Review)
	case change.KeepingApproval:
		ref += fmt.Sprintf("approvals/%d", k.Review)
	}
	command := exec.Command("git", "update-ref", ref, "HEAD")
	command.Stderr = os.Stderr
	return command.Run()
}
