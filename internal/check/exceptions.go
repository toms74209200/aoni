package check

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

func ClearExceptions(root string, exceptions change.ExceptionsFile) error {
	err := os.Remove(filepath.Join(root, exceptions.File))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func ReadExceptions(root string, exceptions change.ExceptionsFile) change.LedgerRead {
	content, err := os.ReadFile(filepath.Join(root, exceptions.File))
	if errors.Is(err, fs.ErrNotExist) {
		return change.Absent{}
	}
	if err != nil {
		return change.Unreadable{Err: err}
	}
	return change.Present{Content: content}
}
