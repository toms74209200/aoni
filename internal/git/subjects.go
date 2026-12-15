package git

import (
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Subjects(created change.Known) (string, error) {
	log := exec.Command("git", "log", "--format=%H %s", string(created.Start)+"..HEAD", "--")
	log.Stderr = os.Stderr
	subjects, err := log.Output()
	return string(subjects), err
}
