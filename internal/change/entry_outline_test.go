//go:build small

package change

import (
	"encoding/json"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseTurnOutline(t *testing.T) {
	tests := []struct {
		name    string
		at      EntryIndex
		turn    Turn
		reading PolicyReading
		want    TurnOutline
	}{
		{name: "when ParseTurnOutline with the first reply after the comment then returns the reply 2", at: 0, turn: Reply{Stance: Ask{}, Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, want: TurnOutline{Position: 2, Kind: "reply", Severity: Unread{}, ShiftRight: Unmarked{}}},
		{name: "when ParseTurnOutline with a later answer that marks the thread shift right then returns the answer with the mark", at: 3, turn: ThreadAnswer{Classification: Classification{Severity: Unread{}, ShiftRight: ShiftedRight{}}}, want: TurnOutline{Position: 5, Kind: "answer", Severity: Unread{}, ShiftRight: ShiftedRight{}}},
		{name: "when ParseTurnOutline with a resolution that takes the mark back then returns the resolution with that", at: 1, turn: Resolve{Classification: Classification{Severity: ReadAsNit{}, ShiftRight: NotShiftedRight{}}}, want: TurnOutline{Position: 3, Kind: "resolution", Severity: LesserSeverity("nit"), ShiftRight: NotShiftedRight{}}},
		{name: "when ParseTurnOutline with a reply that reads the thread as task then returns the reply of a task", turn: Reply{Classification: Classification{Severity: ReadAsTask{}, ShiftRight: Unmarked{}}}, want: TurnOutline{Position: 2, Kind: "reply", Severity: LesserSeverity("task"), ShiftRight: Unmarked{}}},
		{name: "when ParseTurnOutline with a reply that reads the thread as imo then returns the reply of an imo", turn: Reply{Classification: Classification{Severity: ReadAsImo{}, ShiftRight: Unmarked{}}}, want: TurnOutline{Position: 2, Kind: "reply", Severity: LesserSeverity("imo"), ShiftRight: Unmarked{}}},
		{name: "when ParseTurnOutline with a must that names no policy then returns it with none", turn: Reply{Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}}, want: TurnOutline{Position: 2, Kind: "reply", Severity: MustGiven{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}},
		{name: "when ParseTurnOutline with a must that names a policy of the project then returns it with the policy", turn: Reply{Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, reading: PoliciesRead{Policies: Policies{{ID: "tests"}}}, want: TurnOutline{Position: 2, Kind: "reply", Severity: MustGiven{Policy: PolicyID("tests")}, ShiftRight: Unmarked{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseTurnOutline(tt.at, tt.turn, func() PolicyReading {
				return tt.reading
			})

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseTurnOutlineOfAnyText(t *testing.T) {
	tests := []struct {
		name string
		at   EntryIndex
		turn func(said Word, given Classification) Turn
		want TurnOutline
	}{
		{name: "when ParseTurnOutline with a reply of any text then returns nothing of it", turn: func(said Word, given Classification) Turn {
			return Reply{Stance: Agree{}, Grounds: said, Classification: given}
		}, want: TurnOutline{Position: 2, Kind: "reply", Severity: MustGiven{Policy: UntoldPolicy("absent")}, ShiftRight: Unmarked{}}},
		{name: "when ParseTurnOutline with an answer of any text then returns nothing of it", turn: func(said Word, given Classification) Turn {
			return ThreadAnswer{Answer: said, Classification: given}
		}, want: TurnOutline{Position: 2, Kind: "answer", Severity: MustGiven{Policy: UntoldPolicy("absent")}, ShiftRight: Unmarked{}}},
		{name: "when ParseTurnOutline with a resolution of any text then returns nothing of it", turn: func(said Word, given Classification) Turn {
			return Resolve{Answer: said, Classification: given}
		}, want: TurnOutline{Position: 2, Kind: "resolution", Severity: MustGiven{Policy: UntoldPolicy("absent")}, ShiftRight: Unmarked{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(said, policy Word) bool {
				got := ParseTurnOutline(tt.at, tt.turn(said, Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: policy}}, ShiftRight: Unmarked{}}), func() PolicyReading {
					return PoliciesRead{}
				})
				return reflect.DeepEqual(got, tt.want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseEntryOutline(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    EntryOutline
		wantErr bool
	}{
		{name: "when ParseEntryOutline with a comment then returns it", content: `{"entry":1,"kind":"comment"}`, want: CommentOutline{}},
		{name: "when ParseEntryOutline with a reply that gives no classification then returns it without one", content: `{"entry":2,"kind":"reply"}`, want: TurnOutline{Position: 2, Kind: "reply", Severity: Unread{}, ShiftRight: Unmarked{}}},
		{name: "when ParseEntryOutline with an answer of a policy of the project then returns it with the policy", content: `{"entry":3,"kind":"answer","severity":"must","shift-right":true,"policy":"tests"}`, want: TurnOutline{Position: 3, Kind: "answer", Severity: MustGiven{Policy: PolicyID("tests")}, ShiftRight: ShiftedRight{}}},
		{name: "when ParseEntryOutline with a resolution of a policy that is absent then returns it with that", content: `{"entry":4,"kind":"resolution","severity":"must","shift-right":false,"untold-policy":"absent"}`, want: TurnOutline{Position: 4, Kind: "resolution", Severity: MustGiven{Policy: UntoldPolicy("absent")}, ShiftRight: NotShiftedRight{}}},
		{name: "when ParseEntryOutline with a must of a policy that is unread then returns it with that", content: `{"entry":2,"kind":"reply","severity":"must","untold-policy":"unread"}`, want: TurnOutline{Position: 2, Kind: "reply", Severity: MustGiven{Policy: UntoldPolicy("unread")}, ShiftRight: Unmarked{}}},
		{name: "when ParseEntryOutline with a must of no policy then returns it with none", content: `{"entry":2,"kind":"reply","severity":"must"}`, want: TurnOutline{Position: 2, Kind: "reply", Severity: MustGiven{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}},
		{name: "when ParseEntryOutline with a task then returns it", content: `{"entry":2,"kind":"reply","severity":"task"}`, want: TurnOutline{Position: 2, Kind: "reply", Severity: LesserSeverity("task"), ShiftRight: Unmarked{}}},
		{name: "when ParseEntryOutline with an imo then returns it", content: `{"entry":2,"kind":"reply","severity":"imo"}`, want: TurnOutline{Position: 2, Kind: "reply", Severity: LesserSeverity("imo"), ShiftRight: Unmarked{}}},
		{name: "when ParseEntryOutline with a nit then returns it", content: `{"entry":2,"kind":"reply","severity":"nit"}`, want: TurnOutline{Position: 2, Kind: "reply", Severity: LesserSeverity("nit"), ShiftRight: Unmarked{}}},
		{name: "when ParseEntryOutline with a comment that is not the first entry then returns an error", content: `{"entry":2,"kind":"comment"}`, wantErr: true},
		{name: "when ParseEntryOutline with a comment that gives a severity then returns an error", content: `{"entry":1,"kind":"comment","severity":"nit"}`, wantErr: true},
		{name: "when ParseEntryOutline with a comment that marks shift right then returns an error", content: `{"entry":1,"kind":"comment","shift-right":false}`, wantErr: true},
		{name: "when ParseEntryOutline with a comment that names a policy then returns an error", content: `{"entry":1,"kind":"comment","policy":"tests"}`, wantErr: true},
		{name: "when ParseEntryOutline with a comment of an untold policy then returns an error", content: `{"entry":1,"kind":"comment","untold-policy":"absent"}`, wantErr: true},
		{name: "when ParseEntryOutline with a reply that is the first entry then returns an error", content: `{"entry":1,"kind":"reply"}`, wantErr: true},
		{name: "when ParseEntryOutline with a resolution that is the entry 0 then returns an error", content: `{"entry":0,"kind":"resolution"}`, wantErr: true},
		{name: "when ParseEntryOutline with a negative entry then returns an error", content: `{"entry":-2,"kind":"answer"}`, wantErr: true},
		{name: "when ParseEntryOutline with an unknown kind then returns an error", content: `{"entry":2,"kind":"filing"}`, wantErr: true},
		{name: "when ParseEntryOutline with no kind then returns an error", content: `{"entry":2}`, wantErr: true},
		{name: "when ParseEntryOutline with an unknown severity then returns an error", content: `{"entry":2,"kind":"reply","severity":"want"}`, wantErr: true},
		{name: "when ParseEntryOutline with an empty severity then returns an error", content: `{"entry":2,"kind":"reply","severity":""}`, wantErr: true},
		{name: "when ParseEntryOutline with a policy without a severity then returns an error", content: `{"entry":2,"kind":"reply","policy":"tests"}`, wantErr: true},
		{name: "when ParseEntryOutline with a policy of a nit then returns an error", content: `{"entry":2,"kind":"reply","severity":"nit","policy":"tests"}`, wantErr: true},
		{name: "when ParseEntryOutline with an untold policy of a task then returns an error", content: `{"entry":2,"kind":"reply","severity":"task","untold-policy":"absent"}`, wantErr: true},
		{name: "when ParseEntryOutline with a policy both told and untold then returns an error", content: `{"entry":2,"kind":"reply","severity":"must","policy":"tests","untold-policy":"absent"}`, wantErr: true},
		{name: "when ParseEntryOutline with a name no policy has then returns an error", content: `{"entry":2,"kind":"reply","severity":"must","policy":"Unit tests"}`, wantErr: true},
		{name: "when ParseEntryOutline with a policy untold for an unknown reason then returns an error", content: `{"entry":2,"kind":"reply","severity":"must","untold-policy":"lost"}`, wantErr: true},
		{name: "when ParseEntryOutline with no object then returns an error", content: `[]`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEntryOutline([]byte(tt.content))

			if !reflect.DeepEqual(got, tt.want) || (err != nil) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseEntryOutlineMarshalled(t *testing.T) {
	tests := []struct {
		name    string
		outline EntryOutline
		want    string
	}{
		{name: "when ParseEntryOutline with a comment marshalled then returns it", outline: CommentOutline{}, want: `{"entry":1,"kind":"comment"}`},
		{name: "when ParseEntryOutline with a reply without a classification marshalled then returns it", outline: TurnOutline{Position: 2, Kind: "reply", Severity: Unread{}, ShiftRight: Unmarked{}}, want: `{"entry":2,"kind":"reply"}`},
		{name: "when ParseEntryOutline with an answer of a lesser severity marshalled then returns it", outline: TurnOutline{Position: 3, Kind: "answer", Severity: LesserSeverity("imo"), ShiftRight: ShiftedRight{}}, want: `{"entry":3,"kind":"answer","severity":"imo","shift-right":true}`},
		{name: "when ParseEntryOutline with a resolution of a policy marshalled then returns it", outline: TurnOutline{Position: 4, Kind: "resolution", Severity: MustGiven{Policy: PolicyID("tests")}, ShiftRight: NotShiftedRight{}}, want: `{"entry":4,"kind":"resolution","severity":"must","shift-right":false,"policy":"tests"}`},
		{name: "when ParseEntryOutline with a must of an absent policy marshalled then returns it", outline: TurnOutline{Position: 2, Kind: "reply", Severity: MustGiven{Policy: UntoldPolicy("absent")}, ShiftRight: Unmarked{}}, want: `{"entry":2,"kind":"reply","severity":"must","untold-policy":"absent"}`},
		{name: "when ParseEntryOutline with a must of no policy marshalled then returns it", outline: TurnOutline{Position: 2, Kind: "reply", Severity: MustGiven{Policy: NoPolicy{}}, ShiftRight: Unmarked{}}, want: `{"entry":2,"kind":"reply","severity":"must"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, err := json.Marshal(tt.outline.Fields())
			got, parseErr := ParseEntryOutline(content)

			if err != nil || string(content) != tt.want || parseErr != nil || !reflect.DeepEqual(got, tt.outline) {
				t.Errorf("got %s, %v, %#v, %v, want %s, <nil>, %#v, <nil>", content, err, got, parseErr, tt.want, tt.outline)
			}
		})
	}
}
