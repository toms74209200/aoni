package change

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

//sumtype:decl
type Latest interface {
	Musts() []FindingID
	Listing() []Listed
	Span(created Tree, head Tree) Span
	Seen() Saw
	latest()
}

//sumtype:decl
type Saw interface {
	saw()
}

type FirstRound struct{}

type ReviewRecord struct {
	Review      Review
	Saw         Saw
	Direction   NextDirection
	Convergence Convergence
	closed      []Resolution
	disputes    []disputed
}

type disputed struct {
	id      FindingID
	dispute Disputing
}

type Span struct {
	From Tree `json:"from"`
	To   Tree `json:"to"`
}

type Kept struct {
	Tree Tree `json:"tree"`
}

type Unkept struct{}

func (FirstRound) latest()   {}
func (ReviewRecord) latest() {}

func (Kept) saw()   {}
func (Unkept) saw() {}

func (FirstRound) Musts() []FindingID {
	return []FindingID{}
}

func (r ReviewRecord) Musts() []FindingID {
	musts := []FindingID{}
	for i, finding := range r.Review.Findings {
		switch finding.(type) {
		case Must:
			musts = append(musts, FindingID(i+1))
		case Task, Imo, Nit:
		}
	}
	return musts
}

func (FirstRound) Listing() []Listed {
	return []Listed{}
}

func (r ReviewRecord) Listing() []Listed {
	listed := make([]Listed, 0, len(r.Review.Findings))
	for i, finding := range r.Review.Findings {
		var shown ListedFinding
		switch f := finding.(type) {
		case Must:
			must := ListedMust{Must: f, Dispute: Undisputed{}}
			for _, d := range r.disputes {
				if d.id == FindingID(i+1) {
					must.Dispute = d.dispute
				}
			}
			shown = must
		case Task:
			shown = f
		case Imo:
			shown = f
		case Nit:
			shown = f
		}
		listed = append(listed, Listed{ID: FindingID(i + 1), Finding: shown, Standing: Unresolved{}})
	}
	for _, resolution := range r.closed {
		listed[resolution.ID-1].Standing = resolution.Settlement
	}
	return listed
}

func (r ReviewRecord) Disputed(before Latest, read func(FindingID) LedgerRead) (ReviewRecord, error) {
	earlier := before.Listing()
	for i, finding := range r.Review.Findings {
		id := FindingID(i + 1)
		must, isMust := finding.(Must)
		if !isMust {
			continue
		}
		if 0 < must.Repeats && int(must.Repeats) <= len(earlier) {
			if repeated, isMust := earlier[must.Repeats-1].Finding.(ListedMust); isMust {
				switch repeated.Dispute.(type) {
				case Dispute, KeptAfterDispute:
					r.disputes = append(slices.Clip(r.disputes), disputed{id: id, dispute: KeptAfterDispute{}})
					continue
				case Undisputed:
				}
			}
		}
		switch d := read(id).(type) {
		case Absent:
		case Present:
			dispute, err := ParseDispute(d.Content)
			if err != nil {
				return ReviewRecord{}, fmt.Errorf("the dispute of the finding %d: %w", id, err)
			}
			r.disputes = append(slices.Clip(r.disputes), disputed{id: id, dispute: dispute})
		case Unreadable:
			return ReviewRecord{}, fmt.Errorf("cannot read the dispute of the finding %d: %w", id, d.Err)
		default:
			return ReviewRecord{}, fmt.Errorf("the dispute of the finding %d was not read: %v", id, d)
		}
	}
	return r, nil
}

func (r ReviewRecord) Settle(resolution Resolution) (ReviewRecord, error) {
	if int(resolution.ID) > len(r.Review.Findings) {
		return ReviewRecord{}, fmt.Errorf("settles the finding %d, but the review holds %d findings to settle", resolution.ID, len(r.Review.Findings))
	}
	r.closed = append(slices.Clip(r.closed), resolution)
	return r, nil
}

func (FirstRound) Seen() Saw {
	return Unkept{}
}

func (r ReviewRecord) Seen() Saw {
	return r.Saw
}

func (FirstRound) Span(created Tree, head Tree) Span {
	return Span{From: created, To: head}
}

func (r ReviewRecord) Span(created Tree, head Tree) Span {
	switch s := r.Saw.(type) {
	case Kept:
		return Span{From: s.Tree, To: head}
	case Unkept:
	}
	return Span{From: created, To: head}
}

func (r ReviewRecord) MarshalJSON() ([]byte, error) {
	review, reviewErr := json.Marshal(r.Review)
	saw, sawErr := json.Marshal(r.Saw)
	direction, directionErr := json.Marshal(r.Direction)
	convergence, convergenceErr := json.Marshal(r.Convergence)
	fields := map[string]json.RawMessage{"direction": direction}
	if err := errors.Join(reviewErr, sawErr, directionErr, convergenceErr, json.Unmarshal(review, &fields), json.Unmarshal(saw, &fields), json.Unmarshal(convergence, &fields)); err != nil {
		return nil, fmt.Errorf("the review cannot be recorded: %w", err)
	}
	return json.Marshal(fields)
}

func (d Diverged) MarshalJSON() ([]byte, error) {
	type verdict struct {
		Policies []string `json:"policies"`
	}
	return json.Marshal(map[string]verdict{"diverged": {Policies: d.Policies}})
}

func ParseRecord(content []byte, latest Latest) (ReviewRecord, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(content, &fields); err != nil {
		return ReviewRecord{}, fmt.Errorf("the review is not one JSON object: %w", err)
	}
	if fields == nil {
		return ReviewRecord{}, fmt.Errorf("the review is not one JSON object: %s", content)
	}
	record := ReviewRecord{Saw: Unkept{}, Convergence: Converging{}}
	recorded := reviewFields(&record.Review, latest)
	recorded["tree"] = func(path string, value json.RawMessage) error {
		var id string
		if err := json.Unmarshal(value, &id); err != nil {
			return fmt.Errorf("%s is of the wrong type: %w", path, err)
		}
		tree, err := ParseTree(id)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		record.Saw = Kept{Tree: tree}
		return nil
	}
	recorded["direction"] = func(path string, value json.RawMessage) error {
		var direction int
		if err := json.Unmarshal(value, &direction); err != nil {
			return fmt.Errorf("%s is of the wrong type: %w", path, err)
		}
		if direction < 0 {
			return fmt.Errorf("%s is %d, not a direction from 0", path, direction)
		}
		record.Direction = NextDirection(direction)
		return nil
	}
	recorded["diverged"] = func(path string, value json.RawMessage) error {
		var verdict map[string]json.RawMessage
		if err := json.Unmarshal(value, &verdict); err != nil {
			return fmt.Errorf("%s is not one JSON object: %w", path, err)
		}
		if verdict == nil {
			return fmt.Errorf("%s is not one JSON object: %s", path, value)
		}
		var diverged Diverged
		if err := parseObject(path, path+".", "the verdict of a review that did not converge", verdict, divergedFields(&diverged)); err != nil {
			return err
		}
		record.Convergence = diverged
		return nil
	}
	if err := parseObject("the review", "", "the review", fields, recorded, "tree", "direction", "diverged"); err != nil {
		return ReviewRecord{}, err
	}
	return record, nil
}
