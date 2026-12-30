package change

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"slices"
	"syscall"
)

type Kind string

const (
	KindStateEntry        Kind = "state-entry"
	KindWorkflowRun       Kind = "workflow-run"
	KindChangeMerge       Kind = "change-merge"
	KindProcessVersion    Kind = "process-version"
	kindCheckRun          Kind = "check-run"
	kindTokenUsage        Kind = "token-usage"
	kindAgentReview       Kind = "agent-review"
	kindFindingSettlement Kind = "finding-settlement"
	kindFindingDispute    Kind = "finding-dispute"
	kindThreadEntry       Kind = "thread-entry"
)

type Told struct {
	Kind Kind
	Body jsontext.Value
}

type checkRunBody struct {
	StartedAt  Instant    `json:"started-at"`
	Check      string     `json:"check"`
	Transition Transition `json:"transition"`
	Outcome    ShellEnd   `json:"outcome"`
	DurationMS int64      `json:"duration-ms"`
}

type stateEntryBody struct {
	SeenAt    Instant   `json:"seen-at"`
	State     StateName `json:"state"`
	EnteredAt *Instant  `json:"entered-at,omitempty"`
}

type tokenUsageBody struct {
	SeenAt Instant    `json:"seen-at"`
	State  *StateName `json:"state,omitempty"`
	Model  *string    `json:"model,omitempty"`
	UsedBy UsedBy     `json:"used-by"`
	Tokens Tokens     `json:"tokens"`
	Parts  Parts      `json:"parts,omitzero"`
}

type agentReviewBody struct {
	RecordedAt Instant          `json:"recorded-at"`
	Review     ReviewIndex      `json:"review"`
	Policies   *[]PolicyID      `json:"policies,omitempty"`
	Findings   []FindingOutline `json:"findings"`
}

type findingSettlementBody struct {
	RecordedAt Instant     `json:"recorded-at"`
	Review     ReviewIndex `json:"review"`
	Finding    FindingID   `json:"finding"`
	Resolution string      `json:"resolution"`
}

type findingDisputeBody struct {
	RecordedAt Instant     `json:"recorded-at"`
	Review     ReviewIndex `json:"review"`
	Finding    FindingID   `json:"finding"`
}

type threadEntryBody struct {
	RecordedAt Instant     `json:"recorded-at"`
	Review     ReviewIndex `json:"review"`
	Thread     ThreadID    `json:"thread"`
	EntryFields
}

type workflowRunBody struct {
	SeenAt     Instant      `json:"seen-at"`
	StartedAt  Instant      `json:"started-at"`
	Workflow   WorkflowName `json:"workflow"`
	Event      string       `json:"event"`
	Run        RunID        `json:"run"`
	Conclusion string       `json:"conclusion"`
	CreatedAt  Instant      `json:"created-at"`
	UpdatedAt  Instant      `json:"updated-at"`
}

type changeMergeBody struct {
	SeenAt       Instant           `json:"seen-at"`
	PullRequest  PullRequestNumber `json:"pull-request"`
	ChangedLines ChangedLines      `json:"changed-lines"`
	Approval     *RecordedApproval `json:"approval,omitempty"`
	OpenedAt     Instant           `json:"opened-at"`
	Reviewers    *Tally            `json:"reviewers,omitempty"`
	ReviewedAt   *Instant          `json:"reviewed-at,omitempty"`
}

type processVersionBody struct {
	SeenAt   Instant          `json:"seen-at"`
	Aoni     string           `json:"aoni"`
	Settings SettingsDigest   `json:"settings,omitempty"`
	Rules    DirectoryDigests `json:"rules"`
	Checks   DirectoryDigests `json:"checks"`
	Policies DirectoryDigests `json:"policies"`
}

func Tell(what Happening) (Told, error) {
	var kind Kind
	var body any
	switch h := what.(type) {
	case CheckRun:
		kind, body = kindCheckRun, checkRunBody{StartedAt: h.Started, Check: h.Check, Transition: h.Transition, Outcome: h.End, DurationMS: h.DurationMS}
	case StateEntry:
		entry := stateEntryBody{SeenAt: h.Seen, State: h.State}
		switch entered := h.Entered.(type) {
		case EnteredAt:
			entry.EnteredAt = new(Instant(entered))
		case OnlySeen:
		}
		kind, body = KindStateEntry, entry
	case TokenUsage:
		usage := tokenUsageBody{SeenAt: h.Seen, UsedBy: h.UsedBy, Tokens: h.Tokens, Parts: h.Parts}
		switch state := h.State.(type) {
		case InState:
			usage.State = &state.Name
		case InUntoldState:
		}
		switch model := h.Model.(type) {
		case NamedModel:
			usage.Model = &model.Name
		case UnnamedModel:
		}
		kind, body = kindTokenUsage, usage
	case RecordedReview:
		review := agentReviewBody{RecordedAt: h.At, Review: h.Review, Findings: append([]FindingOutline{}, h.Outline.Findings...)}
		switch policies := h.Outline.Policies.(type) {
		case MarkedPolicies:
			review.Policies = new(append([]PolicyID{}, policies...))
		case UntoldPolicies:
		}
		kind, body = kindAgentReview, review
	case SettledFinding:
		kind, body = kindFindingSettlement, findingSettlementBody{RecordedAt: h.At, Review: h.Review, Finding: h.Resolution.ID, Resolution: h.Resolution.Settlement.String()}
	case DisputedFinding:
		kind, body = kindFindingDispute, findingDisputeBody{RecordedAt: h.At, Review: h.Review, Finding: h.ID}
	case ThreadTrace:
		kind, body = kindThreadEntry, threadEntryBody{RecordedAt: h.At, Review: h.Review, Thread: h.Thread, EntryFields: h.Entry.Fields()}
	case WorkflowRun:
		kind, body = KindWorkflowRun, workflowRunBody{SeenAt: h.Seen, StartedAt: h.Started, Workflow: h.Workflow, Event: h.Event, Run: h.Run, Conclusion: h.Conclusion, CreatedAt: h.Created, UpdatedAt: h.Updated}
	case ChangeMerge:
		merge := changeMergeBody{SeenAt: h.Seen, PullRequest: h.Number, ChangedLines: h.Lines, OpenedAt: h.Opened}
		switch by := h.Approval.(type) {
		case ApprovedByHuman, ApprovedByRule:
			merge.Approval = &RecordedApproval{By: by}
		case ApprovedByUnknown:
		}
		switch m := h.Merging.(type) {
		case MergeFound:
		case MergeMade:
			switch a := m.Approvals.(type) {
			case NoReviewers:
				merge.Reviewers = new(Tally(0))
			case AllApproved:
				merge.Reviewers, merge.ReviewedAt = &a.Reviewers, &a.Last
			}
		}
		kind, body = KindChangeMerge, merge
	case ProcessVersion:
		version := processVersionBody{SeenAt: h.Seen, Aoni: h.Version.Aoni, Settings: h.Version.Settings, Rules: h.Version.Rules, Checks: h.Version.Checks, Policies: h.Version.Policies}
		switch h.Version.Settings.(type) {
		case NoSettings:
			version.Settings = nil
		case Digest, Undigested:
		}
		kind, body = KindProcessVersion, version
	}
	content, err := json.Marshal(body)
	if err != nil {
		return Told{}, err
	}
	return Told{Kind: kind, Body: content}, nil
}

func ParseHappening(kind Kind, body []byte) (Happening, error) {
	switch kind {
	case kindCheckRun:
		return parseCheckRunBody(body)
	case KindStateEntry:
		return parseStateEntryBody(body)
	case kindTokenUsage:
		return parseTokenUsageBody(body)
	case kindAgentReview:
		return parseAgentReviewBody(body)
	case kindFindingSettlement:
		return parseFindingSettlementBody(body)
	case kindFindingDispute:
		return parseFindingDisputeBody(body)
	case kindThreadEntry:
		return parseThreadEntryBody(body)
	case KindWorkflowRun:
		return parseWorkflowRunBody(body)
	case KindChangeMerge:
		return parseChangeMergeBody(body)
	case KindProcessVersion:
		return parseProcessVersionBody(body)
	}
	return nil, fmt.Errorf("%q is no kind of what aoni records", kind)
}

func parseCheckRunBody(body []byte) (Happening, error) {
	var fields struct {
		StartedAt  *Instant   `json:"started-at"`
		Check      *string    `json:"check"`
		Transition Transition `json:"transition"`
		Outcome    struct {
			Exit   *int            `json:"exit"`
			Signal *syscall.Signal `json:"signal"`
		} `json:"outcome"`
		DurationMS *int64 `json:"duration-ms"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.StartedAt == nil || fields.Check == nil || fields.DurationMS == nil || !slices.Contains([]Transition{OnEdit, OnTask, OnPR, OnMilestone}, fields.Transition) {
		return nil, errors.New("the run of a check does not tell its check, its transition and its times")
	}
	run := CheckRun{Started: *fields.StartedAt, Check: *fields.Check, Transition: fields.Transition, DurationMS: *fields.DurationMS}
	switch outcome := fields.Outcome; {
	case outcome.Exit != nil && outcome.Signal == nil:
		run.End = ShellExited{Code: *outcome.Exit}
	case outcome.Signal != nil && outcome.Exit == nil:
		run.End = ShellKilled{Signal: *outcome.Signal}
	default:
		return nil, fmt.Errorf("the run of the check %q ended by neither an exit nor a signal", run.Check)
	}
	return run, nil
}

func parseStateEntryBody(body []byte) (Happening, error) {
	var fields struct {
		SeenAt    *Instant   `json:"seen-at"`
		State     *StateName `json:"state"`
		EnteredAt *Instant   `json:"entered-at"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.SeenAt == nil || fields.State == nil {
		return nil, errors.New("the entry of a state does not tell the state and when it was seen")
	}
	entry := StateEntry{State: *fields.State, Seen: *fields.SeenAt, Entered: OnlySeen{}}
	if fields.EnteredAt != nil {
		entry.Entered = EnteredAt(*fields.EnteredAt)
	}
	return entry, nil
}

func parseTokenUsageBody(body []byte) (Happening, error) {
	var fields struct {
		SeenAt *Instant   `json:"seen-at"`
		State  *StateName `json:"state"`
		Model  *string    `json:"model"`
		UsedBy UsedBy     `json:"used-by"`
		Tokens *Tokens    `json:"tokens"`
		Parts  Parts      `json:"parts"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.SeenAt == nil || fields.Tokens == nil || fields.UsedBy != UsedByAgent && fields.UsedBy != UsedBySubagent {
		return nil, errors.New("the tokens do not tell how many they are, when they were seen and whether the agent or a subagent used them")
	}
	usage := TokenUsage{Seen: *fields.SeenAt, Attribution: Attribution{State: InUntoldState{}, Model: UnnamedModel{}, UsedBy: fields.UsedBy}, Tokens: *fields.Tokens, Parts: fields.Parts}
	if fields.State != nil {
		usage.State = InState{Name: *fields.State}
	}
	if fields.Model != nil {
		usage.Model = NamedModel{Name: *fields.Model}
	}
	return usage, nil
}

func parseAgentReviewBody(body []byte) (Happening, error) {
	var fields struct {
		RecordedAt *Instant           `json:"recorded-at"`
		Review     *ReviewIndex       `json:"review"`
		Policies   *[]string          `json:"policies"`
		Findings   *[]json.RawMessage `json:"findings"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.RecordedAt == nil || fields.Review == nil || *fields.Review < 0 || fields.Findings == nil {
		return nil, errors.New("the review does not tell its number, counted from 0, its findings and when it was recorded")
	}
	outline := ReviewOutline{Policies: UntoldPolicies{}, Findings: make([]FindingOutline, 0, len(*fields.Findings))}
	for _, content := range *fields.Findings {
		finding, err := ParseFindingOutline(content)
		if err != nil {
			return nil, err
		}
		outline.Findings = append(outline.Findings, finding)
	}
	if fields.Policies != nil {
		marked := make(MarkedPolicies, 0, len(*fields.Policies))
		for _, name := range *fields.Policies {
			policy, err := parsePolicyID(name)
			if err != nil {
				return nil, fmt.Errorf("%q is no policy: %w", name, err)
			}
			marked = append(marked, policy)
		}
		outline.Policies = marked
	}
	return RecordedReview{At: *fields.RecordedAt, Review: *fields.Review, Outline: outline}, nil
}

func parseFindingSettlementBody(body []byte) (Happening, error) {
	var fields struct {
		RecordedAt *Instant     `json:"recorded-at"`
		Review     *ReviewIndex `json:"review"`
		Finding    int          `json:"finding"`
		Resolution string       `json:"resolution"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.RecordedAt == nil || fields.Review == nil || *fields.Review < 0 {
		return nil, errors.New("the settlement does not tell its review, counted from 0, and when it was recorded")
	}
	finding, findingErr := parseFindingID(fields.Finding)
	settlement, settlementErr := parseSettlement(fields.Resolution)
	if err := errors.Join(findingErr, settlementErr); err != nil {
		return nil, err
	}
	return SettledFinding{At: *fields.RecordedAt, Review: *fields.Review, Resolution: Resolution{ID: finding, Settlement: settlement}}, nil
}

func parseFindingDisputeBody(body []byte) (Happening, error) {
	var fields struct {
		RecordedAt *Instant     `json:"recorded-at"`
		Review     *ReviewIndex `json:"review"`
		Finding    int          `json:"finding"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.RecordedAt == nil || fields.Review == nil || *fields.Review < 0 {
		return nil, errors.New("the dispute does not tell its review, counted from 0, and when it was recorded")
	}
	finding, err := parseFindingID(fields.Finding)
	if err != nil {
		return nil, err
	}
	return DisputedFinding{At: *fields.RecordedAt, Review: *fields.Review, ID: finding}, nil
}

func parseThreadEntryBody(body []byte) (Happening, error) {
	var fields struct {
		RecordedAt *Instant     `json:"recorded-at"`
		Review     *ReviewIndex `json:"review"`
		Thread     int          `json:"thread"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.RecordedAt == nil || fields.Review == nil || *fields.Review < 0 {
		return nil, errors.New("the entry of a thread does not tell its review, counted from 0, and when it was recorded")
	}
	thread, threadErr := parseThreadID(fields.Thread)
	entry, entryErr := ParseEntryOutline(body)
	if err := errors.Join(threadErr, entryErr); err != nil {
		return nil, err
	}
	return ThreadTrace{At: *fields.RecordedAt, Review: *fields.Review, Thread: thread, Entry: entry}, nil
}

func parseWorkflowRunBody(body []byte) (Happening, error) {
	var fields struct {
		SeenAt     *Instant     `json:"seen-at"`
		StartedAt  Instant      `json:"started-at"`
		Workflow   WorkflowName `json:"workflow"`
		Event      string       `json:"event"`
		Run        RunID        `json:"run"`
		Conclusion string       `json:"conclusion"`
		CreatedAt  Instant      `json:"created-at"`
		UpdatedAt  Instant      `json:"updated-at"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.SeenAt == nil {
		return nil, errors.New("the run of a workflow does not tell when it was seen")
	}
	attempt, err := parseCompleteAttempt(runFields{Workflow: fields.Workflow, Event: fields.Event, Run: fields.Run, Conclusion: fields.Conclusion, Created: fields.CreatedAt, Started: fields.StartedAt, Updated: fields.UpdatedAt})
	if err != nil {
		return nil, err
	}
	return WorkflowRun{Seen: *fields.SeenAt, CompleteAttempt: attempt}, nil
}

func parseChangeMergeBody(body []byte) (Happening, error) {
	var fields struct {
		SeenAt       *Instant           `json:"seen-at"`
		PullRequest  *PullRequestNumber `json:"pull-request"`
		ChangedLines *ChangedLines      `json:"changed-lines"`
		Approval     RecordedApproval   `json:"approval"`
		OpenedAt     *Instant           `json:"opened-at"`
		Reviewers    *Tally             `json:"reviewers"`
		ReviewedAt   *Instant           `json:"reviewed-at"`
	}
	fields.Approval.By = ApprovedByUnknown{}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.SeenAt == nil || fields.PullRequest == nil || fields.ChangedLines == nil || fields.OpenedAt == nil {
		return nil, errors.New("the merge does not tell its pull request, its lines and when it was opened and seen")
	}
	merge := ChangeMerge{PullRequestMerge: PullRequestMerge{Seen: *fields.SeenAt, Number: *fields.PullRequest, Opened: *fields.OpenedAt, Approval: fields.Approval.By}, Lines: *fields.ChangedLines}
	switch reviewers, last := fields.Reviewers, fields.ReviewedAt; {
	case reviewers == nil && last == nil:
		merge.Merging = MergeFound{}
	case reviewers != nil && *reviewers == 0 && last == nil:
		merge.Merging = MergeMade{Approvals: NoReviewers{}}
	case reviewers != nil && *reviewers > 0 && last != nil:
		merge.Merging = MergeMade{Approvals: AllApproved{Reviewers: *reviewers, Last: *last}}
	default:
		return nil, fmt.Errorf("the merge of the pull request %d does not tell both how many reviewers approved it and when the last did", merge.Number)
	}
	return merge, nil
}

func parseProcessVersionBody(body []byte) (Happening, error) {
	var fields struct {
		SeenAt   *Instant       `json:"seen-at"`
		Aoni     *string        `json:"aoni"`
		Settings jsontext.Value `json:"settings"`
		Rules    jsontext.Value `json:"rules"`
		Checks   jsontext.Value `json:"checks"`
		Policies jsontext.Value `json:"policies"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if fields.SeenAt == nil || fields.Aoni == nil {
		return nil, errors.New("the version of the process does not tell the version of aoni and when it was seen")
	}
	settings := SettingsDigest(NoSettings{})
	if fields.Settings != nil {
		var digest *Digest
		if err := json.Unmarshal(fields.Settings, &digest); err != nil {
			return nil, fmt.Errorf("the version of the process does not tell its settings: %w", err)
		}
		settings = Undigested{}
		if digest != nil {
			settings = *digest
		}
	}
	rules, err := parseDirectoryDigestsBody(fields.Rules)
	if err != nil {
		return nil, fmt.Errorf("the version of the process does not tell its rules: %w", err)
	}
	checks, err := parseDirectoryDigestsBody(fields.Checks)
	if err != nil {
		return nil, fmt.Errorf("the version of the process does not tell its checks: %w", err)
	}
	policies, err := parseDirectoryDigestsBody(fields.Policies)
	if err != nil {
		return nil, fmt.Errorf("the version of the process does not tell its policies: %w", err)
	}
	return ProcessVersion{Seen: *fields.SeenAt, Version: Version{Aoni: *fields.Aoni, Settings: settings, Rules: rules, Checks: checks, Policies: policies}}, nil
}

func parseDirectoryDigestsBody(body jsontext.Value) (DirectoryDigests, error) {
	var names map[string]*Digest
	if err := json.Unmarshal(body, &names); err != nil {
		return nil, err
	}
	if names == nil {
		return Unlistable{}, nil
	}
	digests := make(FileDigests, len(names))
	for name, digest := range names {
		digests[name] = Undigested{}
		if digest != nil {
			digests[name] = *digest
		}
	}
	return digests, nil
}
