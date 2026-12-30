package change

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"iter"
	"strings"
)

//sumtype:decl
type Object interface {
	object()
}

type Blob struct {
	Content io.Reader
}

type CommitObject struct {
	ID CommitID
}

type OtherObject struct{}

type NoObject struct{}

func (Blob) object()         {}
func (CommitObject) object() {}
func (OtherObject) object()  {}
func (NoObject) object()     {}

func (b Blob) Lines() iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		reading := bufio.NewReader(b.Content)
		for {
			line, err := reading.ReadBytes('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				yield(nil, err)
				return
			}
			if len(line) == 0 || !yield(line, nil) {
				return
			}
		}
	}
}

func ParseObjects(printed io.Reader) iter.Seq2[Object, error] {
	return func(yield func(Object, error) bool) {
		reading := bufio.NewReader(printed)
		for {
			header, err := reading.ReadString('\n')
			if errors.Is(err, io.EOF) && header == "" {
				return
			}
			if err != nil {
				yield(nil, fmt.Errorf("git told an object no further than %q: %w", header, err))
				return
			}
			if strings.HasSuffix(header, " missing\n") {
				if !yield(NoObject{}, nil) {
					return
				}
				continue
			}
			var kind, name string
			var size int64
			if _, err := fmt.Sscanf(header, "%s %s %d\n", &kind, &name, &size); err != nil {
				yield(nil, fmt.Errorf("git told no object with %q", strings.TrimSuffix(header, "\n")))
				return
			}
			content := &io.LimitedReader{R: reading, N: size}
			var object Object = OtherObject{}
			switch kind {
			case "blob":
				object = Blob{Content: content}
			case "commit":
				id, err := ParseCommitID(name)
				if err != nil {
					yield(nil, fmt.Errorf("git told no commit: %w", err))
					return
				}
				object = CommitObject{ID: id}
			}
			if !yield(object, nil) {
				return
			}
			if _, err := io.CopyN(io.Discard, reading, content.N+1); err != nil {
				yield(nil, fmt.Errorf("git told the object %q in part: %w", name, err))
				return
			}
		}
	}
}
