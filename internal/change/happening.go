package change

//sumtype:decl
type Happening interface {
	Happened() Instant
	happening()
}

func (CheckRun) happening()        {}
func (StateEntry) happening()      {}
func (TokenUsage) happening()      {}
func (RecordedReview) happening()  {}
func (SettledFinding) happening()  {}
func (DisputedFinding) happening() {}
func (ThreadTrace) happening()     {}
func (WorkflowRun) happening()     {}
func (ChangeMerge) happening()     {}
func (ProcessVersion) happening()  {}

func (c CheckRun) Happened() Instant        { return c.Started }
func (s StateEntry) Happened() Instant      { return s.Seen }
func (t TokenUsage) Happened() Instant      { return t.Seen }
func (r RecordedReview) Happened() Instant  { return r.At }
func (s SettledFinding) Happened() Instant  { return s.At }
func (d DisputedFinding) Happened() Instant { return d.At }
func (t ThreadTrace) Happened() Instant     { return t.At }
func (w WorkflowRun) Happened() Instant     { return w.Seen }
func (m ChangeMerge) Happened() Instant     { return m.Seen }
func (p ProcessVersion) Happened() Instant  { return p.Seen }
