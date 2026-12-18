package transcript

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func Read(path string) (change.Transcripts, error) {
	subagents := filepath.Join(strings.TrimSuffix(path, filepath.Ext(path)), "subagents")
	if _, err := os.ReadDir(subagents); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("cannot read the subagent transcripts in %q: %w", subagents, err)
	}
	names, err := fs.Glob(os.DirFS(subagents), "*.jsonl")
	if err != nil {
		return nil, fmt.Errorf("cannot select the subagent transcripts in %q: %w", subagents, err)
	}
	paths := []string{path}
	for _, name := range names {
		paths = append(paths, filepath.Join(subagents, name))
	}
	read := change.Transcripts{}
	for _, at := range paths {
		content, err := os.ReadFile(at)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("cannot read the transcript %q: %w", at, err)
		}
		read[at] = content
	}
	return read, nil
}
