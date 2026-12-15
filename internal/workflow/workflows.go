package workflow

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

func Read(root string) ([]change.WorkflowFile, error) {
	dir := filepath.Join(root, ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	workflows := change.ParseWorkflowEntries(names)
	files := make([]change.WorkflowFile, 0, len(workflows))
	for _, workflow := range workflows {
		content, err := os.ReadFile(filepath.Join(dir, string(workflow)))
		if err != nil {
			return nil, err
		}
		files = append(files, change.WorkflowFile{Path: path.Join(".github", "workflows", string(workflow)), Content: content})
	}
	return files, nil
}
