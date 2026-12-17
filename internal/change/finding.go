package change

//sumtype:decl
type Finding interface {
	Severity() string
	finding()
}

type Must struct {
	Policy   Word      `json:"policy"`
	At       []Place   `json:"at"`
	Evidence Word      `json:"evidence"`
	Fix      Word      `json:"fix"`
	CausedBy []Place   `json:"caused_by,omitempty"`
	Repeats  FindingID `json:"repeats,omitempty"`
}

type Task struct {
	Title Word   `json:"title"`
	Cases []Word `json:"cases"`
}

type Imo struct {
	Alternative Word `json:"alternative"`
	Tradeoff    Word `json:"tradeoff"`
}

type Nit struct {
	Fix Word `json:"fix"`
}

func (Must) finding() {}
func (Task) finding() {}
func (Imo) finding()  {}
func (Nit) finding()  {}
