package cli

//sumtype:decl
type hookAnswer interface{ hookAnswer() }

type letting struct{}

type blocking struct{ reason string }

type showing struct{ message string }

func (letting) hookAnswer()  {}
func (blocking) hookAnswer() {}
func (showing) hookAnswer()  {}
