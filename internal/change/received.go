package change

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"iter"
)

//sumtype:decl
type Received interface {
	received()
}

type LeftOut struct {
	Ref string
	Why error
}

func (PlacedRecord) received() {}
func (LeftOut) received()      {}

func ParseReceived(list func() ([]byte, error), show func(commits string) (io.Reader, error)) iter.Seq2[Received, error] {
	return func(yield func(Received, error) bool) {
		listed, err := list()
		if err != nil {
			yield(nil, err)
			return
		}
		refs, err := ParseTelemetryRefs(string(listed))
		if err != nil {
			yield(nil, err)
			return
		}
		at := map[CommitID][]string{}
		for _, ref := range refs {
			switch tip := ref.Tip.(type) {
			case AtCommit:
				at[tip.Commit] = append(at[tip.Commit], ref.Name)
			case AtNoCommit:
				if !yield(LeftOut{Ref: ref.Name, Why: errors.New("it points at no commit")}, nil) {
					return
				}
			}
		}
		if len(at) == 0 {
			return
		}
		shown, err := show(refs.Commits())
		if err != nil {
			yield(nil, err)
			return
		}
		unnamed := []string{}
		for object, err := range ParseObjects(shown) {
			if err != nil {
				yield(nil, err)
				return
			}
			switch o := object.(type) {
			case CommitObject:
				unnamed = at[o.ID]
			case OtherObject:
			case NoObject:
				yield(nil, errors.New("git does not have an object of what was received"))
				return
			case Blob:
				lines := bufio.NewReader(o.Content)
				for {
					line, err := lines.ReadBytes('\n')
					if err != nil && !errors.Is(err, io.EOF) {
						yield(nil, err)
						return
					}
					if len(line) == 0 {
						break
					}
					record, err := ParsePlacedRecord(line)
					if err == nil && !yield(record, nil) {
						return
					}
					if err == nil {
						continue
					}
					for _, ref := range unnamed {
						if !yield(LeftOut{Ref: ref, Why: fmt.Errorf("a line in it is no record: %w", err)}, nil) {
							return
						}
					}
					unnamed = nil
				}
			}
		}
	}
}
