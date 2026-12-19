package ledger

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/toms74209200/aoni/internal/change"
)

type Ledger struct {
	Name           string
	Hold           func() change.Holding
	Read           func() change.LedgerRead
	LegacyDone     func() change.Declaration
	Rounds         func() change.Count
	Asked          func() change.Count
	Answered       func() change.Count
	AskedQuestion  func(change.OpenQuestion) change.LedgerRead
	GivenAnswer    func(change.OpenQuestion) change.LedgerRead
	Stopped        func() change.Count
	Directed       func() change.Count
	Direction      func(change.NextDirection) change.LedgerRead
	Rescoped       func(change.NextDirection) change.LedgerRead
	Stops          func(change.NextDirection) change.LedgerRead
	Failures       func(change.Round, change.NextDirection) change.Count
	Reviewed       func() change.Count
	Findings       func(change.ReviewIndex) change.LedgerRead
	Resolved       func(change.ReviewIndex) change.Count
	Settled        func(change.ReviewIndex, change.ResolutionIndex) change.LedgerRead
	Disputed       func(change.ReviewIndex, change.FindingID) change.LedgerRead
	Threads        func(change.ReviewIndex) change.Count
	Thread         func(change.ReviewIndex, change.ThreadID) change.LedgerRead
	Entries        func(change.ReviewIndex, change.ThreadID) change.Count
	Entry          func(change.ReviewIndex, change.ThreadID, change.EntryIndex) change.LedgerRead
	Filed          func(change.ReviewIndex, change.ThreadID) change.LedgerRead
	Approval       func(change.ReviewIndex) change.LedgerRead
	LegacyApproval func() change.LedgerRead
	Record         func(change.Decisions) change.Recording
	Rescope        func(change.NextDirection, change.Decisions) change.Recording
	Ask            func(change.NextQuestion, change.Question) change.Recording
	Answer         func(change.OpenQuestion, change.Answer) change.Recording
	Declare        func(change.Round) change.Recording
	Fail           func(change.Round, change.NextDirection, change.FailedRun) change.Recording
	Stop           func(change.NextDirection) change.Recording
	StopOverBudget func(change.NextDirection, change.OverBudget) change.Recording
	Timings        func(change.NextDirection) change.Count
	Timing         func(change.NextDirection, change.TimingIndex) change.LedgerRead
	Time           func(change.NextDirection, change.TimingIndex, change.Overruns) change.Recording
	RuleRuns       RuleRuns
	Direct         func(change.NextDirection, change.Direction) change.Recording
	Review         func(change.ReviewIndex, change.ReviewRecord) change.Recording
	Resolve        func(change.ReviewIndex, change.ResolutionIndex, change.Resolution) change.Recording
	Dispute        func(change.ReviewIndex, change.FindingID, change.Dispute) change.Recording
	Comment        func(change.ReviewIndex, change.ThreadID, change.Comment) change.Recording
	Add            func(change.ReviewIndex, change.ThreadID, change.EntryIndex, change.Turn) change.Recording
	CopyComment    func(change.ReviewIndex, change.ThreadID, change.CopiedComment) change.Recording
	CopyAnswer     func(change.ReviewIndex, change.ThreadID, change.EntryIndex, change.CopiedAnswer) change.Recording
	File           func(change.ReviewIndex, change.ThreadID) change.Recording
	Approve        func(change.ReviewIndex, change.Approval) change.Recording
	Screens        func(change.ReviewIndex) change.Count
	Screen         func(change.ReviewIndex, change.ScreenIndex, change.ScreenRecord) change.Recording
	ScreenOpened   func(change.ReviewIndex, change.ScreenIndex) change.LedgerRead
	ScreenMarked   func(change.ReviewIndex, change.ScreenIndex, change.ScreenMark) change.LedgerRead
	Statistics     func() change.Count
	Statistic      func(change.StatisticIndex) change.LedgerRead
	Measure        func(change.StatisticIndex, change.MergedChange) change.Recording
	ReviewWorkflow func(change.StatisticIndex) change.Recording
	DirectProcess  func(change.StatisticIndex, change.HumanDirection) change.Recording
	EditPassed     func() change.LedgerRead
	EditFailed     func() change.LedgerRead
	EditMisbehaved func() change.LedgerRead
	PassEdit       func(change.EditPass) error
	FailEdit       func(change.EditFailure) error
	MisbehaveEdit  func(change.EditMisbehavior) error
	Spend          func(change.Tokens) change.Recording
	Spent          func() ([][]byte, error)
}

type RuleRuns struct {
	Count  func(change.NextDirection) change.Count
	Read   func(change.NextDirection, change.RuleRunIndex) change.LedgerRead
	Record func(change.NextDirection, change.RuleRunIndex, change.TransitionRun) change.Recording
}

func Open(commonDir string, branch string, creation change.Known) Ledger {
	name := fmt.Sprintf("%x", sha256.Sum256([]byte(creation.Entry)))
	dir := filepath.Join(commonDir, "aoni", "changes", branch, name)
	path := filepath.Join(dir, "decisions.json")
	legacyDone := filepath.Join(dir, "done")
	legacyApproval := filepath.Join(dir, "approval.json")
	statistics := filepath.Join(commonDir, "aoni", "statistics")
	temporary := filepath.Join(commonDir, "aoni", "temporary")
	editPassed := filepath.Join(dir, "edit", "passed.json")
	editFailed := filepath.Join(dir, "edit", "failed.json")
	editMisbehaved := filepath.Join(dir, "edit", "misbehaved.json")
	tokens := filepath.Join(dir, "tokens")
	count := func(records string) func() change.Count {
		return func() change.Count {
			entries, err := os.ReadDir(records)
			if errors.Is(err, fs.ErrNotExist) {
				return change.Counted{}
			}
			if err != nil {
				return change.Uncountable{Err: err}
			}
			return change.Counted{Entries: len(entries)}
		}
	}
	read := func(path string) change.LedgerRead {
		content, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			return change.Absent{}
		}
		if err != nil {
			return change.Unreadable{Err: err}
		}
		return change.Present{Content: content}
	}
	link := func(target string, data []byte) change.Recording {
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return change.RecordFailed{Err: err}
		}
		if err := os.MkdirAll(temporary, 0o755); err != nil {
			return change.RecordFailed{Err: err}
		}
		file, err := os.CreateTemp(temporary, ".record-*.json")
		if err != nil {
			return change.RecordFailed{Err: err}
		}
		_, err = file.Write(data)
		err = errors.Join(err, file.Close())
		if err == nil {
			err = os.Link(file.Name(), target)
		}
		return change.ParseRecording(err, os.Remove(file.Name()))
	}
	write := func(target string, record any) change.Recording {
		data, err := json.Marshal(record)
		if err != nil {
			return change.RecordFailed{Err: err}
		}
		return link(target, append(data, '\n'))
	}
	replace := func(target string, record any) error {
		data, err := json.Marshal(record)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		file, err := os.CreateTemp(filepath.Dir(target), ".record-*.json")
		if err != nil {
			return err
		}
		_, err = file.Write(append(data, '\n'))
		err = errors.Join(err, file.Close())
		if err == nil {
			err = os.Rename(file.Name(), target)
		}
		if err != nil {
			return errors.Join(err, os.Remove(file.Name()))
		}
		return nil
	}
	return Ledger{
		Name: name,
		Hold: func() change.Holding {
			lock, err := os.Open(commonDir)
			if err != nil {
				return change.Unheld{Err: err}
			}
			if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
				return change.Unheld{Err: errors.Join(err, lock.Close())}
			}
			return change.Held{Release: lock.Close}
		},
		Read: func() change.LedgerRead {
			return read(path)
		},
		LegacyDone: func() change.Declaration {
			_, err := os.Lstat(legacyDone)
			if errors.Is(err, fs.ErrNotExist) {
				return change.Undeclared{}
			}
			if err != nil {
				return change.Unknowable{Err: err}
			}
			return change.Declared{}
		},
		Rounds:   count(filepath.Join(dir, "declarations")),
		Asked:    count(filepath.Join(dir, "questions")),
		Answered: count(filepath.Join(dir, "answers")),
		AskedQuestion: func(question change.OpenQuestion) change.LedgerRead {
			return read(filepath.Join(dir, "questions", fmt.Sprintf("%d.json", question)))
		},
		GivenAnswer: func(question change.OpenQuestion) change.LedgerRead {
			return read(filepath.Join(dir, "answers", fmt.Sprintf("%d.json", question)))
		},
		Stopped:  count(filepath.Join(dir, "stops")),
		Directed: count(filepath.Join(dir, "directions")),
		Direction: func(direction change.NextDirection) change.LedgerRead {
			return read(filepath.Join(dir, "directions", fmt.Sprintf("%d.json", direction)))
		},
		Rescoped: func(direction change.NextDirection) change.LedgerRead {
			return read(filepath.Join(dir, "rescopes", fmt.Sprintf("%d.json", direction)))
		},
		Stops: func(direction change.NextDirection) change.LedgerRead {
			return read(filepath.Join(dir, "stops", fmt.Sprintf("%d", direction)))
		},
		Failures: func(round change.Round, direction change.NextDirection) change.Count {
			return count(filepath.Join(dir, "failures", fmt.Sprintf("%d", round), fmt.Sprintf("%d", direction)))()
		},
		Reviewed: count(filepath.Join(dir, "reviews")),
		Findings: func(index change.ReviewIndex) change.LedgerRead {
			return read(filepath.Join(dir, "reviews", fmt.Sprintf("%d.json", index)))
		},
		Resolved: func(review change.ReviewIndex) change.Count {
			return count(filepath.Join(dir, "resolutions", fmt.Sprintf("%d", review)))()
		},
		Settled: func(review change.ReviewIndex, index change.ResolutionIndex) change.LedgerRead {
			return read(filepath.Join(dir, "resolutions", fmt.Sprintf("%d", review), fmt.Sprintf("%d.json", index)))
		},
		Disputed: func(review change.ReviewIndex, id change.FindingID) change.LedgerRead {
			return read(filepath.Join(dir, "disputes", fmt.Sprintf("%d", review), fmt.Sprintf("%d.json", id)))
		},
		Threads: func(review change.ReviewIndex) change.Count {
			return count(filepath.Join(dir, "threads", fmt.Sprintf("%d", review)))()
		},
		Thread: func(review change.ReviewIndex, id change.ThreadID) change.LedgerRead {
			return read(filepath.Join(dir, "threads", fmt.Sprintf("%d", review), fmt.Sprintf("%d.json", id)))
		},
		Entries: func(review change.ReviewIndex, id change.ThreadID) change.Count {
			return count(filepath.Join(dir, "entries", fmt.Sprintf("%d", review), fmt.Sprintf("%d", id)))()
		},
		Entry: func(review change.ReviewIndex, id change.ThreadID, at change.EntryIndex) change.LedgerRead {
			return read(filepath.Join(dir, "entries", fmt.Sprintf("%d", review), fmt.Sprintf("%d", id), fmt.Sprintf("%d.json", at)))
		},
		Filed: func(review change.ReviewIndex, id change.ThreadID) change.LedgerRead {
			return read(filepath.Join(dir, "filed", fmt.Sprintf("%d", review), fmt.Sprintf("%d", id)))
		},
		Approval: func(review change.ReviewIndex) change.LedgerRead {
			return read(filepath.Join(dir, "approvals", fmt.Sprintf("%d.json", review)))
		},
		LegacyApproval: func() change.LedgerRead {
			return read(legacyApproval)
		},
		Record: func(decisions change.Decisions) change.Recording {
			return write(path, decisions)
		},
		Rescope: func(direction change.NextDirection, decisions change.Decisions) change.Recording {
			return write(filepath.Join(dir, "rescopes", fmt.Sprintf("%d.json", direction)), decisions)
		},
		Ask: func(next change.NextQuestion, question change.Question) change.Recording {
			return write(filepath.Join(dir, "questions", fmt.Sprintf("%d.json", next)), question)
		},
		Answer: func(open change.OpenQuestion, answer change.Answer) change.Recording {
			return write(filepath.Join(dir, "answers", fmt.Sprintf("%d.json", open)), answer)
		},
		Declare: func(round change.Round) change.Recording {
			return link(filepath.Join(dir, "declarations", fmt.Sprintf("%d", round)), nil)
		},
		Fail: func(round change.Round, direction change.NextDirection, failure change.FailedRun) change.Recording {
			return link(filepath.Join(dir, "failures", fmt.Sprintf("%d", round), fmt.Sprintf("%d", direction), fmt.Sprintf("%d", failure)), nil)
		},
		Stop: func(direction change.NextDirection) change.Recording {
			return link(filepath.Join(dir, "stops", fmt.Sprintf("%d", direction)), nil)
		},
		StopOverBudget: func(direction change.NextDirection, over change.OverBudget) change.Recording {
			return write(filepath.Join(dir, "stops", fmt.Sprintf("%d", direction)), over)
		},
		Timings: func(direction change.NextDirection) change.Count {
			return count(filepath.Join(dir, "timings", fmt.Sprintf("%d", direction)))()
		},
		Timing: func(direction change.NextDirection, index change.TimingIndex) change.LedgerRead {
			return read(filepath.Join(dir, "timings", fmt.Sprintf("%d", direction), fmt.Sprintf("%d.json", index)))
		},
		Time: func(direction change.NextDirection, index change.TimingIndex, overruns change.Overruns) change.Recording {
			return write(filepath.Join(dir, "timings", fmt.Sprintf("%d", direction), fmt.Sprintf("%d.json", index)), overruns)
		},
		RuleRuns: RuleRuns{
			Count: func(direction change.NextDirection) change.Count {
				return count(filepath.Join(dir, "rule-runs", fmt.Sprintf("%d", direction)))()
			},
			Read: func(direction change.NextDirection, index change.RuleRunIndex) change.LedgerRead {
				return read(filepath.Join(dir, "rule-runs", fmt.Sprintf("%d", direction), fmt.Sprintf("%d.json", index)))
			},
			Record: func(direction change.NextDirection, index change.RuleRunIndex, run change.TransitionRun) change.Recording {
				return write(filepath.Join(dir, "rule-runs", fmt.Sprintf("%d", direction), fmt.Sprintf("%d.json", index)), run)
			},
		},
		Direct: func(next change.NextDirection, direction change.Direction) change.Recording {
			return write(filepath.Join(dir, "directions", fmt.Sprintf("%d.json", next)), direction)
		},
		Review: func(index change.ReviewIndex, review change.ReviewRecord) change.Recording {
			return write(filepath.Join(dir, "reviews", fmt.Sprintf("%d.json", index)), review)
		},
		Resolve: func(review change.ReviewIndex, index change.ResolutionIndex, resolution change.Resolution) change.Recording {
			return write(filepath.Join(dir, "resolutions", fmt.Sprintf("%d", review), fmt.Sprintf("%d.json", index)), resolution)
		},
		Dispute: func(review change.ReviewIndex, id change.FindingID, dispute change.Dispute) change.Recording {
			return write(filepath.Join(dir, "disputes", fmt.Sprintf("%d", review), fmt.Sprintf("%d.json", id)), dispute)
		},
		Comment: func(review change.ReviewIndex, id change.ThreadID, comment change.Comment) change.Recording {
			return write(filepath.Join(dir, "threads", fmt.Sprintf("%d", review), fmt.Sprintf("%d.json", id)), comment)
		},
		Add: func(review change.ReviewIndex, id change.ThreadID, at change.EntryIndex, turn change.Turn) change.Recording {
			return write(filepath.Join(dir, "entries", fmt.Sprintf("%d", review), fmt.Sprintf("%d", id), fmt.Sprintf("%d.json", at)), turn)
		},
		CopyComment: func(review change.ReviewIndex, id change.ThreadID, comment change.CopiedComment) change.Recording {
			return write(filepath.Join(dir, "threads", fmt.Sprintf("%d", review), fmt.Sprintf("%d.json", id)), comment)
		},
		CopyAnswer: func(review change.ReviewIndex, id change.ThreadID, at change.EntryIndex, answer change.CopiedAnswer) change.Recording {
			return write(filepath.Join(dir, "entries", fmt.Sprintf("%d", review), fmt.Sprintf("%d", id), fmt.Sprintf("%d.json", at)), answer)
		},
		File: func(review change.ReviewIndex, id change.ThreadID) change.Recording {
			return link(filepath.Join(dir, "filed", fmt.Sprintf("%d", review), fmt.Sprintf("%d", id)), nil)
		},
		Approve: func(review change.ReviewIndex, approval change.Approval) change.Recording {
			return write(filepath.Join(dir, "approvals", fmt.Sprintf("%d.json", review)), approval)
		},
		Screens: func(review change.ReviewIndex) change.Count {
			started, err := filepath.Glob(filepath.Join(dir, "screens", fmt.Sprintf("%d", review), "*.json"))
			if err != nil {
				return change.Uncountable{Err: err}
			}
			return change.Counted{Entries: len(started)}
		},
		Screen: func(review change.ReviewIndex, index change.ScreenIndex, record change.ScreenRecord) change.Recording {
			screens := filepath.Join(dir, "screens", fmt.Sprintf("%d", review))
			switch r := record.(type) {
			case change.ScreenStart:
				return write(filepath.Join(screens, fmt.Sprintf("%d.json", index)), r)
			case change.EntryShown:
				return link(filepath.Join(screens, fmt.Sprintf("%d", index), "shown", fmt.Sprintf("%d", r.Thread), fmt.Sprintf("%d", r.Entry)), nil)
			case change.EntryClassified:
				return link(filepath.Join(screens, fmt.Sprintf("%d", index), "classified", fmt.Sprintf("%d", r.Thread), fmt.Sprintf("%d", r.Entry)), nil)
			case change.ScreenStop:
				return link(filepath.Join(screens, fmt.Sprintf("%d", index), "stop"), nil)
			}
			return change.RecordFailed{Err: fmt.Errorf("the record of the review screen is of no kind: %v", record)}
		},
		ScreenOpened: func(review change.ReviewIndex, index change.ScreenIndex) change.LedgerRead {
			return read(filepath.Join(dir, "screens", fmt.Sprintf("%d", review), fmt.Sprintf("%d.json", index)))
		},
		ScreenMarked: func(review change.ReviewIndex, index change.ScreenIndex, mark change.ScreenMark) change.LedgerRead {
			marks := filepath.Join(dir, "screens", fmt.Sprintf("%d", review), fmt.Sprintf("%d", index))
			switch m := mark.(type) {
			case change.EntryShown:
				return read(filepath.Join(marks, "shown", fmt.Sprintf("%d", m.Thread), fmt.Sprintf("%d", m.Entry)))
			case change.EntryClassified:
				return read(filepath.Join(marks, "classified", fmt.Sprintf("%d", m.Thread), fmt.Sprintf("%d", m.Entry)))
			}
			return change.Unreadable{Err: fmt.Errorf("the mark of the review screen is of no kind: %v", mark)}
		},
		Statistics: count(statistics),
		Statistic: func(index change.StatisticIndex) change.LedgerRead {
			return read(filepath.Join(statistics, fmt.Sprintf("%d.json", index)))
		},
		Measure: func(index change.StatisticIndex, merged change.MergedChange) change.Recording {
			return write(filepath.Join(statistics, fmt.Sprintf("%d.json", index)), merged)
		},
		ReviewWorkflow: func(index change.StatisticIndex) change.Recording {
			return write(filepath.Join(statistics, fmt.Sprintf("%d.json", index)), change.WorkflowReview{})
		},
		DirectProcess: func(index change.StatisticIndex, direction change.HumanDirection) change.Recording {
			return write(filepath.Join(statistics, fmt.Sprintf("%d.json", index)), direction)
		},
		EditPassed: func() change.LedgerRead {
			return read(editPassed)
		},
		EditFailed: func() change.LedgerRead {
			return read(editFailed)
		},
		EditMisbehaved: func() change.LedgerRead {
			return read(editMisbehaved)
		},
		PassEdit: func(pass change.EditPass) error {
			return replace(editPassed, pass)
		},
		FailEdit: func(failure change.EditFailure) error {
			return replace(editFailed, failure)
		},
		MisbehaveEdit: func(misbehavior change.EditMisbehavior) error {
			return replace(editMisbehaved, misbehavior)
		},
		Spend: func(spent change.Tokens) change.Recording {
			return write(filepath.Join(tokens, rand.Text()+".json"), spent)
		},
		Spent: func() ([][]byte, error) {
			entries, err := os.ReadDir(tokens)
			if errors.Is(err, fs.ErrNotExist) {
				return nil, nil
			}
			if err != nil {
				return nil, err
			}
			records := make([][]byte, 0, len(entries))
			for _, entry := range entries {
				content, err := os.ReadFile(filepath.Join(tokens, entry.Name()))
				if err != nil {
					return nil, err
				}
				records = append(records, content)
			}
			return records, nil
		},
	}
}
