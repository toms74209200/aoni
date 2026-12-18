package ledger

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/toms74209200/aoni/internal/change"
)

type Offsets struct {
	Hold func() change.Holding
	Read func() change.LedgerRead
	Move func(change.Offsets) error
}

func OpenOffsets(gitDir string) Offsets {
	path := filepath.Join(gitDir, "aoni", "transcripts.json")
	return Offsets{
		Hold: func() change.Holding {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return change.Unheld{Err: err}
			}
			lock, err := os.OpenFile(filepath.Join(filepath.Dir(path), "transcripts.lock"), os.O_CREATE|os.O_RDWR, 0o644)
			if err != nil {
				return change.Unheld{Err: err}
			}
			if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
				return change.Unheld{Err: errors.Join(err, lock.Close())}
			}
			return change.Held{Release: lock.Close}
		},
		Read: func() change.LedgerRead {
			content, err := os.ReadFile(path)
			if errors.Is(err, fs.ErrNotExist) {
				return change.Absent{}
			}
			if err != nil {
				return change.Unreadable{Err: err}
			}
			return change.Present{Content: content}
		},
		Move: func(offsets change.Offsets) error {
			data, err := json.Marshal(offsets)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			file, err := os.CreateTemp(filepath.Dir(path), ".transcripts-*.json")
			if err != nil {
				return err
			}
			_, err = file.Write(append(data, '\n'))
			err = errors.Join(err, file.Close())
			if err == nil {
				err = os.Rename(file.Name(), path)
			}
			if err != nil {
				return errors.Join(err, os.Remove(file.Name()))
			}
			return nil
		},
	}
}
