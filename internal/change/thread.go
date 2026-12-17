package change

import (
	"encoding"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type ThreadID int

type EntryIndex int

//sumtype:decl
type Turn interface {
	turn()
}

//sumtype:decl
type Entry interface {
	entry()
}

//sumtype:decl
type Stance interface {
	encoding.TextMarshaler
	Closing(Classification) Discussion
	Filed(Classification) Discussion
	stance()
}

//sumtype:decl
type Discussion interface {
	discussion()
}

//sumtype:decl
type Threads interface {
	Listing() []ListedThread
	Tasks() []ListedTask
	File(Resolution) (ThreadID, error)
	NextThread() ThreadID
	NextEntry(ThreadID) (EntryIndex, error)
	threads()
}

type Comment struct {
	Answer Word     `json:"answer"`
	At     Position `json:"at"`
}

type ThreadAnswer struct {
	Answer Word `json:"answer"`
	Classification
}

type Reply struct {
	Stance  Stance `json:"stance"`
	Grounds Word   `json:"grounds"`
	Classification
}

type Resolve struct {
	Answer Word      `json:"answer"`
	Choice Resolving `json:"choice"`
	Classification
}

type Resolving struct{}

type Agree struct{}

type PushBack struct{}

type Ask struct{}

type OpenThread struct {
	Comment Comment
	Entries Talk
}

type ResolvedThread struct {
	Classification Classification
}

type ThreadToFix struct {
	Classification Classification
}

type FiledTask struct {
	Classification Classification
}

type FiledTaskToFix struct {
	Classification Classification
}

type TaskToFile struct {
	Comment        Comment
	Entries        Talk
	Resolution     Resolve
	Classification Classification
}

type Discussions []Discussion

type OpenThreads struct {
	Discussions
}

type UnfiledThreads struct {
	Discussions
}

type SettledThreads struct {
	Discussions
}

type RecordedThread struct {
	Comment Comment
	Turns   []Turn
}

type ListedThread struct {
	ID      ThreadID
	At      Position
	Entries Talk
}

type closedThread struct {
	ID             ThreadID
	Classification Classification
}

type ListedTask struct {
	ID             ThreadID
	At             Position
	Entries        Talk
	Resolution     Resolve
	Classification Classification
}

func (ThreadAnswer) turn() {}
func (Reply) turn()        {}
func (Resolve) turn()      {}

func (Answer) entry()       {}
func (ThreadAnswer) entry() {}
func (Reply) entry()        {}

func (Agree) stance()    {}
func (PushBack) stance() {}
func (Ask) stance()      {}

func (OpenThread) discussion()     {}
func (ResolvedThread) discussion() {}
func (ThreadToFix) discussion()    {}
func (TaskToFile) discussion()     {}
func (FiledTask) discussion()      {}
func (FiledTaskToFix) discussion() {}

func (OpenThreads) threads()    {}
func (UnfiledThreads) threads() {}
func (SettledThreads) threads() {}

func (Agree) MarshalText() ([]byte, error) {
	return []byte("agree"), nil
}

func (PushBack) MarshalText() ([]byte, error) {
	return []byte("push-back"), nil
}

func (Ask) MarshalText() ([]byte, error) {
	return []byte("ask"), nil
}

func (Agree) Closing(classified Classification) Discussion {
	return ThreadToFix{Classification: classified}
}

func (PushBack) Closing(classified Classification) Discussion {
	return ResolvedThread{Classification: classified}
}

func (Ask) Closing(classified Classification) Discussion {
	return ResolvedThread{Classification: classified}
}

func (Agree) Filed(classified Classification) Discussion {
	return FiledTaskToFix{Classification: classified}
}

func (PushBack) Filed(classified Classification) Discussion {
	return FiledTask{Classification: classified}
}

func (Ask) Filed(classified Classification) Discussion {
	return FiledTask{Classification: classified}
}

func (Resolving) MarshalText() ([]byte, error) {
	return []byte(resolve), nil
}

func (a ThreadAnswer) MarshalJSON() ([]byte, error) {
	type plain ThreadAnswer
	return json.Marshal(struct {
		plain
		Policy Breaking `json:"policy,omitzero"`
	}{plain: plain(a), Policy: a.policy()})
}

func (r Reply) MarshalJSON() ([]byte, error) {
	type plain Reply
	return json.Marshal(struct {
		plain
		Policy Breaking `json:"policy,omitzero"`
	}{plain: plain(r), Policy: r.policy()})
}

func (r Resolve) MarshalJSON() ([]byte, error) {
	type plain Resolve
	return json.Marshal(struct {
		plain
		Policy Breaking `json:"policy,omitzero"`
	}{plain: plain(r), Policy: r.policy()})
}

func (l ListedThread) MarshalJSON() ([]byte, error) {
	classified := l.Entries.Classification()
	listing := struct {
		ID      ThreadID `json:"id"`
		At      Position `json:"at"`
		Entries Talk     `json:"entries"`
		Classification
		Policy Breaking `json:"policy,omitzero"`
	}{ID: l.ID, At: l.At, Entries: l.Entries, Classification: classified, Policy: classified.policy()}
	return json.Marshal(listing)
}

func (l ListedTask) MarshalJSON() ([]byte, error) {
	entries := make([]any, 0, len(l.Entries)+1)
	for _, entry := range l.Entries {
		entries = append(entries, entry)
	}
	listing := struct {
		ID      ThreadID `json:"id"`
		At      Position `json:"at"`
		Entries []any    `json:"entries"`
		Classification
	}{ID: l.ID, At: l.At, Entries: append(entries, l.Resolution), Classification: l.Classification}
	return json.Marshal(listing)
}

func (d Discussions) Listing() []ListedThread {
	listed := []ListedThread{}
	for index, discussion := range d {
		switch t := discussion.(type) {
		case OpenThread:
			listed = append(listed, ListedThread{ID: ThreadID(index + 1), At: t.Comment.At, Entries: append(Talk{Answer{Answer: t.Comment.Answer}}, t.Entries...)})
		case ResolvedThread, ThreadToFix, TaskToFile, FiledTask, FiledTaskToFix:
		}
	}
	return listed
}

func (d Discussions) Tasks() []ListedTask {
	listed := []ListedTask{}
	for index, discussion := range d {
		switch t := discussion.(type) {
		case TaskToFile:
			listed = append(listed, ListedTask{ID: ThreadID(index + 1), At: t.Comment.At, Entries: append(Talk{Answer{Answer: t.Comment.Answer}}, t.Entries...), Resolution: t.Resolution, Classification: t.Classification})
		case OpenThread, ResolvedThread, ThreadToFix, FiledTask, FiledTaskToFix:
		}
	}
	return listed
}

func (d Discussions) File(r Resolution) (ThreadID, error) {
	id := ThreadID(r.ID)
	switch r.Settlement.(type) {
	case Declined:
		return 0, fmt.Errorf("the task of the thread %d is filed as accepted only: the human resolved the thread, and the classification it gave has the last word", id)
	case Accepted:
	}
	if int(id) > len(d) {
		return 0, fmt.Errorf("the thread %d was never opened: this round of HumanReview holds %d threads", id, len(d))
	}
	switch d[id-1].(type) {
	case TaskToFile:
		return id, nil
	case OpenThread:
		return 0, fmt.Errorf("the thread %d is open: it is no task to file until the human resolves it as task", id)
	case FiledTask, FiledTaskToFix:
		return 0, fmt.Errorf("the task of the thread %d is already filed", id)
	case ResolvedThread, ThreadToFix:
		return 0, fmt.Errorf("the thread %d is no task to file: the human resolved it as no task", id)
	}
	return 0, fmt.Errorf("the thread %d is in no standing: %v", id, d[id-1])
}

func (d Discussions) resolved() []closedThread {
	closed := []closedThread{}
	for index, discussion := range d {
		id := ThreadID(index + 1)
		switch t := discussion.(type) {
		case ResolvedThread:
			closed = append(closed, closedThread{ID: id, Classification: t.Classification})
		case ThreadToFix:
			closed = append(closed, closedThread{ID: id, Classification: t.Classification})
		case TaskToFile:
			closed = append(closed, closedThread{ID: id, Classification: t.Classification})
		case FiledTask:
			closed = append(closed, closedThread{ID: id, Classification: t.Classification})
		case FiledTaskToFix:
			closed = append(closed, closedThread{ID: id, Classification: t.Classification})
		case OpenThread:
		}
	}
	return closed
}

func (d Discussions) NextThread() ThreadID {
	return ThreadID(len(d)) + 1
}

func (d Discussions) NextEntry(id ThreadID) (EntryIndex, error) {
	if id < 1 || int(id) > len(d) {
		return 0, fmt.Errorf("the thread %d was never opened: this round of HumanReview holds %d threads", id, len(d))
	}
	switch t := d[id-1].(type) {
	case OpenThread:
		return EntryIndex(len(t.Entries)), nil
	case ResolvedThread, ThreadToFix, TaskToFile, FiledTask, FiledTaskToFix:
		return 0, fmt.Errorf("the thread %d is resolved and takes no more entries; open a new thread instead", id)
	}
	return 0, fmt.Errorf("the thread %d is in no standing: %v", id, d[id-1])
}

const resolve = "resolve"

const copiedFrom = "screen"

func ParseThreads(review ReviewIndex, saw Saw, opened Count, comment func(ThreadID) LedgerRead, said func(ThreadID) Count, recorded func(ThreadID, EntryIndex) LedgerRead, filed func(ThreadID) LedgerRead) (Verdict, error) {
	threads, err := recordedThreadsOf(review, opened, comment, said, recorded)
	if err != nil {
		return nil, err
	}
	discussions, err := discussionsOf(review, threads, filed)
	if err != nil {
		return nil, err
	}
	open, unfiled, fix := 0, 0, 0
	for _, discussion := range discussions {
		switch discussion.(type) {
		case OpenThread:
			open++
		case TaskToFile:
			unfiled++
		case ThreadToFix, FiledTaskToFix:
			fix++
		case ResolvedThread, FiledTask:
		}
	}
	switch {
	case open > 0:
		return Clean{Review: review, Saw: saw, Threads: OpenThreads{Discussions: discussions}}, nil
	case unfiled > 0:
		return Clean{Review: review, Saw: saw, Threads: UnfiledThreads{Discussions: discussions}}, nil
	case fix > 0:
		return Fixing{Saw: saw}, nil
	}
	return Clean{Review: review, Saw: saw, Threads: SettledThreads{Discussions: discussions}}, nil
}

func discussionsOf(review ReviewIndex, threads []RecordedThread, filed func(ThreadID) LedgerRead) (Discussions, error) {
	discussions := make(Discussions, 0, len(threads))
threads:
	for index, thread := range threads {
		talk, closing, filing := make(Talk, 0, len(thread.Turns)), func(classified Classification) Discussion {
			return ResolvedThread{Classification: classified}
		}, func(classified Classification) Discussion {
			return FiledTask{Classification: classified}
		}
		for at, turn := range thread.Turns {
			switch t := turn.(type) {
			case ThreadAnswer:
				talk = append(talk, t)
			case Reply:
				talk, closing, filing = append(talk, t), t.Stance.Closing, t.Stance.Filed
			case Resolve:
				if at+1 < len(thread.Turns) {
					return nil, fmt.Errorf("the ledger is broken: it records %d entries of the thread %d of the review %d after its resolution", len(thread.Turns)-at-1, index+1, review)
				}
				classified := talk.Classification()
				classified.Take(t.Classification)
				switch classified.Severity.(type) {
				case ReadAsTask:
					id := ThreadID(index + 1)
					switch r := filed(id).(type) {
					case Absent:
						discussions = append(discussions, TaskToFile{Comment: thread.Comment, Entries: talk, Resolution: t, Classification: classified})
						continue threads
					case Present:
						discussions = append(discussions, filing(classified))
						continue threads
					case Unreadable:
						return nil, fmt.Errorf("cannot read whether the task of the thread %d of the review %d is filed in the ledger: %w", id, review, r.Err)
					default:
						return nil, fmt.Errorf("whether the task of the thread %d of the review %d is filed was not read in the ledger: %v", id, review, r)
					}
				case Unread, ReadAsMust, ReadAsImo, ReadAsNit:
				}
				discussions = append(discussions, closing(classified))
				continue threads
			}
		}
		discussions = append(discussions, OpenThread{Comment: thread.Comment, Entries: talk})
	}
	return discussions, nil
}

func recordedThreadsOf(review ReviewIndex, opened Count, comment func(ThreadID) LedgerRead, said func(ThreadID) Count, recorded func(ThreadID, EntryIndex) LedgerRead) ([]RecordedThread, error) {
	count, err := entries(fmt.Sprintf("threads of the review %d", review), opened)
	if err != nil {
		return nil, err
	}
	threads := make([]RecordedThread, 0, count)
	for index := range count {
		id := ThreadID(index + 1)
		var content []byte
		switch r := comment(id).(type) {
		case Present:
			content = r.Content
		case Absent:
			return nil, fmt.Errorf("the ledger is broken: it counts %d threads of the review %d but holds no thread %d", count, review, id)
		case Unreadable:
			return nil, fmt.Errorf("cannot read the thread %d of the review %d in the ledger: %w", id, review, r.Err)
		default:
			return nil, fmt.Errorf("the thread %d of the review %d in the ledger was not read: %v", id, review, r)
		}
		opening, err := ParseComment(content)
		if err != nil {
			return nil, fmt.Errorf("the ledger is broken: the thread %d of the review %d: %w", id, review, err)
		}
		spoken, err := entries(fmt.Sprintf("entries of the thread %d of the review %d", id, review), said(id))
		if err != nil {
			return nil, err
		}
		turns := make([]Turn, 0, spoken)
		for at := range EntryIndex(spoken) {
			var record []byte
			switch r := recorded(id, at).(type) {
			case Present:
				record = r.Content
			case Absent:
				return nil, fmt.Errorf("the ledger is broken: it counts %d entries of the thread %d of the review %d but holds no entry %d", spoken, id, review, at)
			case Unreadable:
				return nil, fmt.Errorf("cannot read the entry %d of the thread %d of the review %d in the ledger: %w", at, id, review, r.Err)
			default:
				return nil, fmt.Errorf("the entry %d of the thread %d of the review %d in the ledger was not read: %v", at, id, review, r)
			}
			turn, err := ParseTurn(record)
			if err != nil {
				return nil, fmt.Errorf("the ledger is broken: the entry %d of the thread %d of the review %d: %w", at, id, review, err)
			}
			turns = append(turns, turn)
		}
		threads = append(threads, RecordedThread{Comment: opening, Turns: turns})
	}
	return threads, nil
}

func ParseComment(input []byte) (Comment, error) {
	fields, err := parseFields("comment", input)
	if err != nil {
		return Comment{}, err
	}
	delete(fields, copiedFrom)
	return commentOf(fields)
}

func ParseTurn(input []byte) (Turn, error) {
	fields, err := parseFields("entry of the thread", input)
	if err != nil {
		return nil, err
	}
	delete(fields, copiedFrom)
	keys := slices.DeleteFunc(slices.Sorted(maps.Keys(fields)), func(key string) bool {
		return slices.Contains(classificationKeys, key)
	})
	parse, known := map[string]func() (Turn, error){
		"answer": func() (Turn, error) {
			answer, err := threadAnswerOf(fields)
			if err != nil {
				return nil, err
			}
			return answer, nil
		},
		"answer,choice": func() (Turn, error) {
			var resolution Resolve
			if err := classified(&resolution.Classification, func(parsers map[string]field) error {
				maps.Copy(parsers, map[string]field{
					"answer": wordOf(&resolution.Answer),
					"choice": chosen(resolve),
				})
				return parseObject("the entry", "", "a resolution", fields, parsers, classificationKeys...)
			}); err != nil {
				return nil, err
			}
			return resolution, nil
		},
		"grounds,stance": func() (Turn, error) {
			reply, err := replyOf(fields)
			if err != nil {
				return nil, err
			}
			return reply, nil
		},
	}[strings.Join(keys, ",")]
	if !known {
		return nil, fmt.Errorf("the entry of the thread holds the keys %q, but it takes an \"answer\", an \"answer\" with the \"choice\" %q, or a \"stance\" with its \"grounds\"", keys, resolve)
	}
	return parse()
}

func ParseReply(input []byte) (Reply, error) {
	fields, err := parseFields("reply", input)
	if err != nil {
		return Reply{}, err
	}
	return replyOf(fields)
}

func commentOf(fields map[string]json.RawMessage) (Comment, error) {
	var comment Comment
	if err := parseObject("the comment", "", "a comment", fields, map[string]field{
		"answer": wordOf(&comment.Answer),
		"at": func(path string, value json.RawMessage) error {
			at, err := parsePosition(path, value)
			comment.At = at
			return err
		},
	}); err != nil {
		return Comment{}, err
	}
	return comment, nil
}

func threadAnswerOf(fields map[string]json.RawMessage) (ThreadAnswer, error) {
	var answer ThreadAnswer
	if err := classified(&answer.Classification, func(parsers map[string]field) error {
		parsers["answer"] = wordOf(&answer.Answer)
		return parseObject("the entry", "", "an answer in a thread", fields, parsers, classificationKeys...)
	}); err != nil {
		return ThreadAnswer{}, err
	}
	return answer, nil
}

func replyOf(fields map[string]json.RawMessage) (Reply, error) {
	var reply Reply
	if err := classified(&reply.Classification, func(parsers map[string]field) error {
		maps.Copy(parsers, map[string]field{
			"stance": func(path string, value json.RawMessage) error {
				var name string
				if err := json.Unmarshal(value, &name); err != nil {
					return fmt.Errorf("%s is of the wrong type: %w", path, err)
				}
				stance, known := map[string]Stance{"agree": Agree{}, "push-back": PushBack{}, "ask": Ask{}}[name]
				if !known {
					return fmt.Errorf("%s %q is none of \"agree\", \"push-back\" and \"ask\"", path, name)
				}
				reply.Stance = stance
				return nil
			},
			"grounds": wordOf(&reply.Grounds),
		})
		return parseObject("the reply", "", "a reply", fields, parsers, classificationKeys...)
	}); err != nil {
		return Reply{}, err
	}
	return reply, nil
}

func chosen(want string) field {
	return func(path string, value json.RawMessage) error {
		var name string
		if err := json.Unmarshal(value, &name); err != nil {
			return fmt.Errorf("%s is of the wrong type: %w", path, err)
		}
		if name != want {
			return fmt.Errorf("%s %q is not %q", path, name, want)
		}
		return nil
	}
}
