package check

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func Read(root string) ([]change.CheckFile, error) {
	dir := os.DirFS(filepath.Join(root, ".aoni", "checks"))
	if _, err := fs.ReadDir(dir, "."); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	names, err := fs.Glob(dir, "*.toml")
	if err != nil {
		return nil, err
	}
	files := make([]change.CheckFile, 0, len(names))
	for _, name := range names {
		content, err := fs.ReadFile(dir, name)
		if err != nil {
			return nil, err
		}
		files = append(files, change.CheckFile{Name: strings.TrimSuffix(name, ".toml"), Content: content})
	}
	return files, nil
}
