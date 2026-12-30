package sharing

import (
	"context"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func Clear(ctx context.Context, commonDir string, remotes []string) change.Clearing {
	list := exec.CommandContext(ctx, "git", "for-each-ref", "--format=%(refname) %(objecttype) %(objectname)", "refs/aoni/telemetry/", "refs/aoni/remotes/")
	list.Stderr = os.Stderr
	return change.ParseClearing(remotes, func() change.Holding {
		return hold(ctx, commonDir, "receive.lock")
	}, list.Output, func(commits string) (io.Reader, error) {
		return show(ctx, commits)
	}, func(updates string) change.GitRun {
		return overNetwork(ctx, strings.NewReader(updates), "update-ref", "--stdin")
	})
}
