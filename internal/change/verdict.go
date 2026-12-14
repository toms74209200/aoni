package change

//sumtype:decl
type Verdict interface {
	verdict()
}

//sumtype:decl
type Awaiting interface {
	Findings() []Listed
	awaiting()
}

type Unreviewed struct{}

type SentBack struct{}

type Unsettled struct {
	Listed []Listed
}

type Clean struct{}

func (Unreviewed) verdict() {}
func (SentBack) verdict()   {}
func (Unsettled) verdict()  {}
func (Clean) verdict()      {}

func (Unreviewed) awaiting() {}
func (Unsettled) awaiting()  {}

func (Unreviewed) Findings() []Listed {
	return []Listed{}
}

func (u Unsettled) Findings() []Listed {
	return u.Listed
}
