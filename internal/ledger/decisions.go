package ledger

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

func Record(path string, decisions change.Decisions) error {
	data, err := json.Marshal(decisions)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".decisions-*.json")
	if err != nil {
		return err
	}
	_, err = file.Write(append(data, '\n'))
	err = errors.Join(err, file.Close())
	if err == nil {
		err = os.Link(file.Name(), path)
	}
	return errors.Join(err, os.Remove(file.Name()))
}
