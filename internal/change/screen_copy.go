package change

import (
	"encoding/json"
	"fmt"
	"slices"
)

type ScreenCopy struct {
	Opened  Opened
	Threads map[ScreenID]ThreadID
	Seen    map[ScreenID]bool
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

func ParseScreenCopy(screen ScreenIndex, started LedgerRead, threads Count, mapped func(ThreadID) LedgerRead, opening func(ThreadID) LedgerRead, said func(ThreadID) Count, recorded func(ThreadID, EntryIndex) LedgerRead, sightings Count, sighting func(SeenIndex) LedgerRead) (ScreenCopy, error) {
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
	id := func(what string, content []byte) (ScreenID, error) {
		var record struct {
			ID ScreenID `json:"id"`
		}
		if err := json.Unmarshal(content, &record); err != nil || record.ID == "" {
			return "", fmt.Errorf("the ledger is broken: the %s holds no id: %s", what, content)
		}
		return record.ID, nil
	}
	content, err := present("review screen of the round", started)
	if err != nil {
		return ScreenCopy{}, err
	}
	opened, err := ParseOpened(content)
	if err != nil {
		return ScreenCopy{}, fmt.Errorf("the ledger is broken: %w", err)
	}
	count, err := entries("threads of the round", threads)
	if err != nil {
		return ScreenCopy{}, err
	}
	copied := ScreenCopy{Opened: opened, Threads: map[ScreenID]ThreadID{}, Seen: map[ScreenID]bool{}}
	for index := range count {
		thread := ThreadID(index + 1)
		what := fmt.Sprintf("id the review screen gives the thread %d", thread)
		switch r := mapped(thread).(type) {
		case Absent:
		case Present:
			screened, err := id(what, r.Content)
			if err != nil {
				return ScreenCopy{}, err
			}
			copied.Threads[screened] = thread
		case Unreadable:
			return ScreenCopy{}, fmt.Errorf("cannot read the %s in the ledger: %w", what, r.Err)
		}
		what = fmt.Sprintf("thread %d of the round", thread)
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
	seen, err := entries("messages of the review screen seen", sightings)
	if err != nil {
		return ScreenCopy{}, err
	}
	for index := range SeenIndex(seen) {
		what := fmt.Sprintf("message %d of the review screen seen", index)
		content, err := present(what, sighting(index))
		if err != nil {
			return ScreenCopy{}, err
		}
		message, err := id(what, content)
		if err != nil {
			return ScreenCopy{}, err
		}
		copied.Seen[message] = true
	}
	return copied, nil
}

func ParseCopies(listing []byte, copied ScreenCopy, open []ListedThread) ([]ScreenCopying, error) {
	type message struct {
		ID     ScreenID `json:"id"`
		Body   string   `json:"body"`
		Author string   `json:"author"`
	}
	var shown struct {
		Threads []struct {
			ID       ScreenID `json:"id"`
			FilePath string   `json:"filePath"`
			Position struct {
				Side json.RawMessage `json:"side"`
				Line json.RawMessage `json:"line"`
			} `json:"position"`
			Messages []message `json:"messages"`
		} `json:"threads"`
	}
	if err := json.Unmarshal(listing, &shown); err != nil {
		return nil, fmt.Errorf("the review screen gave no JSON of its threads: %w", err)
	}
	said := func(m message) ScreenSaid {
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
	for _, thread := range shown.Threads {
		listed[thread.ID] = true
		human := func(messages []message) []message {
			return slices.DeleteFunc(slices.Clone(messages), func(m message) bool {
				return m.Author == "agent" || copied.Seen[m.ID]
			})
		}
		known, mapped := copied.Threads[thread.ID]
		switch {
		case mapped:
			for _, m := range human(thread.Messages) {
				copies = append(copies, ScreenAnswering{Thread: known, Said: said(m)})
			}
		case len(thread.Messages) > 0 && thread.Messages[0].Author != "agent":
			first := thread.Messages[0]
			var lines struct {
				Start json.RawMessage `json:"start"`
				End   json.RawMessage `json:"end"`
			}
			if err := json.Unmarshal(thread.Position.Line, &lines); err != nil {
				lines.Start, lines.End = thread.Position.Line, thread.Position.Line
			}
			opening, err := json.Marshal(map[string]any{"answer": first.Body, "at": map[string]any{"file": thread.FilePath, "side": thread.Position.Side, "start": lines.Start, "end": lines.End}})
			if err != nil {
				copies = append(copies, ScreenRefusal{Message: first.ID, Body: first.Body, Reason: err.Error()})
				continue
			}
			comment, err := ParseComment(opening)
			if err != nil {
				copies = append(copies, ScreenRefusal{Message: first.ID, Body: first.Body, Reason: err.Error()})
				continue
			}
			answers := []ScreenSaid{}
			for _, m := range human(thread.Messages[1:]) {
				answers = append(answers, said(m))
			}
			copies = append(copies, ScreenOpening{Thread: thread.ID, Message: first.ID, Comment: comment, Answers: answers})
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
	return copies, nil
}
