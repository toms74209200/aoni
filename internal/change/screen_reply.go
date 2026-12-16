package change

import "fmt"

type ScreenReply struct {
	Thread  ThreadID
	Mark    ScreenMark
	Comment ScreenComment
}

func ParseReplies(copied ScreenCopy, open []ListedThread, marked func(ScreenMark) LedgerRead) ([]ScreenReply, error) {
	screened := map[ThreadID]bool{}
	for _, thread := range copied.Threads {
		screened[thread] = true
	}
	replies := []ScreenReply{}
	for _, thread := range open {
		if !screened[thread.ID] {
			continue
		}
		said, err := spokenOf(thread)
		if err != nil {
			return nil, err
		}
		for at, entry := range thread.Entries[1:] {
			if copied.Shown[EntryShown{Thread: thread.ID, Entry: EntryIndex(at)}] {
				continue
			}
			candidates := []ScreenReply{}
			switch entry.(type) {
			case Reply:
				candidates = append(candidates, ScreenReply{Thread: thread.ID, Mark: EntryShown{Thread: thread.ID, Entry: EntryIndex(at)}, Comment: said[at+1].Words})
			case Answer, ThreadAnswer:
			}
			switch c := said[at+1].Classifying.(type) {
			case ClassifiedAs:
				candidates = append(candidates, ScreenReply{Thread: thread.ID, Mark: EntryClassified{Thread: thread.ID, Entry: EntryIndex(at)}, Comment: c.Comment})
			case Unclassifying:
			}
			for _, candidate := range candidates {
				switch r := marked(candidate.Mark).(type) {
				case Absent:
					replies = append(replies, candidate)
				case Present:
				case Unreadable:
					return nil, fmt.Errorf("cannot read whether the review screen shows the entry %d of the thread %d in the ledger: %w", at, thread.ID, r.Err)
				}
			}
		}
	}
	return replies, nil
}

func ShownOnce(claim func(ScreenMark) Recording, add func(ScreenComment) error) func(ScreenReply) error {
	return func(reply ScreenReply) error {
		switch c := claim(reply.Mark).(type) {
		case Recorded:
			return add(reply.Comment)
		case Preempted:
			return nil
		case RecordFailed:
			return fmt.Errorf("cannot record in the ledger that the review screen shows it: %w", c.Err)
		}
		return fmt.Errorf("whether the review screen shows it was not recorded in the ledger: %v", reply.Mark)
	}
}
