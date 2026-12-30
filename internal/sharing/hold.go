package sharing

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/toms74209200/aoni/internal/change"
)

func hold(ctx context.Context, commonDir string, name string) change.Holding {
	path := filepath.Join(commonDir, "aoni", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return change.Unheld{Err: err}
	}
	lock, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return change.Unheld{Err: err}
	}
	held := make(chan error, 2)
	forget := context.AfterFunc(ctx, func() { held <- context.Cause(ctx) })
	defer forget()
	go func() { held <- syscall.Flock(int(lock.Fd()), syscall.LOCK_EX) }()
	err = <-held
	if err != nil {
		return change.Unheld{Err: errors.Join(fmt.Errorf("cannot hold %s: %w", path, err), lock.Close())}
	}
	return change.Held{Release: lock.Close}
}
