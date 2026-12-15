package change

//sumtype:decl
type Finding interface {
	Severity() string
	finding()
}

type Must struct {
	Policy   string    `json:"policy"`
	At       []Place   `json:"at"`
	Evidence string    `json:"evidence"`
	Fix      string    `json:"fix"`
	CausedBy []Place   `json:"caused_by,omitempty"`
	Repeats  FindingID `json:"repeats,omitempty"`
}

type Task struct {
	Title string   `json:"title"`
	Cases []string `json:"cases"`
}

type Imo struct {
	Alternative string `json:"alternative"`
	Tradeoff    string `json:"tradeoff"`
}

type Nit struct {
	Fix string `json:"fix"`
}

func (Must) finding() {}
func (Task) finding() {}
func (Imo) finding()  {}
func (Nit) finding()  {}
