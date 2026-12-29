//go:build medium

package trunk

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name        string
		gh          string
		path        string
		calls       string
		script      string
		pullRequest change.PullRequestNumber
		method      change.MergeMethod
		wantErr     string
		wantCalls   string
	}{
		{name: "when Merge with a squash then returns no error having merged the pull request by it", gh: "gh", path: "PATH", calls: "gh-calls", script: "#!/bin/sh\necho \"$*\" >> \"$(dirname \"$0\")/gh-calls\"\n", pullRequest: 7, method: change.SquashMerge{}, wantErr: "<nil>", wantCalls: "pr merge 7 --squash\n"},
		{name: "when Merge with a merge commit then returns no error having merged the pull request by it", gh: "gh", path: "PATH", calls: "gh-calls", script: "#!/bin/sh\necho \"$*\" >> \"$(dirname \"$0\")/gh-calls\"\n", pullRequest: 12, method: change.MergeCommit{}, wantErr: "<nil>", wantCalls: "pr merge 12 --merge\n"},
		{name: "when Merge with a merge that gh refuses then returns an error", gh: "gh", path: "PATH", calls: "gh-calls", script: "#!/bin/sh\necho \"$*\" >> \"$(dirname \"$0\")/gh-calls\"\nexit 1\n", pullRequest: 7, method: change.SquashMerge{}, wantErr: "exit status 1", wantCalls: "pr merge 7 --squash\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, tt.gh), []byte(tt.script), os.ModePerm); err != nil {
				t.Fatal(err)
			}
			t.Setenv(tt.path, dir+string(os.PathListSeparator)+os.Getenv(tt.path))

			err := Merge(tt.pullRequest, tt.method)

			calls, readErr := os.ReadFile(filepath.Join(dir, tt.calls))
			if fmt.Sprint(err) != tt.wantErr || readErr != nil || string(calls) != tt.wantCalls {
				t.Errorf("got %v, gh asked %q, %v, want %s, %q, <nil>", err, calls, readErr, tt.wantErr, tt.wantCalls)
			}
		})
	}
}
