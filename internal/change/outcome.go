package change

type Exited struct {
	Code   int
	Output []byte
}

//sumtype:decl
type Outcome interface {
	outcome()
}

type Passed struct{}

type Failed struct {
	Output []byte
}

type Misbehaved struct {
	Code   int
	Output []byte
}

func (Passed) outcome()     {}
func (Failed) outcome()     {}
func (Misbehaved) outcome() {}

func ParseExit(exited Exited) Outcome {
	switch exited.Code {
	case 0:
		return Passed{}
	case 1:
		return Failed{Output: exited.Output}
	}
	return Misbehaved(exited)
}
