package change

import "encoding"

//sumtype:decl
type State interface {
	encoding.TextMarshaler
	state()
}

type Scoping struct{}

func (Scoping) state() {}

func (Scoping) MarshalText() ([]byte, error) {
	return []byte("Scoping"), nil
}
