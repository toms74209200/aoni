//go:build small

package change

import (
	"slices"
	"strconv"
	"testing"
	"testing/quick"
)

func TestParseRemoteHeads(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseRemoteHeads with the HEAD of a remote then returns the remote with the branch it names", property: func(remoteID uint, dir uint, leaf uint) bool {
			remote := strconv.FormatUint(uint64(remoteID), 36)
			branch := strconv.FormatUint(uint64(dir), 36) + "/" + strconv.FormatUint(uint64(leaf), 36)
			refs := "refs/remotes/" + remote + "/HEAD refs/remotes/" + remote + "/" + branch + "\nrefs/remotes/" + remote + "/" + branch + " \n"
			return slices.Equal(ParseRemoteHeads(remote+"\n", refs), RemoteHeads{{Remote: remote, Branch: branch}})
		}},
		{name: "when ParseRemoteHeads with the HEAD of a remote whose name holds a slash then returns the remote with the branch it names", property: func(dir uint, leaf uint) bool {
			branch := strconv.FormatUint(uint64(dir), 36) + "/" + strconv.FormatUint(uint64(leaf), 36)
			refs := "refs/remotes/foo/bar/HEAD refs/remotes/foo/bar/" + branch + "\nrefs/remotes/foo/bar/" + branch + " \n"
			return slices.Equal(ParseRemoteHeads("foo/bar\n", refs), RemoteHeads{{Remote: "foo/bar", Branch: branch}})
		}},
		{name: "when ParseRemoteHeads with the HEADs of two remotes then returns the branch of each in the order of the remotes", property: func(firstID uint, secondID uint, firstBranch uint, secondBranch uint) bool {
			first := strconv.FormatUint(uint64(firstID), 36)
			second := first + strconv.FormatUint(uint64(secondID), 36)
			one, other := strconv.FormatUint(uint64(firstBranch), 36), strconv.FormatUint(uint64(secondBranch), 36)
			refs := "refs/remotes/" + first + "/HEAD refs/remotes/" + first + "/" + one + "\nrefs/remotes/" + second + "/HEAD refs/remotes/" + second + "/" + other + "\n"
			return slices.Equal(ParseRemoteHeads(second+"\n"+first+"\n", refs), RemoteHeads{{Remote: second, Branch: other}, {Remote: first, Branch: one}})
		}},
		{name: "when ParseRemoteHeads with a remote whose HEAD has no ref then returns no branch", property: func(remoteID uint, branchID uint) bool {
			remote := strconv.FormatUint(uint64(remoteID), 36)
			refs := "refs/remotes/" + remote + "/" + strconv.FormatUint(uint64(branchID), 36) + " \n"
			return slices.Equal(ParseRemoteHeads(remote+"\n", refs), RemoteHeads{})
		}},
		{name: "when ParseRemoteHeads with the HEAD under a remote of a longer name then returns no branch", property: func(remoteID uint, subID uint, branchID uint) bool {
			remote := strconv.FormatUint(uint64(remoteID), 36)
			longer := remote + "/" + strconv.FormatUint(uint64(subID), 36)
			refs := "refs/remotes/" + longer + "/HEAD refs/remotes/" + longer + "/" + strconv.FormatUint(uint64(branchID), 36) + "\n"
			return slices.Equal(ParseRemoteHeads(remote+"\n", refs), RemoteHeads{})
		}},
		{name: "when ParseRemoteHeads with a remote HEAD naming the branch of another remote then returns no branch", property: func(remoteID uint, otherID uint, branchID uint) bool {
			remote := strconv.FormatUint(uint64(remoteID), 36)
			other := remote + strconv.FormatUint(uint64(otherID), 36)
			refs := "refs/remotes/" + remote + "/HEAD refs/remotes/" + other + "/" + strconv.FormatUint(uint64(branchID), 36) + "\n"
			return slices.Equal(ParseRemoteHeads(remote+"\n", refs), RemoteHeads{})
		}},
		{name: "when ParseRemoteHeads with no remote then returns no branch", property: func(remoteID uint, branchID uint) bool {
			remote := strconv.FormatUint(uint64(remoteID), 36)
			refs := "refs/remotes/" + remote + "/HEAD refs/remotes/" + remote + "/" + strconv.FormatUint(uint64(branchID), 36) + "\n"
			return slices.Equal(ParseRemoteHeads("", refs), RemoteHeads{})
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
