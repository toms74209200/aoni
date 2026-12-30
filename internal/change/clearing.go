package change

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

//sumtype:decl
type Clearing interface {
	clearing()
}

type Cleared struct {
	Lacking []string
}

type ClearingFailed struct {
	Err error
}

func (Cleared) clearing()        {}
func (ClearingFailed) clearing() {}

func ParseClearing(remotes []string, hold func() Holding, list func() ([]byte, error), show func(commits string) (io.Reader, error), update func(updates string) GitRun) Clearing {
	switch holding := hold().(type) {
	case Unheld:
		return ClearingFailed(holding)
	case Held:
		lacking, err := func() ([]string, error) {
			listed, err := list()
			if err != nil {
				return nil, err
			}
			refs, err := ParseTelemetryRefs(string(listed))
			if err != nil {
				return nil, err
			}
			there := map[string]bool{}
			for _, ref := range refs {
				for _, remote := range remotes {
					if name, mirrored := strings.CutPrefix(ref.Name, "refs/aoni/remotes/"+remote+"/"); mirrored {
						there["refs/aoni/telemetry/"+name] = true
					}
				}
			}
			archives, gone := map[string]TelemetryRefs{}, map[string]TelemetryRefs{}
			for _, ref := range refs {
				switch name := ParseTelemetryName(ref.Name).(type) {
				case ArchiveName:
					if there[ref.Name] {
						archives[name.Month] = append(archives[name.Month], ref)
						continue
					}
					gone[name.Month] = append(gone[name.Month], ref)
				case CloneName:
					if !there[ref.Name] {
						gone[name.Month] = append(gone[name.Month], ref)
					}
				case NoMonth:
				}
			}
			lacking, updates := []string{}, strings.Builder{}
			for _, month := range slices.Sorted(maps.Keys(archives)) {
				if len(gone[month]) == 0 {
					continue
				}
				held := make([]map[SharedLine]struct{}, 0, len(archives[month]))
				for _, archive := range archives[month] {
					shown, err := show(TelemetryRefs{archive}.Commits())
					if err != nil {
						return nil, err
					}
					lines := map[SharedLine]struct{}{}
					for line, err := range ParseSharedLines(shown) {
						if err != nil {
							return nil, err
						}
						lines[line] = struct{}{}
					}
					held = append(held, lines)
				}
				for _, ref := range gone[month] {
					shown, err := show(TelemetryRefs{ref}.Commits())
					if err != nil {
						return nil, err
					}
					whole := slices.Clone(held)
					for line, err := range ParseSharedLines(shown) {
						if err != nil {
							return nil, err
						}
						whole = slices.DeleteFunc(whole, func(archive map[SharedLine]struct{}) bool {
							_, holds := archive[line]
							return !holds
						})
					}
					if len(whole) == 0 {
						lacking = append(lacking, ref.Name)
						continue
					}
					switch tip := ref.Tip.(type) {
					case AtCommit:
						fmt.Fprintf(&updates, "delete %s %s\n", ref.Name, tip.Commit)
					case AtNoCommit:
						fmt.Fprintf(&updates, "delete %s\n", ref.Name)
					}
				}
			}
			if updates.Len() == 0 {
				return lacking, nil
			}
			_, err = update(updates.String()).Output()
			return lacking, err
		}()
		if err := errors.Join(err, holding.Release()); err != nil {
			return ClearingFailed{Err: err}
		}
		return Cleared{Lacking: lacking}
	}
	return ClearingFailed{Err: errors.New("the lock of the receiving is neither held nor refused")}
}
