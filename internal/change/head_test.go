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
		{name: "when ParseHead with no current branch then returns Detached", property: func(remoteHeads []RemoteHead) bool {
			return ParseHead(Branches{RemoteHeads: remoteHeads}) == Detached{}
		}},
		{name: "when ParseHead with the branch one of the remote HEADs names then returns DefaultBranch", property: func(first rune, rest string, remote string, before []RemoteHead, after []RemoteHead) bool {
			branch := string(first) + rest
			remoteHeads := append(append(before, RemoteHead{Remote: remote, Branch: branch}), after...)
			return ParseHead(Branches{Current: branch, RemoteHeads: remoteHeads}) == DefaultBranch{Name: branch}
		}},
		{name: "when ParseHead with a branch no remote HEAD names then returns ChangeBranch naming it", property: func(first rune, rest string, others []rune) bool {
			branch := string(first) + rest
			remoteHeads := make([]RemoteHead, 0, len(others))
			for _, other := range others {
				remoteHeads = append(remoteHeads, RemoteHead{Remote: branch, Branch: branch + string(other)})
			}
			return ParseHead(Branches{Current: branch, RemoteHeads: remoteHeads}) == ChangeBranch{Name: branch}
		}},
		{name: "when ParseHead with a branch and no remote HEAD then returns ChangeBranch naming it", property: func(first rune, rest string) bool {
			branch := string(first) + rest
			return ParseHead(Branches{Current: branch}) == ChangeBranch{Name: branch}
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
