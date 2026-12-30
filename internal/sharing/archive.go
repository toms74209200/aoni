package sharing

import (
	"context"
	"crypto/rand"
	"io"
	"iter"
	"slices"
	"strings"
	"time"

	"github.com/toms74209200/aoni/internal/change"
)

func Archive(ctx context.Context, remote string, at time.Time, open func() (io.ReadWriteCloser, error)) iter.Seq[change.Archiving] {
	push := []string{"push", "--atomic", "--no-follow-tags", "--recurse-submodules=no"}
	return change.ParseArchiving(remote, at, func() change.GitRun {
		return overNetwork(ctx, strings.NewReader(""), "ls-remote", "--refs", remote, "refs/aoni/telemetry/*")
	}, func(refs string) change.GitRun {
		return overNetwork(ctx, strings.NewReader(refs), "fetch", "--quiet", "--no-prune", "--no-tags", "--no-filter", "--no-recurse-submodules", "--no-write-fetch-head", "--no-auto-gc", "--refmap=", "--stdin", remote)
	}, func(objects string) change.GitRun {
		return overNetwork(ctx, strings.NewReader(objects), "cat-file", "--batch-check=%(rest) %(objecttype) %(objectname)")
	}, func(commits string) (io.Reader, error) {
		return show(ctx, commits)
	}, open, func(stream io.Reader) change.GitRun {
		return overNetwork(ctx, stream, "fast-import", "--quiet")
	}, func(arguments []string) change.GitRun {
		return overNetwork(ctx, strings.NewReader(""), slices.Concat(push, arguments)...)
	}, rand.Text)
}
