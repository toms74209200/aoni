package change

import (
	"errors"
	"io/fs"
)

//sumtype:decl
type Recording interface {
	recording()
}

type Recorded struct{}

type AlreadyAgreed struct{}

type RecordFailed struct {
	Err error
}

func (Recorded) recording()      {}
func (AlreadyAgreed) recording() {}
func (RecordFailed) recording()  {}

func ParseRecording(link error, cleanup error) Recording {
	switch {
	case cleanup != nil:
		return RecordFailed{Err: errors.Join(link, cleanup)}
	case link == nil:
		return Recorded{}
	case errors.Is(link, fs.ErrExist):
		return AlreadyAgreed{}
	}
	return RecordFailed{Err: link}
}
