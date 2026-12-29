package change

type UsedBy string

const (
	UsedByAgent    UsedBy = "agent"
	UsedBySubagent UsedBy = "subagent"
)

//sumtype:decl
type Model interface {
	model()
}

type NamedModel struct {
	Name string
}

type UnnamedModel struct{}

type Parts struct {
	CacheCreation5m *Tally `json:"cache-creation-5m,omitempty"`
	CacheCreation1h *Tally `json:"cache-creation-1h,omitempty"`
	Thinking        *Tally `json:"thinking,omitempty"`
}

type Use struct {
	At     *Instant
	Model  Model
	UsedBy UsedBy
	Tokens Tokens
	Parts  Parts
}

func (NamedModel) model()   {}
func (UnnamedModel) model() {}
