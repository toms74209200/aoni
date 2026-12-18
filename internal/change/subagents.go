package change

import (
	"io/fs"
	"path/filepath"
	"strings"
)

type Transcripts map[string][]byte

func SubagentTranscripts(dir string, entries []fs.DirEntry) []string {
	paths := []string{}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".jsonl") {
			paths = append(paths, filepath.Join(dir, entry.Name()))
		}
	}
	return paths
}
