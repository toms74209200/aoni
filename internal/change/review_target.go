package change

//sumtype:decl
type ReviewTarget interface {
	reviewTarget()
}

type Targeted struct {
	Change  MergedChange
	Earlier []Statistic
}

type Untargeted struct{}

func (Targeted) reviewTarget()   {}
func (Untargeted) reviewTarget() {}

func ParseReviewTarget(earlier []Statistic, review WorkflowReview) ReviewTarget {
	for before := len(earlier) - 1; before >= 0; before-- {
		switch r := earlier[before].(type) {
		case MergedChange:
			switch c := review.Of.(type) {
			case NamedChange:
				if r.Change != c.Change {
					continue
				}
			case UnnamedChange:
			}
			return Targeted{Change: r, Earlier: earlier[:before]}
		case WorkflowReview, HumanDirection:
		}
	}
	return Untargeted{}
}
