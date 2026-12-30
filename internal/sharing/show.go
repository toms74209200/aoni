package sharing

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
)

func show(ctx context.Context, commits string) (io.Reader, error) {
	walk := exec.CommandContext(ctx, "git", "rev-list", "--objects", "--no-object-names", "--in-commit-order", "--no-walk=unsorted", "--stdin")
	walk.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1")
	walk.Stdin = strings.NewReader(commits)
	walk.Stderr = os.Stderr
	walked, err := walk.StdoutPipe()
	if err != nil {
		return nil, err
	}
	objects, printed := io.Pipe()
	read := exec.CommandContext(ctx, "git", "cat-file", "--batch=%(objecttype) %(objectname) %(objectsize)", "--buffer")
	read.Env = walk.Env
	read.Stdin = walked
	read.Stdout = printed
	read.Stderr = os.Stderr
	err = walk.Start()
	if err != nil {
		return nil, err
	}
	err = read.Start()
	if err != nil {
		return nil, errors.Join(err, walked.Close(), walk.Wait())
	}
	go func() { printed.CloseWithError(errors.Join(read.Wait(), walk.Wait())) }()
	return objects, nil
}
