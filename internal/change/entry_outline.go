package change

import (
	"encoding/json"
	"errors"
	"fmt"
)

type EntryPosition int

const commentPosition EntryPosition = 1

//sumtype:decl
type EntryOutline interface {
	Fields() EntryFields
	entryOutline()
}

type CommentOutline struct{}

type TurnOutline struct {
	Position   EntryPosition
	Kind       TurnKind
	Severity   SeverityOutline
	ShiftRight ShiftRight
}

type TurnKind string

type EntryKind string

const entryComment EntryKind = "comment"

const (
	TurnReply      TurnKind = "reply"
	TurnAnswer     TurnKind = "answer"
	TurnResolution TurnKind = "resolution"
)

//sumtype:decl
type SeverityOutline interface {
	severityOutline()
}

type MustGiven struct {
	Policy PolicyOutline
}

type ThreadTrace struct {
	At     Instant
	Review ReviewIndex
	Thread ThreadID
	Entry  EntryOutline
}

type EntryFields struct {
	Entry        EntryPosition `json:"entry"`
	Kind         EntryKind     `json:"kind"`
	Severity     *string       `json:"severity,omitempty"`
	ShiftRight   ShiftRight    `json:"shift-right,omitzero"`
	Policy       *PolicyID     `json:"policy,omitempty"`
	UntoldPolicy *UntoldPolicy `json:"untold-policy,omitempty"`
}

func (CommentOutline) entryOutline() {}
func (TurnOutline) entryOutline()    {}

func (Unread) severityOutline()         {}
func (LesserSeverity) severityOutline() {}
func (MustGiven) severityOutline()      {}

func (CommentOutline) Fields() EntryFields {
	return EntryFields{Entry: commentPosition, Kind: entryComment, ShiftRight: Unmarked{}}
}

func (t TurnOutline) Fields() EntryFields {
	fields := EntryFields{Entry: t.Position, Kind: EntryKind(t.Kind), ShiftRight: t.ShiftRight}
	switch s := t.Severity.(type) {
	case MustGiven:
		fields.Severity = new("must")
		switch p := s.Policy.(type) {
		case PolicyID:
			fields.Policy = &p
		case UntoldPolicy:
			fields.UntoldPolicy = &p
		case NoPolicy:
		}
	case LesserSeverity:
		fields.Severity = new(string(s))
	case Unread:
	}
	return fields
}

func ParseTurnOutline(at EntryIndex, turn Turn, read func() PolicyReading) TurnOutline {
	outline := TurnOutline{Position: commentPosition + 1 + EntryPosition(at), Severity: Unread{}}
	given := unclassified
	switch t := turn.(type) {
	case Reply:
		outline.Kind, given = TurnReply, t.Classification
	case ThreadAnswer:
		outline.Kind, given = TurnAnswer, t.Classification
	case Resolve:
		outline.Kind, given = TurnResolution, t.Classification
	}
	outline.ShiftRight = given.ShiftRight
	switch s := given.Severity.(type) {
	case ReadAsMust:
		outline.Severity = MustGiven{Policy: ParsePolicyOutline(s.Policy, read)}
	case ReadAsTask:
		outline.Severity = LesserTask
	case ReadAsImo:
		outline.Severity = LesserImo
	case ReadAsNit:
		outline.Severity = LesserNit
	case Unread:
	}
	return outline
}

func ParseEntryOutline(content []byte) (EntryOutline, error) {
	var fields struct {
		Entry        EntryPosition `json:"entry"`
		Kind         EntryKind     `json:"kind"`
		Severity     *string       `json:"severity"`
		ShiftRight   *bool         `json:"shift-right"`
		Policy       *string       `json:"policy"`
		UntoldPolicy *string       `json:"untold-policy"`
	}
	if err := json.Unmarshal(content, &fields); err != nil {
		return nil, fmt.Errorf("the entry %s is of the wrong shape: %w", content, err)
	}
	turn := TurnKind(fields.Kind)
	switch {
	case fields.Kind == entryComment && fields.Entry == commentPosition && fields.Severity == nil && fields.ShiftRight == nil && fields.Policy == nil && fields.UntoldPolicy == nil:
		return CommentOutline{}, nil
	case fields.Entry > commentPosition && (turn == TurnReply || turn == TurnAnswer || turn == TurnResolution):
	default:
		return nil, fmt.Errorf("the entry %s is neither the comment that opens a thread nor a reply, an answer or a resolution after it", content)
	}
	policy, err := PolicyOutline(NoPolicy{}), error(nil)
	switch {
	case fields.Policy != nil && fields.UntoldPolicy != nil:
		err = errors.New("the policy is both told and untold")
	case fields.Policy != nil:
		policy, err = parsePolicyID(*fields.Policy)
	case fields.UntoldPolicy != nil:
		policy, err = parseUntoldPolicy(*fields.UntoldPolicy)
	}
	if err != nil {
		return nil, fmt.Errorf("the entry %s does not tell its policy: %w", content, err)
	}
	outline := TurnOutline{Position: fields.Entry, Kind: turn, Severity: Unread{}, ShiftRight: Unmarked{}}
	if fields.ShiftRight != nil {
		outline.ShiftRight = map[bool]ShiftRight{true: ShiftedRight{}, false: NotShiftedRight{}}[*fields.ShiftRight]
	}
	_, unnamed := policy.(NoPolicy)
	switch {
	case fields.Severity != nil && *fields.Severity == "must":
		outline.Severity = MustGiven{Policy: policy}
	case !unnamed:
		return nil, fmt.Errorf("the entry %s names a policy without the severity must", content)
	case fields.Severity != nil:
		switch lesser := LesserSeverity(*fields.Severity); lesser {
		case LesserTask, LesserImo, LesserNit:
			outline.Severity = lesser
		default:
			return nil, fmt.Errorf("the entry %s is of no known severity", content)
		}
	}
	return outline, nil
}
