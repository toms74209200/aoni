package change

import (
	"encoding"
	"fmt"
)

//sumtype:decl
type State interface {
	encoding.TextMarshaler
	fmt.Stringer
	state()
}

type Scoping struct{}

type Editing struct{}

type Asking struct {
	From State
}

func (Scoping) state() {}
func (Editing) state() {}
func (Asking) state()  {}

func (Scoping) MarshalText() ([]byte, error) {
	return []byte("Scoping"), nil
}

func (Editing) MarshalText() ([]byte, error) {
	return []byte("Editing"), nil
}

func (Asking) MarshalText() ([]byte, error) {
	return []byte("Asking"), nil
}

func (Scoping) String() string {
	return "Scoping"
}

func (Editing) String() string {
	return "Editing"
}

func (Asking) String() string {
	return "Asking"
}
