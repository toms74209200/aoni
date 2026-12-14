package check

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

func Read(root string) ([]change.CheckFile, error) {
	dir := filepath.Join(root, ".shampoo", "checks")
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	checks := change.ParseCheckEntries(names)
	files := make([]change.CheckFile, 0, len(checks))
	for _, check := range checks {
		content, err := os.ReadFile(filepath.Join(dir, check.File))
		if err != nil {
			return nil, err
		}
		files = append(files, change.CheckFile{Name: check.Name, Content: content})
	}
	return files, nil
}
