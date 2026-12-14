package change

//sumtype:decl
type Verdict interface {
	verdict()
}

type Unreviewed struct{}

type Unsettled struct{}

type Clean struct{}

func (Unreviewed) verdict() {}
func (Unsettled) verdict()  {}
func (Clean) verdict()      {}
