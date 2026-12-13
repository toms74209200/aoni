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
		{name: "when ParseRemoteHeads with the HEAD of a remote then returns the branch it names", property: func(name string) bool {
			branch := strconv.QuoteToASCII(name)
			refs := "refs/remotes/origin/HEAD refs/remotes/origin/" + branch + "\nrefs/remotes/origin/" + branch + " \n"
			return slices.Equal(ParseRemoteHeads("origin\n", refs), RemoteHeads{branch})
		}},
		{name: "when ParseRemoteHeads with the HEAD of a remote whose name holds a slash then returns the branch it names", property: func(name string) bool {
			branch := strconv.QuoteToASCII(name)
			refs := "refs/remotes/foo/bar/HEAD refs/remotes/foo/bar/" + branch + "\nrefs/remotes/foo/bar/" + branch + " \n"
			return slices.Equal(ParseRemoteHeads("foo/bar\n", refs), RemoteHeads{branch})
		}},
		{name: "when ParseRemoteHeads with the HEADs of two remotes then returns the branches they name in the order of the remotes", property: func(first string, second string) bool {
			one, other := strconv.QuoteToASCII(first), strconv.QuoteToASCII(second)
			refs := "refs/remotes/origin/HEAD refs/remotes/origin/" + one + "\nrefs/remotes/upstream/HEAD refs/remotes/upstream/" + other + "\n"
			return slices.Equal(ParseRemoteHeads("upstream\norigin\n", refs), RemoteHeads{other, one})
		}},
		{name: "when ParseRemoteHeads with a remote whose HEAD has no ref then returns no branch", property: func(name string) bool {
			refs := "refs/remotes/origin/" + strconv.QuoteToASCII(name) + " \n"
			return slices.Equal(ParseRemoteHeads("origin\n", refs), RemoteHeads{})
		}},
		{name: "when ParseRemoteHeads with the HEAD under a remote of a longer name then returns no branch", property: func(name string) bool {
			refs := "refs/remotes/foo/bar/HEAD refs/remotes/foo/bar/" + strconv.QuoteToASCII(name) + "\n"
			return slices.Equal(ParseRemoteHeads("foo\n", refs), RemoteHeads{})
		}},
		{name: "when ParseRemoteHeads with a remote HEAD naming the branch of another remote then returns no branch", property: func(name string) bool {
			refs := "refs/remotes/origin/HEAD refs/remotes/upstream/" + strconv.QuoteToASCII(name) + "\n"
			return slices.Equal(ParseRemoteHeads("origin\n", refs), RemoteHeads{})
		}},
		{name: "when ParseRemoteHeads with no remote then returns no branch", property: func(refs string) bool {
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
