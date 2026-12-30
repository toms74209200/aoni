package sharing

import (
	"context"
	"io"
	"iter"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Received() iter.Seq2[change.Received, error] {
	list := exec.Command("git", "for-each-ref", "--format=%(refname) %(objecttype) %(objectname)", "refs/aoni/telemetry/")
	list.Stderr = os.Stderr
	return change.ParseReceived(list.Output, func(commits string) (io.Reader, error) {
		return show(context.Background(), commits)
	})
}
