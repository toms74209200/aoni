package change

import (
	"errors"
	"fmt"
	"slices"

	"github.com/BurntSushi/toml"
)

type ReviewBudget struct {
	Reviews int
	Charges int
}

//sumtype:decl
type Musts interface {
	musts()
}

type NoMust struct{}

type MustFindings struct {
	First Must
	Rest  []Must
}

//sumtype:decl
type Convergence interface {
	convergence()
}

type Converging struct{}

func (NoMust) musts()       {}
func (MustFindings) musts() {}

func (Converging) convergence() {}
func (Diverged) convergence()   {}

func ParseReviewBudget(settings []byte) (ReviewBudget, error) {
	var fields struct {
		StateMachine struct {
			Review struct {
				MaxReviews        any `toml:"max-reviews"`
				MaxFailedAttempts any `toml:"max-failed-attempts"`
			} `toml:"review"`
		} `toml:"state-machine"`
	}
	fields.StateMachine.Review.MaxReviews = int64(5)
	fields.StateMachine.Review.MaxFailedAttempts = int64(2)
	if _, err := toml.Decode(string(settings), &fields); err != nil {
		return ReviewBudget{}, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review] a table: %w", err)
	}
	reviews, integer := fields.StateMachine.Review.MaxReviews.(int64)
	if !integer {
		return ReviewBudget{}, errors.New("[state-machine.review] max-reviews of .shampoo/settings.toml is not an integer")
	}
	if reviews < 1 {
		return ReviewBudget{}, fmt.Errorf("[state-machine.review] max-reviews %d of .shampoo/settings.toml is less than one", reviews)
	}
	charges, integer := fields.StateMachine.Review.MaxFailedAttempts.(int64)
	if !integer {
		return ReviewBudget{}, errors.New("[state-machine.review] max-failed-attempts of .shampoo/settings.toml is not an integer")
	}
	if charges < 0 {
		return ReviewBudget{}, fmt.Errorf("[state-machine.review] max-failed-attempts %d of .shampoo/settings.toml is negative", charges)
	}
	return ReviewBudget{Reviews: int(reviews), Charges: int(charges)}, nil
}

func ParseMusts(review Review) Musts {
	musts := []Must{}
	for _, finding := range review.Findings {
		switch f := finding.(type) {
		case Must:
			musts = append(musts, f)
		case Task, Imo, Nit:
		}
	}
	if len(musts) == 0 {
		return NoMust{}
	}
	return MustFindings{First: musts[0], Rest: musts[1:]}
}

func Converge(earlier []Review, musts MustFindings, budget ReviewBudget) Convergence {
	counts := make([]int, 0, len(earlier)+1)
	for _, review := range earlier {
		switch m := ParseMusts(review).(type) {
		case NoMust:
			counts = append(counts, 0)
		case MustFindings:
			counts = append(counts, 1+len(m.Rest))
		}
	}
	counts = append(counts, 1+len(musts.Rest))
	charges := 0
	for i := 1; i < len(counts); i++ {
		if counts[i] >= counts[i-1] {
			charges++
		}
	}
	last := len(counts) - 1
	charged := last > 0 && counts[last] >= counts[last-1]
	if len(counts) <= budget.Reviews && (!charged || charges <= budget.Charges) {
		return Converging{}
	}
	policies := []string{}
	for _, must := range append([]Must{musts.First}, musts.Rest...) {
		if !slices.Contains(policies, string(must.Policy)) {
			policies = append(policies, string(must.Policy))
		}
	}
	return Diverged{Policies: policies}
}
