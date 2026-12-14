package check

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

func ReadRules(root string) ([]change.RuleFile, error) {
	dir := filepath.Join(root, ".shampoo", "rules")
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	rules := change.ParseCheckEntries(names)
	files := make([]change.RuleFile, 0, len(rules))
	for _, rule := range rules {
		content, err := os.ReadFile(filepath.Join(dir, rule.File))
		if err != nil {
			return nil, err
		}
		files = append(files, change.RuleFile{Name: rule.Name, Content: content})
	}
	return files, nil
}
