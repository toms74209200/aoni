package change

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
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

type ReviewersApproved struct{}

type RequestedChange struct {
	Reviewer string `json:"reviewer"`
	Body     string `json:"body"`
}

type ReviewRequest struct {
	Typename string `json:"__typename"`
	Login    string `json:"login"`
	Slug     string `json:"slug"`
}

//sumtype:decl
type reviewVerdict interface {
	reviewVerdict()
}

type approvedOn struct {
	On CommitID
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

func ParseReviewers(requests []ReviewRequest, head CommitID, list []byte) (Reviewers, error) {
	names := []string{}
	for _, request := range requests {
		switch request.Typename {
		case "User":
			names = append(names, request.Login)
		case "Team":
			names = append(names, request.Slug)
		}
	}
	verdicts := map[string]reviewVerdict{}
	decoder := json.NewDecoder(bytes.NewReader(list))
	for at := 0; ; {
		var page []struct {
			User struct {
				Login string `json:"login"`
				Type  string `json:"type"`
			} `json:"user"`
			Body     string `json:"body"`
			State    string `json:"state"`
			CommitID string `json:"commit_id"`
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
			if review.User.Type == "Bot" {
				continue
			}
			if !slices.Contains(names, login) {
				names = append(names, login)
			}
			on, err := ParseCommitID(review.CommitID)
			if err != nil {
				return nil, fmt.Errorf("gh gave no commit of a review: %w", err)
			}
			switch review.State {
			case "APPROVED":
				verdicts[login] = approvedOn{On: on}
			case "CHANGES_REQUESTED":
				verdicts[login] = changesOn{On: on, At: at, Change: RequestedChange{Reviewer: login, Body: review.Body}}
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
	for _, name := range names {
		switch v := verdicts[name].(type) {
		case approvedOn:
			if v.On != head {
				waiting = append(waiting, name)
			}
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
	return ReviewersApproved{}, nil
}
