package change

import "encoding"

//sumtype:decl
type Action interface {
	encoding.TextMarshaler
	action()
}

type OpenPR struct{}

type Wait struct{}

type FixPR struct{}

type MergedPR struct{}

func (OpenPR) action()   {}
func (Wait) action()     {}
func (FixPR) action()    {}
func (MergedPR) action() {}

func (OpenPR) MarshalText() ([]byte, error) {
	return []byte("open-pr"), nil
}

func (Wait) MarshalText() ([]byte, error) {
	return []byte("wait"), nil
}

func (FixPR) MarshalText() ([]byte, error) {
	return []byte("fix-pr"), nil
}

func (MergedPR) MarshalText() ([]byte, error) {
	return []byte("merged"), nil
}
