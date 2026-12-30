package change

import (
	"fmt"
	"strings"
)

type TelemetryRef struct {
	Name string
	Tip  Tip
}

type TelemetryRefs []TelemetryRef

//sumtype:decl
type Tip interface {
	tip()
}

type AtCommit struct {
	Commit CommitID
}

type AtNoCommit struct{}

func (AtCommit) tip()   {}
func (AtNoCommit) tip() {}

func ParseTelemetryRefs(listed string) (TelemetryRefs, error) {
	refs := TelemetryRefs{}
	for line := range strings.Lines(listed) {
		name, target, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		ref := TelemetryRef{Name: name, Tip: AtNoCommit{}}
		if commit, ok := strings.CutPrefix(target, "commit "); ok {
			id, err := ParseCommitID(commit)
			if err != nil {
				return nil, fmt.Errorf("git told no commit of the ref %s: %w", name, err)
			}
			ref.Tip = AtCommit{Commit: id}
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

func (r TelemetryRefs) Commits() string {
	var commits strings.Builder
	for _, ref := range r {
		switch tip := ref.Tip.(type) {
		case AtCommit:
			fmt.Fprintln(&commits, tip.Commit)
		case AtNoCommit:
		}
	}
	return commits.String()
}
