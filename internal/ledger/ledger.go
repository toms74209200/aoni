package ledger

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

type Ledger struct {
	Read   func() change.LedgerRead
	Record func(change.Decisions) change.Recording
}

func Open(commonDir string, branch string) Ledger {
	dir := filepath.Join(commonDir, "aoni", "changes", branch)
	path := filepath.Join(dir, "decisions.json")
	return Ledger{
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
		Record: func(decisions change.Decisions) change.Recording {
			data, err := json.Marshal(decisions)
			if err != nil {
				return change.RecordFailed{Err: err}
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return change.RecordFailed{Err: err}
			}
			file, err := os.CreateTemp(dir, ".decisions-*.json")
			if err != nil {
				return change.RecordFailed{Err: err}
			}
			_, err = file.Write(append(data, '\n'))
			err = errors.Join(err, file.Close())
			if err == nil {
				err = os.Link(file.Name(), path)
			}
			return change.ParseRecording(err, os.Remove(file.Name()))
		},
	}
}
