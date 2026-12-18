package change

import (
	"cmp"
	"errors"
	"slices"
)

type stage int

const (
	stageField stage = iota
	stageStray
	stageOutside
	stageRepeats
	stageLate
)

type order struct {
	finding int
	stage   stage
	rank    int
	item    int
}

type violation struct {
	order order
	err   error
}

type Violations []violation

type spot struct {
	index int
	place Place
}

type spots struct {
	finding int
	field   string
	places  []spot
}

type Gathering struct {
	findings   []Finding
	violations Violations
	texts      []said
	judged     []spots
	fresh      []spots
	named      []said
	graded     []said
	Musts      Musts
}

//sumtype:decl
type Placement interface {
	placement()
}

type Unplaced struct{}

type Placed struct {
	judged []spots
	fresh  []spots
}

func (Unplaced) placement() {}
func (Placed) placement()   {}

func (v Violations) Err() error {
	sorted := slices.Clone(v)
	slices.SortStableFunc(sorted, func(a, b violation) int {
		return cmp.Or(cmp.Compare(a.order.finding, b.order.finding), cmp.Compare(a.order.stage, b.order.stage), cmp.Compare(a.order.rank, b.order.rank), cmp.Compare(a.order.item, b.order.item))
	})
	errs := make([]error, 0, len(sorted))
	for _, s := range sorted {
		errs = append(errs, s.err)
	}
	return errors.Join(errs...)
}

func (g Gathering) Words() Wording {
	if len(g.texts) == 0 {
		return Wordless{}
	}
	return Worded{texts: g.texts}
}

func (g Gathering) Places() Placement {
	if len(g.judged) == 0 {
		return Unplaced{}
	}
	return Placed{judged: g.judged, fresh: g.fresh}
}

func (g Gathering) Policies() Naming {
	if len(g.named) == 0 {
		return Unnamed{}
	}
	return Named{policies: g.named}
}

func (g Gathering) Grades() Grading {
	if len(g.graded) == 0 {
		return Ungraded{}
	}
	return Graded{severities: g.graded}
}

func (g Gathering) Judged(judged Violations) (Review, error) {
	if err := slices.Concat(g.violations, judged).Err(); err != nil {
		return Review{}, err
	}
	return Review{Findings: g.findings}, nil
}
