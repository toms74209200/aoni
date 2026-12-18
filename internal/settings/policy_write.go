package settings

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/toms74209200/aoni/internal/change"
)

func WritePolicy(root string, policy change.PolicyFile) change.PolicyWriting {
	written := path.Join(".shampoo", "policies", policy.Name+".toml")
	file := filepath.Join(root, filepath.FromSlash(written))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return change.PolicyUnwritten{Path: written, Err: err}
	}
	created, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return change.PolicyKept{Path: written}
	}
	if err != nil {
		return change.PolicyUnwritten{Path: written, Err: err}
	}
	_, err = created.Write(policy.Content)
	if err := errors.Join(err, created.Close()); err != nil {
		return change.PolicyUnwritten{Path: written, Err: errors.Join(err, os.Remove(file))}
	}
	return change.PolicyWritten{Path: written}
}
