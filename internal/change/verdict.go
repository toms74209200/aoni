package change

//sumtype:decl
type Verdict interface {
	verdict()
}

type Unreviewed struct{}

type SentBack struct{}

type Unsettled struct{}

type Clean struct{}

func (Unreviewed) verdict() {}
func (SentBack) verdict()   {}
func (Unsettled) verdict()  {}
func (Clean) verdict()      {}
