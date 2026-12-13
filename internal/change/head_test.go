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
		{name: "when ParseHead with no current branch then returns Detached", property: func(remoteHeads []string) bool {
			return ParseHead(Branches{RemoteHeads: remoteHeads}) == Detached{}
		}},
		{name: "when ParseHead with the branch one of the remote HEADs names then returns DefaultBranch", property: func(first rune, rest string, before []string, after []string) bool {
			branch := string(first) + rest
			remoteHeads := append(append(before, branch), after...)
			return ParseHead(Branches{Current: branch, RemoteHeads: remoteHeads}) == DefaultBranch{Name: branch}
		}},
		{name: "when ParseHead with a branch no remote HEAD names then returns ChangeBranch", property: func(first rune, rest string, others []rune) bool {
			branch := string(first) + rest
			remoteHeads := make([]string, 0, len(others))
			for _, other := range others {
				remoteHeads = append(remoteHeads, branch+string(other))
			}
			return ParseHead(Branches{Current: branch, RemoteHeads: remoteHeads}) == ChangeBranch{}
		}},
		{name: "when ParseHead with a branch and no remote HEAD then returns ChangeBranch", property: func(first rune, rest string) bool {
			return ParseHead(Branches{Current: string(first) + rest}) == ChangeBranch{}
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
