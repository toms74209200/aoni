package change

import "fmt"

type ScreenReply struct {
	Shown   EntryShown
	Comment ScreenComment
}

func ParseReplies(copied ScreenCopy, open []ListedThread, shown func(ThreadID, EntryIndex) LedgerRead) ([]ScreenReply, error) {
	screened := map[ThreadID]bool{}
	for _, thread := range copied.Threads {
		screened[thread] = true
	}
	replies := []ScreenReply{}
	for _, thread := range open {
		if !screened[thread.ID] {
			continue
		}
		comments, err := PreloadComments([]ListedThread{thread})
		if err != nil {
			return nil, err
		}
		for at, entry := range thread.Entries[1:] {
			switch entry.(type) {
			case Reply:
				preloaded := EntryShown{Thread: thread.ID, Entry: EntryIndex(at)}
				if copied.Shown[preloaded] {
					continue
				}
				switch r := shown(thread.ID, EntryIndex(at)).(type) {
				case Absent:
					replies = append(replies, ScreenReply{Shown: preloaded, Comment: comments[at+1]})
				case Present:
				case Unreadable:
					return nil, fmt.Errorf("cannot read whether the review screen shows the entry %d of the thread %d in the ledger: %w", at, thread.ID, r.Err)
				}
			case Answer, ThreadAnswer:
			}
		}
	}
	return replies, nil
}

func ShownOnce(claim func(EntryShown) Recording, add func(ScreenComment) error) func(ScreenReply) error {
	return func(reply ScreenReply) error {
		switch c := claim(reply.Shown).(type) {
		case Recorded:
			return add(reply.Comment)
		case Preempted:
			return nil
		case RecordFailed:
			return fmt.Errorf("cannot record in the ledger that the review screen shows it: %w", c.Err)
		}
		return fmt.Errorf("whether the review screen shows it was not recorded in the ledger: %v", reply.Shown)
	}
}
