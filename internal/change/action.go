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

type Continue struct{}

type MergedPR struct{}

func (OpenPR) action()   {}
func (Wait) action()     {}
func (FixPR) action()    {}
func (Continue) action() {}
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

func (Continue) MarshalText() ([]byte, error) {
	return []byte("continue"), nil
}

func (MergedPR) MarshalText() ([]byte, error) {
	return []byte("merged"), nil
}
