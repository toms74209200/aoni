package git

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Kept(branch string, ledger string) (change.KeptRefs, error) {
	command := exec.Command("git", "for-each-ref", "--format=%(objectname) %(tree)", fmt.Sprintf("refs/aoni/changes/%s/%s/", branch, ledger))
	command.Stderr = os.Stderr
	kept, err := command.Output()
	return change.KeptRefs(kept), err
}
