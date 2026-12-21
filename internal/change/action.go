package change

import "encoding"

//sumtype:decl
type Action interface {
	encoding.TextMarshaler
	action()
}

type OpenPR struct{}

type Wait struct {
	For Awaited
}

type FixPR struct{}

type Continue struct{}

type MergedPR struct{}

type ToReview struct{}

type HandToHuman struct{}

func (OpenPR) action()      {}
func (Wait) action()        {}
func (FixPR) action()       {}
func (Continue) action()    {}
func (MergedPR) action()    {}
func (ToReview) action()    {}
func (HandToHuman) action() {}

func (OpenPR) MarshalText() ([]byte, error) {
	return []byte("open-pr"), nil
}

func (Wait) MarshalText() ([]byte, error) {
	return []byte("wait"), nil
}

func (FixPR) MarshalText() ([]byte, error) {
	return []byte("fix-pr"), nil
}

func (Continue) MarshalText() ([]byte, error) {
	return []byte("continue"), nil
}

func (MergedPR) MarshalText() ([]byte, error) {
	return []byte("merged"), nil
}

func (ToReview) MarshalText() ([]byte, error) {
	return []byte("review"), nil
}

func (HandToHuman) MarshalText() ([]byte, error) {
	return []byte("hand-to-human"), nil
}

type ReviewWorkflow struct{}

func (ReviewWorkflow) action() {}

func (ReviewWorkflow) MarshalText() ([]byte, error) {
	return []byte("review-workflow"), nil
}

type GuideHuman struct{}

func (GuideHuman) action() {}

func (GuideHuman) MarshalText() ([]byte, error) {
	return []byte("human-review"), nil
}

func (AwaitingReviewers) action() {}

func (AwaitingReviewers) MarshalText() ([]byte, error) {
	return []byte("wait"), nil
}
