package settings

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func Read(root string) ([]byte, error) {
	content, err := os.ReadFile(filepath.Join(root, ".shampoo", "settings.toml"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return content, err
}
