package change

import (
	"encoding"
	"errors"
	"fmt"
)

//sumtype:decl
type State interface {
	encoding.TextMarshaler
	state()
}

//sumtype:decl
type AskedFrom interface {
	fmt.Stringer
	Settle(NextQuestion, Halt) (State, error)
	Review(Verdict, ReviewIndex, Latest, Counting, Saw) (State, error)
	askedFrom()
}

//sumtype:decl
type Halt interface {
	halt()
}

type NextQuestion int

type NextDirection int

type OpenQuestion int

type Round int

type ReviewIndex int

type Scoping struct {
	Next     NextQuestion
	Agreeing Agreeing
}

type Editing struct {
	Next      NextQuestion
	Round     Round
	Direction NextDirection
	Sent      Sent
}

type Going struct {
	Direction NextDirection
}

type Stuck struct {
	Direction NextDirection
	Cause     Cause
}

type Counting struct {
	Direction NextDirection
	Reviews   []Review
}

type Asking struct {
	From     AskedFrom
	Question OpenQuestion
}

type AgentReview struct {
	Review   ReviewIndex
	Awaiting Awaiting
	Latest   Latest
	Counting Counting
}

type HumanReview struct {
	Review    ReviewIndex
	Skip      Skip
	Direction NextDirection
	Threads   Threads
	Change    Interdiff
}

type PR struct {
	Approval Approval
	Action   Action
}

type Failing struct {
	Fault Fault
}

type Merged struct{}

type Overtaken struct{}

type Abandoned struct{}

type FromScoping struct {
	Agreeing Agreeing
}

type FromEditing struct {
	Round Round
	Skip  Skip
	Sent  Sent
}

func (Scoping) state()     {}
func (Editing) state()     {}
func (Asking) state()      {}
func (AgentReview) state() {}
func (HumanReview) state() {}
func (PR) state()          {}
func (Failing) state()     {}
func (Merged) state()      {}
func (Overtaken) state()   {}
func (Stuck) state()       {}
func (Abandoned) state()   {}

func (Going) halt()     {}
func (Stuck) halt()     {}
func (Abandoned) halt() {}

func (FromScoping) askedFrom() {}
func (FromEditing) askedFrom() {}

func (Scoping) MarshalText() ([]byte, error) {
	return []byte(FromScoping{}.String()), nil
}

func (Editing) MarshalText() ([]byte, error) {
	return []byte(FromEditing{}.String()), nil
}

func (Asking) MarshalText() ([]byte, error) {
	return []byte("Asking"), nil
}

func (AgentReview) MarshalText() ([]byte, error) {
	return []byte("AgentReview"), nil
}

func (HumanReview) MarshalText() ([]byte, error) {
	return []byte("HumanReview"), nil
}

func (PR) MarshalText() ([]byte, error) {
	return []byte("PR"), nil
}

func (Failing) MarshalText() ([]byte, error) {
	return []byte(FromEditing{}.String()), nil
}

func (Merged) MarshalText() ([]byte, error) {
	return []byte("Merged"), nil
}

func (Overtaken) MarshalText() ([]byte, error) {
	return []byte(FromEditing{}.String()), nil
}

func (Stuck) MarshalText() ([]byte, error) {
	return []byte("Stuck"), nil
}

func (Abandoned) MarshalText() ([]byte, error) {
	return []byte("Abandoned"), nil
}

func (FromScoping) String() string {
	return "Scoping"
}

func (FromEditing) String() string {
	return "Editing"
}

func (f FromScoping) Settle(next NextQuestion, halt Halt) (State, error) {
	switch halt.(type) {
	case Going:
		return Scoping{Next: next, Agreeing: f.Agreeing}, nil
	case Stuck:
		return nil, errors.New("the ledger is broken: it records the change stuck before the scope was agreed")
	case Abandoned:
		return nil, errors.New("the ledger is broken: it records the change abandoned before the scope was agreed")
	}
	return nil, fmt.Errorf("the ledger reaches no halt: %v", halt)
}

func (f FromEditing) Settle(next NextQuestion, halt Halt) (State, error) {
	switch h := halt.(type) {
	case Going:
		return Editing{Next: next, Round: f.Round, Direction: h.Direction, Sent: f.Sent}, nil
	case Stuck:
		return h, nil
	case Abandoned:
		return h, nil
	}
	return nil, fmt.Errorf("the ledger reaches no halt: %v", halt)
}

func (FromScoping) Review(Verdict, ReviewIndex, Latest, Counting, Saw) (State, error) {
	return nil, errors.New("the ledger is broken: it records the work done before the scope was agreed")
}

func (f FromEditing) Review(last Verdict, next ReviewIndex, latest Latest, counting Counting, seen Saw) (State, error) {
	switch l := last.(type) {
	case Unreviewed, SentBack, Fixing:
		return AgentReview{Review: next, Awaiting: Unreviewed{}, Latest: latest, Counting: counting}, nil
	case Unsettled:
		return AgentReview{Review: next, Awaiting: l, Latest: latest, Counting: counting}, nil
	case Clean:
		return HumanReview{Review: l.Review, Skip: f.Skip, Direction: counting.Direction, Threads: l.Threads, Change: Interdiff{From: seen, To: l.Saw}}, nil
	case Approved:
		return PR{Approval: l.Approval, Action: OpenPR{}}, nil
	}
	return nil, fmt.Errorf("the reviews in the ledger reach no verdict: %v", last)
}

func ParseState(facts Facts, headTree func() (string, error)) (State, error) {
	questions, err := entries("questions", facts.Questions())
	if err != nil {
		return nil, err
	}
	answers, err := entries("answers", facts.Answers())
	if err != nil {
		return nil, err
	}
	directions, err := entries("directions", facts.Directions())
	if err != nil {
		return nil, err
	}
	given, err := directionsOf(directions, facts.Direction)
	if err != nil {
		return nil, err
	}
	rounds, err := entries("rounds declared done", facts.Declarations())
	if err != nil {
		return nil, err
	}
	done := facts.LegacyDone()
	switch r := done.(type) {
	case Declared:
		rounds++
	case Undeclared:
	case Unknowable:
		return nil, fmt.Errorf("cannot read the done record in the ledger: %w", r.Err)
	default:
		return nil, fmt.Errorf("the done record in the ledger was not read: %v", done)
	}
	seen, latest, records, err := verdicts(facts.Reviews(), facts.Review, facts.Resolutions, facts.Resolution, facts.Dispute, func(review ReviewIndex, saw Saw) (Verdict, error) {
		return ParseThreads(review, saw, facts.Threads(review), func(id ThreadID) LedgerRead {
			return facts.Thread(review, id)
		}, func(id ThreadID) Count {
			return facts.Entries(review, id)
		}, func(id ThreadID, at EntryIndex) LedgerRead {
			return facts.Entry(review, id, at)
		}, func(id ThreadID) LedgerRead {
			return facts.Filed(review, id)
		})
	})
	if err != nil {
		return nil, err
	}
	recorded := facts.Approval
first:
	for _, verdict := range seen {
		switch v := verdict.(type) {
		case Clean:
			recorded = func(index ReviewIndex) LedgerRead {
				read := facts.Approval(index)
				if index != v.Review {
					return read
				}
				switch read.(type) {
				case Absent:
					return facts.LegacyApproval()
				case Present, Unreadable:
				}
				return read
			}
			break first
		case Unreviewed, SentBack, Unsettled, Approved, Fixing:
		}
	}
	round, last, sent, since, reviewed := Round(0), Verdict(Unreviewed{}), Sent(Unsent{}), Saw(Unkept{}), Saw(Unkept{})
	for index, verdict := range seen {
		last, sent = verdict, Unsent{}
		switch v := verdict.(type) {
		case SentBack:
			round, sent = round+1, v
		case Fixing:
			round, since = round+1, v.Saw
		case Clean:
			approved, err := approvalOf(recorded(v.Review))
			if err != nil {
				return nil, err
			}
			if index+1 < len(seen) {
				round++
				switch a := approved.(type) {
				case Approval:
					switch a.By.(type) {
					case ApprovedByHuman:
						since = Kept{Tree: a.Tree}
					case ApprovedByRule, ApprovedByUnknown:
					}
				case Unapproved:
				}
				continue
			}
			switch a := approved.(type) {
			case Approval:
				last, reviewed = Approved{Approval: a}, Kept{Tree: a.Tree}
			case Unapproved:
				switch v.Threads.(type) {
				case SettledThreads:
					reviewed = v.Saw
				case OpenThreads, UnfiledThreads:
				}
			}
		case Unreviewed, Unsettled, Approved:
		}
	}
	passing, progress, err := settle(reviewed, round, rounds, questions, answers, headTree)
	if err != nil {
		return nil, err
	}
	switch passing.(type) {
	case RoundPassed:
		round, last = round+1, Unreviewed{}
	case RoundHeld:
	}
	next := ReviewIndex(len(seen))
	from, err := agreed(facts.Decisions(), given, facts.Rescope, round, sent)
	if err != nil {
		return nil, err
	}
	switch progress.(type) {
	case Working:
		halt, err := halts(facts.Stops(), given, facts.Stop, records)
		if err != nil {
			return nil, err
		}
		return from.Settle(NextQuestion(answers), halt)
	case Asked:
		return Asking{From: from, Question: OpenQuestion(answers)}, nil
	case Finished:
	}
	halt, err := halts(facts.Stops(), given, facts.Stop, records)
	if err != nil {
		return nil, err
	}
	switch h := halt.(type) {
	case Going:
		counting := Counting{Direction: h.Direction, Reviews: []Review{}}
		for _, record := range records {
			if record.Direction == h.Direction {
				counting.Reviews = append(counting.Reviews, record.Review)
			}
		}
		return from.Review(last, next, latest, counting, since)
	case Stuck:
		return nil, errors.New("the ledger is broken: it records the work done while the change is stuck")
	case Abandoned:
		return h, nil
	}
	return nil, fmt.Errorf("the ledger reaches no halt: %v", halt)
}

func verdicts(reviewed Count, review func(ReviewIndex) LedgerRead, resolved func(ReviewIndex) Count, resolutions func(ReviewIndex, ResolutionIndex) LedgerRead, disputes func(ReviewIndex, FindingID) LedgerRead, discussed func(ReviewIndex, Saw) (Verdict, error)) ([]Verdict, Latest, []ReviewRecord, error) {
	count, err := entries("reviews", reviewed)
	if err != nil {
		return nil, nil, nil, err
	}
	seen, latest, records := make([]Verdict, 0, count), Latest(FirstRound{}), make([]ReviewRecord, 0, count)
	for index := range ReviewIndex(count) {
		var content []byte
		switch r := review(index).(type) {
		case Present:
			content = r.Content
		case Absent:
			return nil, nil, nil, fmt.Errorf("the ledger is broken: it counts %d reviews but holds no review %d", count, index)
		case Unreadable:
			return nil, nil, nil, fmt.Errorf("cannot read the review %d in the ledger: %w", index, r.Err)
		default:
			return nil, nil, nil, fmt.Errorf("the review %d in the ledger was not read: %v", index, r)
		}
		parsed, err := ParseRecord(content, latest)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("the ledger is broken: the review %d: %w", index, err)
		}
		recorded, err := parsed.Disputed(func(id FindingID) LedgerRead {
			return disputes(index, id)
		})
		if err != nil {
			return nil, nil, nil, fmt.Errorf("the ledger is broken: the review %d: %w", index, err)
		}
		latest, records = recorded, append(records, recorded)
		last, err := discussed(index, recorded.Saw)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, finding := range recorded.Review.Findings {
			switch finding.(type) {
			case Must:
				last = SentBack{Review: index, Latest: recorded}
			case Task, Imo, Nit:
			}
		}
		switch last.(type) {
		case SentBack:
			seen = append(seen, last)
			continue
		case Unreviewed, Unsettled, Clean, Approved, Fixing:
		}
		settled, err := entries(fmt.Sprintf("resolutions of the review %d", index), resolved(index))
		if err != nil {
			return nil, nil, nil, err
		}
		for at := range ResolutionIndex(settled) {
			var record []byte
			switch r := resolutions(index, at).(type) {
			case Present:
				record = r.Content
			case Absent:
				return nil, nil, nil, fmt.Errorf("the ledger is broken: it counts %d resolutions of the review %d but holds no resolution %d", settled, index, at)
			case Unreadable:
				return nil, nil, nil, fmt.Errorf("cannot read the resolution %d of the review %d in the ledger: %w", at, index, r.Err)
			default:
				return nil, nil, nil, fmt.Errorf("the resolution %d of the review %d in the ledger was not read: %v", at, index, r)
			}
			resolution, err := ParseResolution(record)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("the ledger is broken: the resolution %d of the review %d: %w", at, index, err)
			}
			if recorded, err = recorded.Settle(resolution); err != nil {
				return nil, nil, nil, fmt.Errorf("the ledger is broken: the resolution %d of the review %d %w", at, index, err)
			}
		}
		latest = recorded
		listed := recorded.Listing()
		for _, l := range listed {
			switch l.Standing.(type) {
			case Unresolved:
				last = Unsettled{Review: index, Next: ResolutionIndex(settled), Listed: listed}
			case Accepted, Declined:
			}
		}
		seen = append(seen, last)
	}
	return seen, latest, records, nil
}

func directionsOf(directions int, direction func(NextDirection) LedgerRead) ([]Direction, error) {
	given := make([]Direction, 0, directions)
	for index := range NextDirection(directions) {
		var content []byte
		switch r := direction(index).(type) {
		case Present:
			content = r.Content
		case Absent:
			return nil, fmt.Errorf("the ledger is broken: it counts %d directions but holds no direction %d", directions, index)
		case Unreadable:
			return nil, fmt.Errorf("cannot read the direction %d in the ledger: %w", index, r.Err)
		default:
			return nil, fmt.Errorf("the direction %d in the ledger was not read: %v", index, r)
		}
		parsed, err := ParseDirection(content)
		if err != nil {
			return nil, fmt.Errorf("the ledger is broken: the direction %d: %w", index, err)
		}
		given = append(given, parsed)
	}
	return given, nil
}

func scopeOf(decisions LedgerRead, given []Direction, rescoped func(NextDirection) LedgerRead) (Scope, error) {
	agreeing, current := Agreeing(FirstScope{}), decisions
	for index, direction := range given {
		switch direction.Choice.(type) {
		case Rescope:
			agreeing, current = Rescoped{Direction: NextDirection(index)}, rescoped(NextDirection(index))
		case Redirect, Abandon:
		}
	}
	switch r := current.(type) {
	case Absent:
		return Unscoped{Agreeing: agreeing}, nil
	case Unreadable:
		return nil, fmt.Errorf("cannot read the ledger: %w", r.Err)
	case Present:
		parsed, err := ParseDecisions(r.Content)
		if err != nil {
			return nil, fmt.Errorf("the ledger is broken: %w", err)
		}
		return Scoped{Decisions: parsed}, nil
	}
	return nil, fmt.Errorf("the ledger was not read: %v", decisions)
}

func agreed(decisions LedgerRead, given []Direction, rescoped func(NextDirection) LedgerRead, round Round, sent Sent) (AskedFrom, error) {
	scope, err := scopeOf(decisions, given, rescoped)
	if err != nil {
		return nil, err
	}
	switch s := scope.(type) {
	case Unscoped:
		return FromScoping(s), nil
	case Scoped:
		return FromEditing{Round: round, Skip: s.Decisions.Skip, Sent: sent}, nil
	}
	return nil, fmt.Errorf("the scope of the change is in no standing: %v", scope)
}

func approvalOf(approval LedgerRead) (ApprovalRead, error) {
	switch r := approval.(type) {
	case Absent:
		return Unapproved{}, nil
	case Unreadable:
		return nil, fmt.Errorf("cannot read the approval in the ledger: %w", r.Err)
	case Present:
		parsed, err := ParseApproval(r.Content)
		if err != nil {
			return nil, fmt.Errorf("the ledger is broken: %w", err)
		}
		return parsed, nil
	}
	return nil, fmt.Errorf("the approval in the ledger was not read: %v", approval)
}

func halts(stopped Count, given []Direction, stop func(NextDirection) LedgerRead, records []ReviewRecord) (Halt, error) {
	for index, direction := range given {
		switch direction.Choice.(type) {
		case Abandon:
			if index+1 < len(given) {
				return nil, fmt.Errorf("the ledger is broken: it records %d directions after the change was abandoned by the direction %d", len(given)-index-1, index)
			}
			return Abandoned{}, nil
		case Redirect, Rescope:
		}
	}
	stops, err := entries("stops", stopped)
	if err != nil {
		return nil, err
	}
	directions := len(given)
	direction := NextDirection(directions)
	halt, diverged := Halt(Going{Direction: direction}), 0
	for _, record := range records {
		switch c := record.Convergence.(type) {
		case Diverged:
			if record.Direction == direction {
				halt = Stuck{Direction: direction, Cause: c}
				continue
			}
			diverged++
		case Converging:
		}
	}
	switch stops + diverged - directions {
	case 0:
		return halt, nil
	case 1:
		cause, err := ParseStop(stop(direction))
		if err != nil {
			return nil, err
		}
		return Stuck{Direction: direction, Cause: cause}, nil
	}
	return nil, fmt.Errorf("the ledger is broken: it holds %d stops and %d reviews that did not converge but %d directions", stops, diverged, directions)
}

func entries(what string, count Count) (int, error) {
	switch c := count.(type) {
	case Counted:
		return c.Entries, nil
	case Uncountable:
		return 0, fmt.Errorf("cannot count the %s in the ledger: %w", what, c.Err)
	}
	return 0, fmt.Errorf("the %s in the ledger were not counted: %v", what, count)
}
