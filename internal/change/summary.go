package change

import (
	"encoding"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Summarized struct {
	Noted    Noted
	Threads  []RecordedThread
	Approval Approval
}

func ParseSummarized(facts Facts, approval Approval, question func(OpenQuestion) LedgerRead, answer func(OpenQuestion) LedgerRead) (Summarized, error) {
	noted, err := ParseNoted(facts, question, answer)
	if err != nil {
		return Summarized{}, err
	}
	reviews, err := entries("reviews", facts.Reviews())
	if err != nil {
		return Summarized{}, err
	}
	if reviews == 0 {
		return Summarized{}, errors.New("the ledger is broken: it holds an approval but no review")
	}
	approved := ReviewIndex(reviews - 1)
	threads, err := recordedThreadsOf(approved, facts.Threads(approved), func(id ThreadID) LedgerRead {
		return facts.Thread(approved, id)
	}, func(id ThreadID) Count {
		return facts.Entries(approved, id)
	}, func(id ThreadID, at EntryIndex) LedgerRead {
		return facts.Entry(approved, id, at)
	})
	if err != nil {
		return Summarized{}, err
	}
	return Summarized{Noted: noted, Threads: threads, Approval: approval}, nil
}

func Summary(summarized Summarized) (string, error) {
	bodies, err := NoteBodies(summarized.Noted)
	if err != nil {
		return "", err
	}
	for _, thread := range summarized.Threads {
		at := thread.Comment.At
		var side string
		switch at.Side.(type) {
		case NewSide:
			side = "new"
		case OldSide:
			side = "old"
		}
		fields := []noteField{
			{key: "file", items: []string{at.File}},
			{key: "side", items: []string{side}},
			{key: "start", items: []string{strconv.Itoa(at.Start)}},
			{key: "end", items: []string{strconv.Itoa(at.End)}},
			{key: "answer", items: []string{string(thread.Comment.Answer)}},
		}
		for _, turn := range thread.Turns {
			var given Classification
			switch t := turn.(type) {
			case ThreadAnswer:
				fields, given = append(fields, noteField{key: "answer", items: []string{string(t.Answer)}}), t.Classification
			case Reply:
				stance, err := t.Stance.MarshalText()
				if err != nil {
					return "", err
				}
				fields, given = append(fields, noteField{key: "stance", items: []string{string(stance)}}, noteField{key: "grounds", items: []string{string(t.Grounds)}}), t.Classification
			case Resolve:
				fields, given = append(fields, noteField{key: "answer", items: []string{string(t.Answer)}}, noteField{key: "choice", items: []string{resolve}}), t.Classification
			}
			named := []encoding.TextMarshaler{}
			switch severity := given.Severity.(type) {
			case ReadAsMust:
				named = append(named, severity)
			case ReadAsImo:
				named = append(named, severity)
			case ReadAsNit:
				named = append(named, severity)
			case ReadAsTask:
				named = append(named, severity)
			case Unread:
			}
			for _, severity := range named {
				name, err := severity.MarshalText()
				if err != nil {
					return "", err
				}
				fields = append(fields, noteField{key: "severity", items: []string{string(name)}})
			}
			switch given.ShiftRight.(type) {
			case ShiftedRight:
				fields = append(fields, noteField{key: "shift-right", items: []string{"true"}})
			case NotShiftedRight:
				fields = append(fields, noteField{key: "shift-right", items: []string{"false"}})
			case Unmarked:
			}
		}
		bodies = append(bodies, noteBody("HumanReview", fields...))
	}
	approval := []noteField{{key: "tree", items: []string{string(summarized.Approval.Tree)}}}
	switch by := summarized.Approval.By.(type) {
	case ApprovedByHuman:
		approval = append(approval, noteField{key: "by", items: []string{fmt.Sprint(by)}})
	case ApprovedByRule:
		approval = append(approval, noteField{key: "by", items: []string{fmt.Sprint(by)}}, noteField{key: "rules", items: by.Rules})
	case ApprovedByUnknown:
	}
	notes := strings.Join(append(bodies, noteBody("Approval", approval...)), "\n\n")
	longest, run := 0, 0
	for _, r := range notes {
		run++
		if r != '`' {
			run = 0
		}
		longest = max(longest, run)
	}
	fence := strings.Repeat("`", max(3, longest+1))
	return fence + "\n" + notes + "\n" + fence, nil
}
