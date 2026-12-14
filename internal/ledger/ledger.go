package ledger

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

type Ledger struct {
	Read     func() change.LedgerRead
	Asked    func() change.Count
	Answered func() change.Count
	Record   func(change.Decisions) change.Recording
}

func Open(commonDir string, branch string, creation change.Known) Ledger {
	dir := filepath.Join(commonDir, "aoni", "changes", branch, fmt.Sprintf("%x", sha256.Sum256([]byte(creation.Entry))))
	path := filepath.Join(dir, "decisions.json")
	count := func(records string) func() change.Count {
		return func() change.Count {
			entries, err := os.ReadDir(filepath.Join(dir, records))
			if errors.Is(err, fs.ErrNotExist) {
				return change.Counted{}
			}
			if err != nil {
				return change.Uncountable{Err: err}
			}
			return change.Counted{Entries: len(entries)}
		}
	}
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
		Asked:    count("questions"),
		Answered: count("answers"),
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
