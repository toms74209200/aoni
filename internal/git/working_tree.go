package git

import (
	"errors"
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
	index := append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(dir, "index"))
	readTree := exec.Command("git", "read-tree", "HEAD")
	readTree.Env = index
	readTree.Stderr = os.Stderr
	err = readTree.Run()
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
