package git

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func WorkingTree() (string, error) {
	dir, err := os.MkdirTemp("", "aoni-index-")
	if err != nil {
		return "", err
	}
	file := filepath.Join(dir, "index")
	index := append(os.Environ(), "GIT_INDEX_FILE="+file)
	gitPath := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-path", "index")
	gitPath.Stderr = os.Stderr
	own, err := gitPath.Output()
	if err == nil {
		path := strings.TrimSuffix(string(own), "\n")
		var written fs.FileInfo
		written, err = os.Stat(path)
		var content []byte
		if err == nil {
			content, err = os.ReadFile(path)
		}
		if err == nil {
			err = errors.Join(os.WriteFile(file, content, 0o600), os.Chtimes(file, written.ModTime(), written.ModTime()))
		} else if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
	}
	if err == nil {
		add := exec.Command("git", "add", "--all")
		add.Env = index
		add.Stderr = os.Stderr
		err = add.Run()
	}
	var tree []byte
	if err == nil {
		writeTree := exec.Command("git", "write-tree")
		writeTree.Env = index
		writeTree.Stderr = os.Stderr
		tree, err = writeTree.Output()
	}
	return strings.TrimSuffix(string(tree), "\n"), errors.Join(err, os.RemoveAll(dir))
}
