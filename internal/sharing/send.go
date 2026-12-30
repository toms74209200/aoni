package sharing

import (
	"context"
	"crypto/rand"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/toms74209200/aoni/internal/change"
)

func Send(ctx context.Context, commonDir string, remote string, since change.Instant, at time.Time, read func(change.Whose) ([]change.Event, error)) change.Delivering {
	writer := rand.Text()
	return change.ParseDelivering(remote, since, at, writer, func() ([]byte, error) {
		list := exec.Command("git", "for-each-ref", "--format=%(refname)%0a%(objectname)%0a%(contents)%00", "refs/aoni/sent/"+remote+"/")
		list.Stderr = os.Stderr
		return list.Output()
	}, read, func() change.Holding {
		return hold(ctx, commonDir, "send.lock")
	}, func(stream string) ([]byte, error) {
		commit := exec.Command("git", "fast-import", "--quiet")
		commit.Stdin = strings.NewReader(stream)
		commit.Stderr = os.Stderr
		return commit.Output()
	}, func(refspec string) change.GitRun {
		return overNetwork(ctx, strings.NewReader(""), "push", "--porcelain", "--no-follow-tags", "--recurse-submodules=no", remote, refspec)
	}, func(updates string) error {
		note := exec.Command("git", "update-ref", "--stdin")
		note.Stdin = strings.NewReader(updates)
		note.Stderr = os.Stderr
		return note.Run()
	})
}
