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
	entries, err := os.ReadDir(subagents)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("cannot read the subagent transcripts in %q: %w", subagents, err)
	}
	read := change.Transcripts{}
	for _, at := range append(change.SubagentTranscripts(subagents, entries), path) {
		content, err := os.ReadFile(at)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("cannot read the transcript %q: %w", at, err)
		}
		read[at] = content
	}
	return read, nil
}
