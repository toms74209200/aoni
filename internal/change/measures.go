package change

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type Tally int

type LeadTime time.Duration

type Measures struct {
	Rounds            Tally    `json:"rounds"`
	MustFindings      Tally    `json:"must-findings"`
	FailedRuns        Tally    `json:"failed-runs"`
	Stuck             Tally    `json:"stuck"`
	Questions         Tally    `json:"questions"`
	ChangedLines      Tally    `json:"changed-lines"`
	LeadTime          LeadTime `json:"lead-time"`
	MustThreads       Tally    `json:"must-threads"`
	ShiftRightThreads Tally    `json:"shift-right-threads"`
	Tokens            *Tokens  `json:"tokens,omitempty"`
}

func (l LeadTime) MarshalJSON() ([]byte, error) {
	return strconv.AppendInt(nil, int64(l/LeadTime(time.Minute)), 10), nil
}

func (t *Tally) UnmarshalJSON(content []byte) error {
	var count int
	if err := json.Unmarshal(content, &count); err != nil {
		return fmt.Errorf("the tally is not a whole number: %w", err)
	}
	if count < 0 {
		return fmt.Errorf("the tally %d is negative", count)
	}
	*t = Tally(count)
	return nil
}

func (l *LeadTime) UnmarshalJSON(content []byte) error {
	var minutes int64
	if err := json.Unmarshal(content, &minutes); err != nil {
		return fmt.Errorf("the lead time is not a whole number of minutes: %w", err)
	}
	if minutes < 0 {
		return fmt.Errorf("the lead time of %d minutes is negative", minutes)
	}
	*l = LeadTime(time.Duration(minutes) * time.Minute)
	return nil
}

func ParseMeasures(facts Facts, changedLines func() (string, error), tokens *Tokens, created Known, now time.Time) (Measures, []MustThread, error) {
	rounds, err := entries("rounds declared done", facts.Declarations())
	if err != nil {
		return Measures{}, nil, err
	}
	done := facts.LegacyDone()
	switch r := done.(type) {
	case Declared:
		rounds++
	case Undeclared:
	case Unknowable:
		return Measures{}, nil, fmt.Errorf("cannot read the done record in the ledger: %w", r.Err)
	default:
		return Measures{}, nil, fmt.Errorf("the done record in the ledger was not read: %v", done)
	}
	reviews, err := entries("reviews", facts.Reviews())
	if err != nil {
		return Measures{}, nil, err
	}
	musts, diverged, latest, shiftedRight := 0, 0, Latest(FirstRound{}), 0
	var listed []MustThread
	for index := range ReviewIndex(reviews) {
		var content []byte
		switch r := facts.Review(index).(type) {
		case Present:
			content = r.Content
		case Absent:
			return Measures{}, nil, fmt.Errorf("the ledger is broken: it counts %d reviews but holds no review %d", reviews, index)
		case Unreadable:
			return Measures{}, nil, fmt.Errorf("cannot read the review %d in the ledger: %w", index, r.Err)
		default:
			return Measures{}, nil, fmt.Errorf("the review %d in the ledger was not read: %v", index, r)
		}
		record, err := ParseRecord(content, latest)
		if err != nil {
			return Measures{}, nil, fmt.Errorf("the ledger is broken: the review %d: %w", index, err)
		}
		latest = record
		musts += len(record.Musts())
		switch record.Convergence.(type) {
		case Diverged:
			diverged++
		case Converging:
		}
		threads, err := recordedThreadsOf(index, facts.Threads(index), func(id ThreadID) LedgerRead {
			return facts.Thread(index, id)
		}, func(id ThreadID) Count {
			return facts.Entries(index, id)
		}, func(id ThreadID, at EntryIndex) LedgerRead {
			return facts.Entry(index, id, at)
		})
		if err != nil {
			return Measures{}, nil, err
		}
		discussions, err := discussionsOf(index, threads, func(id ThreadID) LedgerRead {
			return facts.Filed(index, id)
		})
		if err != nil {
			return Measures{}, nil, err
		}
		for _, closed := range discussions.resolved() {
			switch closed.Classification.Severity.(type) {
			case ReadAsMust:
				thread := threads[closed.ID-1]
				opening := ThreadAnswer{Answer: thread.Comment.Answer, Classification: unclassified}
				listed = append(listed, MustThread{At: thread.Comment.At, Entries: append([]Turn{opening}, thread.Turns...)})
			case Unread, ReadAsImo, ReadAsNit, ReadAsTask:
			}
			switch closed.Classification.ShiftRight.(type) {
			case ShiftedRight:
				shiftedRight++
			case Unmarked, NotShiftedRight:
			}
		}
	}
	stops, err := entries("stops", facts.Stops())
	if err != nil {
		return Measures{}, nil, err
	}
	directions, err := entries("directions", facts.Directions())
	if err != nil {
		return Measures{}, nil, err
	}
	failed := 0
	for round := range Round(rounds) {
		for direction := range NextDirection(directions + 1) {
			runs, err := entries(fmt.Sprintf("failed runs of the round %d after the direction %d", round, direction), facts.Failures(round, direction))
			if err != nil {
				return Measures{}, nil, err
			}
			failed += runs
		}
	}
	questions, err := entries("questions", facts.Questions())
	if err != nil {
		return Measures{}, nil, err
	}
	numstat, err := changedLines()
	if err != nil {
		return Measures{}, nil, fmt.Errorf("cannot read the lines changed since the branch was created: %w", err)
	}
	lines, err := ParseChangedLines(numstat)
	if err != nil {
		return Measures{}, nil, fmt.Errorf("git gave no lines changed since the branch was created: %w", err)
	}
	return Measures{
		Rounds:            Tally(rounds),
		MustFindings:      Tally(musts),
		FailedRuns:        Tally(failed),
		Stuck:             Tally(stops + diverged),
		Questions:         Tally(questions),
		ChangedLines:      lines,
		LeadTime:          LeadTime(max(now.Sub(time.Unix(created.At, 0)), 0)),
		MustThreads:       Tally(len(listed)),
		ShiftRightThreads: Tally(shiftedRight),
		Tokens:            tokens,
	}, listed, nil
}
