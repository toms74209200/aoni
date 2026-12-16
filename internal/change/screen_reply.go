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
				switch r := shown(thread.ID, EntryIndex(at)).(type) {
				case Absent:
					replies = append(replies, ScreenReply{Shown: EntryShown{Thread: thread.ID, Entry: EntryIndex(at)}, Comment: comments[at+1]})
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
