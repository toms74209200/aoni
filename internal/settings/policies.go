package settings

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func ReadPolicies(root string) ([]change.PolicyFile, error) {
	paths, err := filepath.Glob(filepath.Join(root, ".shampoo", "policies", "*.toml"))
	if err != nil {
		return nil, err
	}
	files := make([]change.PolicyFile, 0, len(paths))
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		files = append(files, change.PolicyFile{Name: strings.TrimSuffix(filepath.Base(path), ".toml"), Content: content})
	}
	return files, nil
}
