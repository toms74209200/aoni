package change

import "encoding"

//sumtype:decl
type Action interface {
	encoding.TextMarshaler
	action()
}

type OpenPR struct{}

type Wait struct{}

func (OpenPR) action() {}
func (Wait) action()   {}

func (OpenPR) MarshalText() ([]byte, error) {
	return []byte("open-pr"), nil
}

func (Wait) MarshalText() ([]byte, error) {
	return []byte("wait"), nil
}
