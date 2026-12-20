//go:build small

package change

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseApprovalProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseApproval with a SHA-1 tree given alone then returns it approved by an unknown approver", property: func(id [20]byte) bool {
			want := Approval{Tree: Tree(hex.EncodeToString(id[:])), By: ApprovedByUnknown{}}
			input, err := json.Marshal(map[string]string{"tree": string(want.Tree)})
			if err != nil {
				return false
			}
			got, err := ParseApproval(input)
			return err == nil && got == want
		}},
		{name: "when ParseApproval with a key besides the tree then returns an error naming it", property: func(first rune, rest string) bool {
			key := "x" + string(first) + rest
			input, err := json.Marshal(map[string]string{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", key: "v"})
			if err != nil {
				return false
			}
			_, err = ParseApproval(input)
			return fmt.Sprint(err) == fmt.Sprintf("%s is not a field of an approval", key)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseApproval(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Approval
		wantErr string
	}{
		{name: "when ParseApproval with a tree given without its approver then returns it approved by an unknown approver", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, want: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByUnknown{}}, wantErr: `<nil>`},
		{name: "when ParseApproval with a tree approved by a human then returns it approved by a human", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "human"}`, want: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByHuman{}}, wantErr: `<nil>`},
		{name: "when ParseApproval with a tree approved by the rules without the rules then returns it approved by the rules naming none", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "rule"}`, want: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByRule{}}, wantErr: `<nil>`},
		{name: "when ParseApproval with a tree approved by the rules it names then returns it approved by the rules naming them in their order", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "rule", "rules": ["dependency-updates", "lock-files"]}`, want: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByRule{Rules: []string{"dependency-updates", "lock-files"}}}, wantErr: `<nil>`},
		{name: "when ParseApproval with the rules given before their approver then returns it approved by the rules naming them", input: `{"rules": ["dependency-updates"], "by": "rule", "tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, want: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByRule{Rules: []string{"dependency-updates"}}}, wantErr: `<nil>`},
		{name: "when ParseApproval with a tree approved by a human naming rules then returns an error", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "human", "rules": ["dependency-updates"]}`, wantErr: `the approval names the rules ["dependency-updates"] but is not by "rule"`},
		{name: "when ParseApproval with a tree without its approver naming rules then returns an error", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "rules": ["dependency-updates"]}`, wantErr: `the approval names the rules ["dependency-updates"] but is not by "rule"`},
		{name: "when ParseApproval with a tree approved by the rules naming none then returns an error", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "rule", "rules": []}`, wantErr: `rules names no rule`},
		{name: "when ParseApproval with a tree approved by the rules naming an empty rule then returns an error", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "rule", "rules": [""]}`, wantErr: `rules[0] is empty or null`},
		{name: "when ParseApproval with a tree approved by the rules naming them in a string then returns an error", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "rule", "rules": "dependency-updates"}`, wantErr: `rules is not a JSON list: `},
		{name: "when ParseApproval with an approver neither a human nor a rule then returns an error", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "bot"}`, wantErr: `by "bot" is neither "human" nor "rule"`},
		{name: "when ParseApproval with a number for the approver then returns an error", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": 1}`, wantErr: `by is of the wrong type: `},
		{name: "when ParseApproval with a tree that is not an object id then returns an error", input: `{"tree": "t"}`, wantErr: `tree: "t" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseApproval with input that is not JSON then returns an error", input: `tree: t`, wantErr: `the approval is not one JSON object: `},
		{name: "when ParseApproval with an empty JSON object then returns an error naming the tree", input: `{}`, wantErr: `the approval lacks "tree"`},
		{name: "when ParseApproval with an empty tree then returns an error", input: `{"tree": ""}`, wantErr: `tree is empty or null`},
		{name: "when ParseApproval with a number for the tree then returns an error", input: `{"tree": 1}`, wantErr: `tree is of the wrong type: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseApproval([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestApprovalMarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		approval Approval
		want     string
	}{
		{name: "when MarshalJSON with an approval by a human then returns the tree by a human", approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByHuman{}}, want: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","by":"human"}`},
		{name: "when MarshalJSON with an approval by the rules naming them then returns the tree by a rule with the rules", approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByRule{Rules: []string{"dependency-updates", "lock-files"}}}, want: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","by":"rule","rules":["dependency-updates","lock-files"]}`},
		{name: "when MarshalJSON with an approval by the rules naming none then returns the tree by a rule without the rules", approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByRule{}}, want: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","by":"rule"}`},
		{name: "when MarshalJSON with an approval by an unknown approver then returns the tree without its approver", approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByUnknown{}}, want: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.approval)

			if string(got) != tt.want || err != nil {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestRecordedApprovalMarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		approval RecordedApproval
		want     string
		wantErr  string
	}{
		{name: "when MarshalJSON with an approval by a human then returns it by a human without a tree", approval: RecordedApproval{By: ApprovedByHuman{}}, want: `{"by":"human"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an approval by the rules naming them then returns it by a rule with the rules in their order", approval: RecordedApproval{By: ApprovedByRule{Rules: []string{"dependency-updates", "lock-files"}}}, want: `{"by":"rule","rules":["dependency-updates","lock-files"]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an approval by the rules naming none then returns it by a rule without the rules", approval: RecordedApproval{By: ApprovedByRule{}}, want: `{"by":"rule"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an approval by an unknown approver then returns an empty object", approval: RecordedApproval{By: ApprovedByUnknown{}}, want: `{}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an approval of no approver then returns an error", approval: RecordedApproval{}, want: ``, wantErr: `the approval has no approver: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.approval.MarshalJSON()

			if string(got) != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestRecordedApprovalUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    RecordedApproval
		wantErr string
	}{
		{name: "when UnmarshalJSON with an approval by a human then returns it by a human", input: `{"by": "human"}`, want: RecordedApproval{By: ApprovedByHuman{}}, wantErr: `<nil>`},
		{name: "when UnmarshalJSON with an approval by the rules it names then returns it by the rules naming them in their order", input: `{"by": "rule", "rules": ["dependency-updates", "lock-files"]}`, want: RecordedApproval{By: ApprovedByRule{Rules: []string{"dependency-updates", "lock-files"}}}, wantErr: `<nil>`},
		{name: "when UnmarshalJSON with an approval by the rules naming none then returns it by the rules naming none", input: `{"by": "rule"}`, want: RecordedApproval{By: ApprovedByRule{}}, wantErr: `<nil>`},
		{name: "when UnmarshalJSON with an empty object then returns it by an unknown approver", input: `{}`, want: RecordedApproval{By: ApprovedByUnknown{}}, wantErr: `<nil>`},
		{name: "when UnmarshalJSON with an approval by a human naming rules then returns an error", input: `{"by": "human", "rules": ["dependency-updates"]}`, want: RecordedApproval{}, wantErr: `the approval names the rules ["dependency-updates"] but is not by "rule"`},
		{name: "when UnmarshalJSON with an approver neither a human nor a rule then returns an error", input: `{"by": "bot"}`, want: RecordedApproval{}, wantErr: `by "bot" is neither "human" nor "rule"`},
		{name: "when UnmarshalJSON with a tree then returns an error naming it", input: `{"by": "human", "tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, want: RecordedApproval{}, wantErr: `tree is not a field of an approval`},
		{name: "when UnmarshalJSON with input that is not one JSON object then returns an error", input: `"human"`, want: RecordedApproval{}, wantErr: `the approval is not one JSON object: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got RecordedApproval

			err := got.UnmarshalJSON([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestApprovalMarshalJSONWithoutApprover(t *testing.T) {
	tests := []struct {
		name     string
		approval Approval
		wantErr  string
	}{
		{name: "when MarshalJSON with an approval naming no approver then returns an error", approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: nil}, wantErr: `the approval has no approver: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.approval.MarshalJSON()

			if got != nil || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want nil, %v", got, err, tt.wantErr)
			}
		})
	}
}
