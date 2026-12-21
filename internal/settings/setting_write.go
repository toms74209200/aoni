package settings

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

func WriteSetting(root string, setting change.Setting) change.SettingWriting {
	var directory, name string
	var content []byte
	switch s := setting.(type) {
	case change.RecommendedPolicy:
		file := s.File()
		directory, name, content = "policies", file.Name, file.Content
	case change.RuleFile:
		directory, name, content = "rules", s.Name, s.Content
	case change.CheckFile:
		directory, name, content = "checks", s.Name, s.Content
	case change.ViewsSettings:
		directory, name, content = "", "settings", s.Content
	}
	written := path.Join(".shampoo", directory, name+".toml")
	file := filepath.Join(root, filepath.FromSlash(written))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return change.SettingUnwritten{Path: written, Err: err}
	}
	created, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return change.SettingKept{Path: written}
	}
	if err != nil {
		return change.SettingUnwritten{Path: written, Err: err}
	}
	_, err = created.Write(content)
	if err := errors.Join(err, created.Close()); err != nil {
		return change.SettingUnwritten{Path: written, Err: errors.Join(err, os.Remove(file))}
	}
	return change.SettingWritten{Path: written}
}
