package change

//sumtype:decl
type PolicyWriting interface {
	policyWriting()
}

type PolicyWritten struct {
	Path string
}

type PolicyKept struct {
	Path string
}

type PolicyUnwritten struct {
	Path string
	Err  error
}

func (PolicyWritten) policyWriting()   {}
func (PolicyKept) policyWriting()      {}
func (PolicyUnwritten) policyWriting() {}
