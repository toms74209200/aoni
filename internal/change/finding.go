package change

//sumtype:decl
type Finding interface {
	finding()
}

type Must struct {
	Policy   Word       `json:"policy"`
	At       []Place    `json:"at"`
	Evidence Word       `json:"evidence"`
	Fix      Word       `json:"fix"`
	CausedBy []Place    `json:"caused_by,omitempty"`
	Repeats  Repetition `json:"repeats,omitzero"`
}

//sumtype:decl
type Repetition interface {
	IsZero() bool
	repetition()
}

type RepeatsNothing struct{}

type RepeatsUndisputed FindingID

type RepeatsDisputed FindingID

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

func (RepeatsNothing) repetition()    {}
func (RepeatsUndisputed) repetition() {}
func (RepeatsDisputed) repetition()   {}

func (RepeatsNothing) IsZero() bool {
	return true
}

func (RepeatsUndisputed) IsZero() bool {
	return false
}

func (RepeatsDisputed) IsZero() bool {
	return false
}
