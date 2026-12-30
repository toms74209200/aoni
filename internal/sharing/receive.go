package sharing

import (
	"context"
	"os"
	"os/exec"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func Receive(ctx context.Context, commonDir string, remote string) change.Taking {
	mirrored := "refs/aoni/remotes/" + remote + "/"
	return change.ParseTaking(remote, func() change.Holding {
		return hold(ctx, commonDir, "receive.lock")
	}, func(refspec string) error {
		_, err := overNetwork(ctx, strings.NewReader(""), "fetch", "--quiet", "--prune", "--no-tags", "--no-filter", "--no-recurse-submodules", "--no-write-fetch-head", "--no-auto-gc", remote, refspec).Output()
		return err
	}, func() ([]byte, error) {
		list := exec.Command("git", "for-each-ref", "--format=%(refname) %(objecttype) %(objectname)", "refs/aoni/telemetry/", mirrored)
		list.Stderr = os.Stderr
		return list.Output()
	}, func(refspecs string) change.GitRun {
		take := exec.Command("git", "fetch", "--quiet", "--no-prune", "--no-tags", "--no-recurse-submodules", "--no-write-fetch-head", "--no-auto-gc", "--stdin", ".")
		take.Stdin = strings.NewReader(refspecs)
		return run(context.WithoutCancel(ctx), take)
	})
}
