package change

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"iter"
)

type SharedLine [sha256.Size]byte

func ParseFiles(shown io.Reader) iter.Seq2[Blob, error] {
	return func(yield func(Blob, error) bool) {
		for object, err := range ParseObjects(shown) {
			if err != nil {
				yield(Blob{}, err)
				return
			}
			switch o := object.(type) {
			case Blob:
				if !yield(o, nil) {
					return
				}
			case NoObject:
				yield(Blob{}, errors.New("git does not have an object of the telemetry"))
				return
			case CommitObject, OtherObject:
			}
		}
	}
}

func ParseSharedLines(shown io.Reader) iter.Seq2[SharedLine, error] {
	return func(yield func(SharedLine, error) bool) {
		for file, err := range ParseFiles(shown) {
			if err != nil {
				yield(SharedLine{}, err)
				return
			}
			for line, err := range file.Lines() {
				if err != nil {
					yield(SharedLine{}, err)
					return
				}
				if !yield(sha256.Sum256(bytes.TrimSuffix(line, []byte("\n"))), nil) {
					return
				}
			}
		}
	}
}
