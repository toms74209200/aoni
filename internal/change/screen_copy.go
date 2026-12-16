package change

import (
	"encoding/json"
	"fmt"
	"slices"
)

type ScreenCopy struct {
	Opened  Opened
	Notes   map[ScreenID]bool
	Threads map[ScreenID]ThreadID
	Seen    map[ScreenID]bool
	Shown   map[EntryShown]bool
}

type ThreadCopied struct {
	Screen  ScreenIndex `json:"index"`
	Thread  ScreenID    `json:"thread"`
	Message ScreenID    `json:"message"`
}

type MessageCopied struct {
	Screen  ScreenIndex `json:"index"`
	Message ScreenID    `json:"message"`
}

type CopiedComment struct {
	Comment
	Copied ThreadCopied `json:"screen"`
}

type CopiedAnswer struct {
	Answer string `json:"answer"`
	Classification
	Copied MessageCopied `json:"screen"`
}

//sumtype:decl
type ScreenCopying interface {
	screenCopying()
}

//sumtype:decl
type ScreenSaid interface {
	screenSaid()
}

type ScreenOpening struct {
	Thread  ScreenID
	Message ScreenID
	Comment Comment
	Answers []ScreenSaid
}

type ScreenAnswering struct {
	Thread ThreadID
	Said   ScreenSaid
}

type ScreenRemoval struct {
	Thread ThreadID
	Turn   Turn
}

type ScreenAnswer struct {
	Message ScreenID
	Body    string
	Answer  ThreadAnswer
}

type ScreenRefusal struct {
	Message ScreenID
	Body    string
	Reason  string
}

func (ScreenOpening) screenCopying()   {}
func (ScreenAnswering) screenCopying() {}
func (ScreenRemoval) screenCopying()   {}
func (ScreenRefusal) screenCopying()   {}

func (ScreenAnswer) screenSaid()  {}
func (ScreenRefusal) screenSaid() {}

func ParseScreenCopy(screen ScreenIndex, started LedgerRead, threads Count, opening func(ThreadID) LedgerRead, said func(ThreadID) Count, recorded func(ThreadID, EntryIndex) LedgerRead) (ScreenCopy, error) {
	present := func(what string, read LedgerRead) ([]byte, error) {
		switch r := read.(type) {
		case Present:
			return r.Content, nil
		case Absent:
			return nil, fmt.Errorf("the ledger is broken: it holds no %s", what)
		case Unreadable:
			return nil, fmt.Errorf("cannot read the %s in the ledger: %w", what, r.Err)
		}
		return nil, fmt.Errorf("the %s in the ledger was not read: %v", what, read)
	}
	content, err := present("review screen of the round", started)
	if err != nil {
		return ScreenCopy{}, err
	}
	opened, err := ParseOpened(content)
	if err != nil {
		return ScreenCopy{}, fmt.Errorf("the ledger is broken: %w", err)
	}
	var start struct {
		Notes   []ScreenID  `json:"notes"`
		Threads []Preloaded `json:"threads"`
	}
	if err := json.Unmarshal(content, &start); err != nil || start.Threads == nil {
		return ScreenCopy{}, fmt.Errorf("the ledger is broken: the review screen of the round holds no threads it preloaded: %s", content)
	}
	copied := ScreenCopy{Opened: opened, Notes: map[ScreenID]bool{}, Threads: map[ScreenID]ThreadID{}, Seen: map[ScreenID]bool{}, Shown: map[EntryShown]bool{}}
	for _, note := range start.Notes {
		copied.Notes[note] = true
	}
	for _, preloaded := range start.Threads {
		copied.Threads[preloaded.ID] = preloaded.Thread
		for _, message := range preloaded.Messages {
			copied.Seen[message] = true
		}
		for at := range EntryIndex(len(preloaded.Messages) - 1) {
			copied.Shown[EntryShown{Thread: preloaded.Thread, Entry: at}] = true
		}
	}
	count, err := entries("threads of the round", threads)
	if err != nil {
		return ScreenCopy{}, err
	}
	for index := range count {
		thread := ThreadID(index + 1)
		what := fmt.Sprintf("thread %d of the round", thread)
		content, err := present(what, opening(thread))
		if err != nil {
			return ScreenCopy{}, err
		}
		var comment struct {
			Copied *ThreadCopied `json:"screen"`
		}
		if err := json.Unmarshal(content, &comment); err != nil {
			return ScreenCopy{}, fmt.Errorf("the ledger is broken: the %s is not one JSON object: %w", what, err)
		}
		if comment.Copied != nil && comment.Copied.Screen == screen {
			copied.Threads[comment.Copied.Thread], copied.Seen[comment.Copied.Message] = thread, true
		}
		spoken, err := entries(fmt.Sprintf("entries of the thread %d of the round", thread), said(thread))
		if err != nil {
			return ScreenCopy{}, err
		}
		for at := range EntryIndex(spoken) {
			what := fmt.Sprintf("entry %d of the thread %d of the round", at, thread)
			content, err := present(what, recorded(thread, at))
			if err != nil {
				return ScreenCopy{}, err
			}
			var entry struct {
				Copied *MessageCopied `json:"screen"`
			}
			if err := json.Unmarshal(content, &entry); err != nil {
				return ScreenCopy{}, fmt.Errorf("the ledger is broken: the %s is not one JSON object: %w", what, err)
			}
			if entry.Copied != nil && entry.Copied.Screen == screen {
				copied.Seen[entry.Copied.Message] = true
			}
		}
	}
	return copied, nil
}

func ParseCopies(listing ScreenListing, copied ScreenCopy, open []ListedThread) []ScreenCopying {
	said := func(m ScreenMessage) ScreenSaid {
		body, err := json.Marshal(m.Body)
		if err != nil {
			return ScreenRefusal{Message: m.ID, Body: m.Body, Reason: err.Error()}
		}
		answer, err := threadAnswerOf(map[string]json.RawMessage{"answer": body})
		if err != nil {
			return ScreenRefusal{Message: m.ID, Body: m.Body, Reason: err.Error()}
		}
		return ScreenAnswer{Message: m.ID, Body: m.Body, Answer: answer}
	}
	copies, listed := []ScreenCopying{}, map[ScreenID]bool{}
	for _, thread := range listing.Threads {
		listed[thread.ID] = true
		human := func(messages []ScreenMessage) []ScreenMessage {
			return slices.DeleteFunc(slices.Clone(messages), func(m ScreenMessage) bool {
				return m.Author == "agent" || m.Author == "aoni" || copied.Seen[m.ID]
			})
		}
		known, mapped := copied.Threads[thread.ID]
		switch {
		case copied.Notes[thread.ID]:
			for _, m := range human(thread.Messages[min(1, len(thread.Messages)):]) {
				copies = append(copies, ScreenRefusal{Message: m.ID, Body: m.Body, Reason: "a note takes no answer"})
			}
		case mapped:
			for _, m := range human(thread.Messages) {
				copies = append(copies, ScreenAnswering{Thread: known, Said: said(m)})
			}
		case len(thread.Messages) > 0 && thread.Messages[0].Author != "agent" && thread.Messages[0].Author != "aoni":
			first := thread.Messages[0]
			switch opening := said(first).(type) {
			case ScreenRefusal:
				copies = append(copies, opening)
			case ScreenAnswer:
				switch place := thread.Place.(type) {
				case KnownPlace:
					answers := []ScreenSaid{}
					for _, m := range human(thread.Messages[1:]) {
						answers = append(answers, said(m))
					}
					copies = append(copies, ScreenOpening{Thread: thread.ID, Message: first.ID, Comment: Comment{Answer: opening.Answer.Answer, At: place.At}, Answers: answers})
				case UnknownPlace:
					copies = append(copies, ScreenRefusal{Message: first.ID, Body: first.Body, Reason: place.Reason})
				}
			}
		}
	}
	gone := map[ThreadID]bool{}
	for screened, thread := range copied.Threads {
		gone[thread] = !listed[screened]
	}
	for _, thread := range open {
		if gone[thread.ID] {
			copies = append(copies, ScreenRemoval{Thread: thread.ID, Turn: Resolve{Answer: "Resolved in the review screen", Choice: Resolving{}}})
		}
	}
	return copies
}
