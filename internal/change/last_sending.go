package change

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type Delivery struct {
	Since   Instant `json:"since"`
	Through EventID `json:"through"`
}

//sumtype:decl
type LastSending interface {
	lastSending()
}

type NothingSent struct{}

type SentLast struct {
	Month  string
	Writer string
	Commit CommitID
	Day    int
	Number int
	Holds  []Delivery
}

func (NothingSent) lastSending() {}
func (SentLast) lastSending()    {}

func ParseLastSending(remote string, listed string) (LastSending, error) {
	var sent LastSending = NothingSent{}
	for told := range strings.SplitSeq(listed, "\x00\n") {
		name, commit, _ := strings.Cut(told, "\n")
		month, writer, _ := strings.Cut(strings.TrimPrefix(name, "refs/aoni/sent/"+remote+"/"), "/")
		if writer == "" || strings.Contains(writer, "/") {
			continue
		}
		id, message, _ := strings.Cut(commit, "\n")
		commitID, idErr := ParseCommitID(id)
		last := SentLast{Month: month, Writer: writer, Commit: commitID}
		subject, holds, _ := strings.Cut(message, "\n\n")
		_, fileErr := fmt.Sscanf(subject, "Add %d/%d.jsonl", &last.Day, &last.Number)
		holdsErr := json.Unmarshal([]byte(holds), &last.Holds)
		if err := errors.Join(idErr, fileErr, holdsErr); err != nil {
			return nil, fmt.Errorf("the ref %s holds no sending of aoni: %w", name, err)
		}
		sent = last
	}
	return sent, nil
}
