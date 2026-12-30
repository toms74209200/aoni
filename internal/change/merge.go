package change

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"
)

//sumtype:decl
type Decision interface {
	decision()
	Settle(branch string, settings func() (Settings, error), now func() time.Time, merge func(PullRequestNumber, MergeMethod) error) (State, []StateEntry, []PullRequestMerge, error)
}

type Settled struct {
	State State
}

type FoundMerged struct {
	Number PullRequestNumber
	Opened Instant
	By     Approver
}

type MergeNow struct {
	Number    PullRequestNumber
	Opened    Instant
	Approvals Approvals
	By        Approver
	CI        *Waited
}

type Waiting struct {
	Approval Approval
	Since    time.Time
	For      Awaited
}

type Untold struct {
	PR PR
}

func (Settled) decision()     {}
func (FoundMerged) decision() {}
func (MergeNow) decision()    {}
func (Waiting) decision()     {}
func (Untold) decision()      {}

func ParseMerge(branch string, created Known, approval Approval, pushRemote func() ([]byte, error), pushURL func(string) ([]byte, error), pullRequestList func() ([]byte, error), headCommit func() ([]byte, error), topLevel func() ([]byte, error), readDir func(string) ([]fs.DirEntry, error), readFile func(string) ([]byte, error), runs func() ([]byte, error), reviews func(PullRequestNumber) ([]byte, error)) (Decision, AttemptsRead, error) {
	push, err := ParsePush(branch, pushRemote, pushURL)
	if err != nil {
		return nil, AttemptsRead{}, err
	}
	list, err := pullRequestList()
	if err != nil {
		return nil, AttemptsRead{}, fmt.Errorf("cannot read the pull request of the branch %q from gh: %w", branch, err)
	}
	var pullRequests []struct {
		State               string `json:"state"`
		IsCrossRepository   bool   `json:"isCrossRepository"`
		HeadRepositoryOwner struct {
			Login string `json:"login"`
		} `json:"headRepositoryOwner"`
		HeadRepository *struct {
			Name string `json:"name"`
		} `json:"headRepository"`
		CreatedAt Instant `json:"createdAt"`
		Commits   []struct {
			OID           string    `json:"oid"`
			CommittedDate time.Time `json:"committedDate"`
		} `json:"commits"`
		BaseRefName string `json:"baseRefName"`
		Files       []struct {
			Path string `json:"path"`
		} `json:"files"`
		Number         PullRequestNumber `json:"number"`
		Mergeable      string            `json:"mergeable"`
		ReviewRequests []struct {
			Typename string `json:"__typename"`
			Login    string `json:"login"`
			Slug     string `json:"slug"`
		} `json:"reviewRequests"`
		Author struct {
			Login string `json:"login"`
		} `json:"author"`
	}
	if err := json.Unmarshal(list, &pullRequests); err != nil {
		return nil, AttemptsRead{}, fmt.Errorf("gh gave no list of pull requests: %w", err)
	}
	var counted CountedPullRequest = NoPullRequest{}
	for _, pullRequest := range pullRequests {
		counts := !pullRequest.IsCrossRepository
		switch p := push.(type) {
		case PushedTo:
			counts = pullRequest.HeadRepository != nil && strings.EqualFold(pullRequest.HeadRepositoryOwner.Login, p.Owner) && strings.EqualFold(pullRequest.HeadRepository.Name, p.Name)
		case Unpushed:
		}
		if !counts || time.UnixMilli(int64(pullRequest.CreatedAt)).Unix() < created.At {
			continue
		}
		commits := make([]CommitID, 0, len(pullRequest.Commits))
		var latest time.Time
		for _, commit := range pullRequest.Commits {
			oid, err := ParseCommitID(commit.OID)
			if err != nil {
				return nil, AttemptsRead{}, fmt.Errorf("gh gave no commit of a pull request: %w", err)
			}
			commits = append(commits, oid)
			latest = commit.CommittedDate
		}
		changed := Changed{Base: pullRequest.BaseRefName, Paths: make([]string, 0, len(pullRequest.Files))}
		for _, file := range pullRequest.Files {
			changed.Paths = append(changed.Paths, file.Path)
		}
		reviewers := make([]string, 0, len(pullRequest.ReviewRequests))
		for _, request := range pullRequest.ReviewRequests {
			switch request.Typename {
			case "User":
				reviewers = append(reviewers, request.Login)
			case "Team":
				reviewers = append(reviewers, request.Slug)
			}
		}
		mergeability, err := ParseMergeable(pullRequest.Mergeable)
		if err != nil {
			return nil, AttemptsRead{}, fmt.Errorf("gh gave no pull request: %w", err)
		}
		switch pullRequest.State {
		case "OPEN":
			if _, open := counted.(OpenPullRequest); !open {
				counted = OpenPullRequest{Number: pullRequest.Number, Commits: commits, Latest: latest, Changed: changed, Mergeability: mergeability, Requested: reviewers, Author: pullRequest.Author.Login, Opened: pullRequest.CreatedAt}
			}
		case "CLOSED":
			if _, none := counted.(NoPullRequest); none {
				counted = ClosedPullRequest{Number: pullRequest.Number, Commits: commits, Latest: latest, Changed: changed, Requested: reviewers, Author: pullRequest.Author.Login}
			}
		case "MERGED":
			return FoundMerged{Number: pullRequest.Number, Opened: pullRequest.CreatedAt, By: approval.By}, AttemptsRead{}, nil
		default:
			return nil, AttemptsRead{}, fmt.Errorf("gh gave no pull request: %q is not the state of a pull request", pullRequest.State)
		}
	}
	var commits []CommitID
	var changed Changed
	var number PullRequestNumber
	var reviewers []string
	var author string
	failed := func(c ChecksFailed) Fault { return c }
	requested := func(failures []Failure, r ChangesRequested) Fault { return Rejected{Failures: failures, Changes: r} }
	var passed func(ChecksPassed, ReviewersApproved) Decision
	var pending func(ChecksPending) Decision
	var awaitReviewers func(AwaitingReviewers) Decision
	switch c := counted.(type) {
	case NoPullRequest:
		return Settled{State: PR{Approval: approval, Action: OpenPR{}}}, AttemptsRead{}, nil
	case OpenPullRequest:
		commits, changed, number, reviewers, author = c.Commits, c.Changed, c.Number, c.Requested, c.Author
		pending = func(p ChecksPending) Decision { return Waiting{Approval: approval, Since: c.Latest, For: p} }
		switch c.Mergeability.(type) {
		case Mergeable:
			passed = func(checks ChecksPassed, approved ReviewersApproved) Decision {
				return MergeNow{Number: c.Number, Opened: c.Opened, Approvals: approved.Approvals, By: approval.By, CI: checks.CI}
			}
			awaitReviewers = func(r AwaitingReviewers) Decision { return Settled{State: PR{Approval: approval, Action: r}} }
		case Conflicting:
			back := Settled{State: Failing{Fault: Conflicted{Base: c.Changed.Base, Failures: []Failure{}, Reviews: []RequestedChange{}}}}
			failed = func(f ChecksFailed) Fault {
				return Conflicted{Base: c.Changed.Base, Failures: append([]Failure{f.First}, f.Rest...), Reviews: []RequestedChange{}}
			}
			requested = func(failures []Failure, r ChangesRequested) Fault {
				return Conflicted{Base: c.Changed.Base, Failures: failures, Reviews: append([]RequestedChange{r.First}, r.Rest...)}
			}
			passed = func(ChecksPassed, ReviewersApproved) Decision { return back }
			pending = func(ChecksPending) Decision { return back }
			awaitReviewers = func(AwaitingReviewers) Decision { return back }
		case MergeUnknown:
			waiting := Waiting{Approval: approval, Since: c.Latest, For: MergeUnknown{}}
			passed = func(ChecksPassed, ReviewersApproved) Decision { return waiting }
			awaitReviewers = func(AwaitingReviewers) Decision { return waiting }
		}
	case ClosedPullRequest:
		closed := Settled{State: PR{Approval: approval, Action: Wait{For: Reopening{Number: c.Number}}}}
		commits, changed, number, reviewers, author = c.Commits, c.Changed, c.Number, c.Requested, c.Author
		passed = func(ChecksPassed, ReviewersApproved) Decision { return closed }
		pending = func(p ChecksPending) Decision { return Waiting{Approval: approval, Since: c.Latest, For: p} }
		awaitReviewers = func(AwaitingReviewers) Decision { return closed }
	}
	id, err := headCommit()
	if err != nil {
		return nil, AttemptsRead{}, fmt.Errorf("cannot read the commit of the branch head: %w", err)
	}
	head, err := ParseCommitID(strings.TrimSuffix(string(id), "\n"))
	if err != nil {
		return nil, AttemptsRead{}, fmt.Errorf("git gave no commit of the branch head: %w", err)
	}
	at := slices.Index(commits, head)
	if at == -1 {
		return Settled{State: PR{Approval: approval, Action: OpenPR{}}}, AttemptsRead{}, nil
	}
	onward := HeadOnward{Head: head, After: commits[at+1:]}
	root, err := topLevel()
	if err != nil {
		return nil, AttemptsRead{}, fmt.Errorf("cannot read the workflows: cannot find the root of the repository: %w", err)
	}
	expected, err := ParseWorkflows(strings.TrimSuffix(string(root), "\n"), readDir, readFile, changed)
	if err != nil {
		return nil, AttemptsRead{}, err
	}
	runList, err := runs()
	if err != nil {
		return nil, AttemptsRead{}, fmt.Errorf("cannot read the runs of the branch: %w", err)
	}
	attempts := ParseAttempts(expected, commits, runList)
	checks, err := ParseWorkflowRuns(expected, commits[:at], onward, runList)
	if err != nil {
		return nil, attempts, err
	}
	reviewList, err := reviews(number)
	if err != nil {
		return nil, attempts, fmt.Errorf("cannot read the reviews of the pull request %d: %w", number, err)
	}
	verdicts, err := ParseReviewers(author, reviewers, onward, reviewList)
	if err != nil {
		return nil, attempts, err
	}
	switch c := checks.(type) {
	case ChecksFailed:
		switch r := verdicts.(type) {
		case ChangesRequested:
			return Settled{State: Failing{Fault: requested(append([]Failure{c.First}, c.Rest...), r)}}, attempts, nil
		case AwaitingReviewers, ReviewersApproved:
			return Settled{State: Failing{Fault: failed(c)}}, attempts, nil
		}
	case ChecksPending:
		switch r := verdicts.(type) {
		case ChangesRequested:
			return Settled{State: Failing{Fault: requested([]Failure{}, r)}}, attempts, nil
		case AwaitingReviewers, ReviewersApproved:
			return pending(c), attempts, nil
		}
	case ChecksPassed:
		switch r := verdicts.(type) {
		case ChangesRequested:
			return Settled{State: Failing{Fault: requested([]Failure{}, r)}}, attempts, nil
		case AwaitingReviewers:
			return awaitReviewers(r), attempts, nil
		case ReviewersApproved:
			return passed(c, r), attempts, nil
		}
	}
	return nil, attempts, fmt.Errorf("the checks or the reviewers of the pull request %d are in no state: %v, %v", number, checks, verdicts)
}

func (s Settled) Settle(string, func() (Settings, error), func() time.Time, func(PullRequestNumber, MergeMethod) error) (State, []StateEntry, []PullRequestMerge, error) {
	return s.State, nil, nil, nil
}

func (f FoundMerged) Settle(_ string, _ func() (Settings, error), now func() time.Time, _ func(PullRequestNumber, MergeMethod) error) (State, []StateEntry, []PullRequestMerge, error) {
	return Merged{By: f.By}, nil, []PullRequestMerge{{Seen: Instant(now().UnixMilli()), Number: f.Number, Opened: f.Opened, Approval: f.By, Merging: MergeFound{}}}, nil
}

func (m MergeNow) Settle(_ string, settings func() (Settings, error), now func() time.Time, merge func(PullRequestNumber, MergeMethod) error) (State, []StateEntry, []PullRequestMerge, error) {
	given, err := settings()
	if err != nil {
		return nil, nil, nil, err
	}
	if err := merge(m.Number, given.Merge); err != nil {
		return nil, nil, nil, fmt.Errorf("cannot merge the pull request %d: %w", m.Number, err)
	}
	merged := Merged{By: m.By, Waits: Waits{CI: m.CI}}
	switch a := m.Approvals.(type) {
	case NoReviewers:
	case AllApproved:
		merged.Waits.Review = new(Waited(time.Duration(max(a.Last-m.Opened, 0)) * time.Millisecond))
	}
	name, err := ParseStateName(merged)
	if err != nil {
		return nil, nil, nil, err
	}
	at := Instant(now().UnixMilli())
	return merged, []StateEntry{{State: name, Seen: at, Entered: EnteredAt(at)}}, []PullRequestMerge{{Seen: at, Number: m.Number, Opened: m.Opened, Approval: m.By, Merging: MergeMade{Approvals: m.Approvals}}}, nil
}

func (w Waiting) Settle(branch string, settings func() (Settings, error), now func() time.Time, _ func(PullRequestNumber, MergeMethod) error) (State, []StateEntry, []PullRequestMerge, error) {
	given, err := settings()
	if err != nil {
		return nil, nil, nil, err
	}
	if now().Sub(w.Since) >= time.Duration(given.MaxWait) {
		return nil, nil, nil, fmt.Errorf("%s has waited for its checks since %s, longer than [orchestrator] max-wait-minutes (%d)", branch, w.Since.Format(time.RFC3339), time.Duration(given.MaxWait)/time.Minute)
	}
	return PR{Approval: w.Approval, Action: Wait{For: w.For}}, nil, nil, nil
}

func (u Untold) Settle(string, func() (Settings, error), func() time.Time, func(PullRequestNumber, MergeMethod) error) (State, []StateEntry, []PullRequestMerge, error) {
	return u.PR, nil, nil, nil
}
