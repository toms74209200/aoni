package ledger

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

type Ledger struct {
	Read   func() ([]byte, error)
	Record func(change.Decisions) error
}

func Open(commonDir string, branch string) Ledger {
	dir := filepath.Join(commonDir, "aoni", "changes", branch)
	path := filepath.Join(dir, "decisions.json")
	return Ledger{
		Read: func() ([]byte, error) {
			return os.ReadFile(path)
		},
		Record: func(decisions change.Decisions) error {
			data, err := json.Marshal(decisions)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			file, err := os.CreateTemp(dir, ".decisions-*.json")
			if err != nil {
				return err
			}
			_, err = file.Write(append(data, '\n'))
			err = errors.Join(err, file.Close())
			if err == nil {
				err = os.Link(file.Name(), path)
			}
			return errors.Join(err, os.Remove(file.Name()))
		},
	}
}
