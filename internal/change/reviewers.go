package change

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

//sumtype:decl
type Reviewers interface {
	reviewers()
}

type ChangesRequested struct {
	First RequestedChange
	Rest  []RequestedChange
}

type AwaitingReviewers struct {
	First string
	Rest  []string
}

type ReviewersApproved struct {
	Review *Waited
}

type RequestedChange struct {
	Reviewer string `json:"reviewer"`
	Body     string `json:"body"`
}

//sumtype:decl
type reviewVerdict interface {
	reviewVerdict()
}

type approvedOn struct {
	On        CommitID
	Submitted time.Time
}

type changesOn struct {
	On     CommitID
	At     int
	Change RequestedChange
}

func (ChangesRequested) reviewers()  {}
func (AwaitingReviewers) reviewers() {}
func (ReviewersApproved) reviewers() {}

func (approvedOn) reviewVerdict() {}
func (changesOn) reviewVerdict()  {}

func ParseReviewers(author string, requested []string, head CommitID, opened time.Time, list []byte) (Reviewers, error) {
	names := slices.Clone(requested)
	verdicts := map[string]reviewVerdict{}
	decoder := json.NewDecoder(bytes.NewReader(list))
	for at := 0; ; {
		var page []struct {
			User struct {
				Login string `json:"login"`
				Type  string `json:"type"`
			} `json:"user"`
			Body        string    `json:"body"`
			State       string    `json:"state"`
			CommitID    *string   `json:"commit_id"`
			SubmittedAt time.Time `json:"submitted_at"`
		}
		err := decoder.Decode(&page)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("gh gave no reviews of the pull request: %w", err)
		}
		for _, review := range page {
			at++
			login := review.User.Login
			if review.User.Type == "Bot" || login == author {
				continue
			}
			if !slices.Contains(names, login) {
				names = append(names, login)
			}
			switch review.State {
			case "APPROVED", "CHANGES_REQUESTED":
				if review.CommitID == nil {
					delete(verdicts, login)
					continue
				}
				on, err := ParseCommitID(*review.CommitID)
				if err != nil {
					return nil, fmt.Errorf("gh gave no commit of a review: %w", err)
				}
				verdicts[login] = approvedOn{On: on, Submitted: review.SubmittedAt}
				if review.State == "CHANGES_REQUESTED" {
					verdicts[login] = changesOn{On: on, At: at, Change: RequestedChange{Reviewer: login, Body: review.Body}}
				}
			case "DISMISSED":
				delete(verdicts, login)
			case "COMMENTED", "PENDING":
			default:
				return nil, fmt.Errorf("gh gave a review of %s in no state of a review: %q", login, review.State)
			}
		}
	}
	var changes []changesOn
	var waiting []string
	var approved []time.Time
	for _, name := range names {
		switch v := verdicts[name].(type) {
		case approvedOn:
			if v.On != head {
				waiting = append(waiting, name)
				continue
			}
			approved = append(approved, v.Submitted)
		case changesOn:
			if v.On != head {
				waiting = append(waiting, name)
				continue
			}
			changes = append(changes, v)
		case nil:
			waiting = append(waiting, name)
		}
	}
	slices.SortFunc(changes, func(a, b changesOn) int { return cmp.Compare(a.At, b.At) })
	if len(changes) > 0 {
		requested := ChangesRequested{First: changes[0].Change, Rest: []RequestedChange{}}
		for _, c := range changes[1:] {
			requested.Rest = append(requested.Rest, c.Change)
		}
		return requested, nil
	}
	if len(waiting) > 0 {
		return AwaitingReviewers{First: waiting[0], Rest: waiting[1:]}, nil
	}
	if len(approved) == 0 {
		return ReviewersApproved{}, nil
	}
	waited := Waited(max(slices.MaxFunc(approved, time.Time.Compare).Sub(opened), 0))
	return ReviewersApproved{Review: &waited}, nil
}
