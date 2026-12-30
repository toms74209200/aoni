package change

import (
	"fmt"
	"slices"
	"strings"
)

type MirroredRef struct {
	Name  string
	There Tip
	Held  Tip
}

type Mirror struct {
	remote string
	refs   []MirroredRef
	unheld []string
}

func ParseMirror(remote string, listed string) (Mirror, error) {
	refs, err := ParseTelemetryRefs(listed)
	if err != nil {
		return Mirror{}, err
	}
	held := map[string]Tip{}
	for _, ref := range refs {
		held[ref.Name] = ref.Tip
	}
	mirror := Mirror{remote: remote}
	for _, ref := range refs {
		rest, mirrored := strings.CutPrefix(ref.Name, "refs/aoni/remotes/"+remote+"/")
		if !mirrored {
			continue
		}
		name := "refs/aoni/telemetry/" + rest
		tip, both := held[name]
		if !both {
			mirror.unheld = append(mirror.unheld, name)
			continue
		}
		mirror.refs = append(mirror.refs, MirroredRef{Name: name, There: ref.Tip, Held: tip})
	}
	return mirror, nil
}

func (m Mirror) Refspecs() string {
	var refspecs strings.Builder
	fmt.Fprintf(&refspecs, "refs/aoni/remotes/%s/*:refs/aoni/telemetry/*\n", m.remote)
	for _, ref := range m.refs {
		_, archive := ParseTelemetryName(ref.Name).(ArchiveName)
		if ref.Held != Tip(AtNoCommit{}) && ref.There != ref.Held && (archive || ref.There == Tip(AtNoCommit{})) {
			fmt.Fprintf(&refspecs, "^refs/aoni/remotes/%s/%s\n", m.remote, strings.TrimPrefix(ref.Name, "refs/aoni/telemetry/"))
		}
	}
	return refspecs.String()
}

func (m Mirror) Untaken() []string {
	untaken := slices.Clone(m.unheld)
	for _, ref := range m.refs {
		if ref.There != ref.Held {
			untaken = append(untaken, ref.Name)
		}
	}
	return untaken
}
