package change

import "strings"

type RemoteHead struct {
	Remote string
	Branch string
}

type RemoteHeads []RemoteHead

func ParseRemoteHeads(remotes string, refs string) RemoteHeads {
	symrefs := map[string]string{}
	for line := range strings.Lines(refs) {
		ref, symref, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		symrefs[ref] = symref
	}
	heads := RemoteHeads{}
	for _, remote := range strings.Fields(remotes) {
		prefix := "refs/remotes/" + remote + "/"
		if branch, ok := strings.CutPrefix(symrefs[prefix+"HEAD"], prefix); ok {
			heads = append(heads, RemoteHead{Remote: remote, Branch: branch})
		}
	}
	return heads
}
