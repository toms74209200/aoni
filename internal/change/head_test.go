//go:build small

package change

import (
	"testing"
	"testing/quick"
)

func TestParseHead(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseHead with no current branch then returns Detached", property: func(remoteHead string) bool {
			return ParseHead("", remoteHead) == Detached{}
		}},
		{name: "when ParseHead with the branch the remote HEAD names then returns DefaultBranch", property: func(first rune, rest string) bool {
			branch := string(first) + rest
			return ParseHead(branch+"\n", branch+"\n") == DefaultBranch{Name: branch}
		}},
		{name: "when ParseHead with a branch other than the remote HEAD names then returns ChangeBranch", property: func(first rune, rest string, other rune) bool {
			branch := string(first) + rest
			return ParseHead(branch+"\n", branch+string(other)+"\n") == ChangeBranch{}
		}},
		{name: "when ParseHead with a branch and no remote HEAD then returns ChangeBranch", property: func(first rune, rest string) bool {
			return ParseHead(string(first)+rest+"\n", "") == ChangeBranch{}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
