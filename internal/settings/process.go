package settings

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

func ReadProcess(root string) change.ProcessFiles {
	return change.ProcessFiles{Settings: readSettings(root), Rules: readDirectory(root, "rules"), Checks: readDirectory(root, "checks"), Policies: readDirectory(root, "policies")}
}

func readSettings(root string) change.SettingsReading {
	content, err := os.ReadFile(filepath.Join(root, ".shampoo", "settings.toml"))
	if errors.Is(err, fs.ErrNotExist) {
		return change.NoFile{}
	}
	if err != nil {
		return change.FileUnread{Err: err}
	}
	return change.FileContent(content)
}

func readDirectory(root string, name string) change.DirectoryReading {
	dir := filepath.Join(root, ".shampoo", name)
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return change.DirectoryUnlisted{Err: err}
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	listed := change.ParseTOMLEntries(names)
	files := make(change.DirectoryListed, 0, len(listed))
	for _, file := range listed {
		content, err := os.ReadFile(filepath.Join(dir, file.File))
		var reading change.FileReading = change.FileContent(content)
		if err != nil {
			reading = change.FileUnread{Err: err}
		}
		files = append(files, change.ProcessFile{Name: file.Name, Reading: reading})
	}
	return files
}
