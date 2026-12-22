//go:build small

package change

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseEditProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseEdit with a failed edit check on the working tree then returns its report without reading what passed or what changed", property: func(id [20]byte, report string) bool {
			working := Tree(hex.EncodeToString(id[:]))
			content, err := json.Marshal(map[string]string{"tree": string(working), "report": "x" + report})
			if err != nil {
				return false
			}
			got, err := ParseEdit(func() (string, error) { return string(working), nil }, nil, func() LedgerRead { return Present{Content: content} }, nil, nil, nil)
			return err == nil && got == Refailed{Report: "x" + report}
		}},
		{name: "when ParseEdit with a misbehaving edit check on the working tree then returns its report without reading what passed or what changed", property: func(id [20]byte, report string) bool {
			working := Tree(hex.EncodeToString(id[:]))
			content, err := json.Marshal(map[string]string{"tree": string(working), "report": "x" + report})
			if err != nil {
				return false
			}
			got, err := ParseEdit(func() (string, error) { return string(working), nil }, nil, func() LedgerRead { return Absent{} }, func() LedgerRead { return Present{Content: content} }, nil, nil)
			return err == nil && got == Remisbehaved{Report: "x" + report}
		}},
		{name: "when ParseEdit with a passed edit check on another tree then returns the working tree with what changed since it", property: func(base [20]byte, id [32]byte, names string) bool {
			passed := Tree(hex.EncodeToString(base[:]))
			working := Tree(hex.EncodeToString(id[:]))
			content, err := json.Marshal(map[string]string{"tree": string(passed)})
			if err != nil {
				return false
			}
			var since [2]Tree
			got, err := ParseEdit(func() (string, error) { return string(working), nil }, func() LedgerRead { return Present{Content: content} }, func() LedgerRead { return Absent{} }, func() LedgerRead { return Absent{} }, nil, func(from Tree, to Tree) ([]byte, error) {
				since = [2]Tree{from, to}
				return []byte(names), nil
			})
			return err == nil && got == Edited{Tree: working, Changed: names} && since == [2]Tree{passed, working}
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

func TestParseEdit(t *testing.T) {
	tests := []struct {
		name         string
		workingTree  func() (string, error)
		passed       func() LedgerRead
		failed       func() LedgerRead
		misbehaved   func() LedgerRead
		headTree     func() ([]byte, error)
		changedSince func(Tree, Tree) ([]byte, error)
		want         Edit
		wantErr      string
	}{
		{name: "when ParseEdit with no edit check recorded and the branch head on the working tree then returns Unedited", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Absent{} }, headTree: func() ([]byte, error) {
			return []byte("4b825dc642cb6eb9a060e54bf8d69288fbee4904\n"), nil
		}, want: Unedited{}, wantErr: `<nil>`},
		{name: "when ParseEdit with no edit check recorded and the branch head on another tree then returns the working tree with what changed since the branch head", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Absent{} }, headTree: func() ([]byte, error) {
			return []byte("9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5\n"), nil
		}, changedSince: func(from Tree, to Tree) ([]byte, error) {
			return fmt.Appendf(nil, "%s..%s\x00", from, to), nil
		}, want: Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5..4b825dc642cb6eb9a060e54bf8d69288fbee4904\x00"}, wantErr: `<nil>`},
		{name: "when ParseEdit with a passed edit check on the working tree then returns Unedited", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}
		}, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Absent{} }, want: Unedited{}, wantErr: `<nil>`},
		{name: "when ParseEdit with a failed edit check on another tree then returns the working tree with what changed since the passed one", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5"}`)}
		}, failed: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"3b18e512dba79e4c8300dd08aeb37f8e728b8dad","report":"found TODO"}`)}
		}, misbehaved: func() LedgerRead { return Absent{} }, changedSince: func(from Tree, to Tree) ([]byte, error) {
			return fmt.Appendf(nil, "%s..%s\x00", from, to), nil
		}, want: Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5..4b825dc642cb6eb9a060e54bf8d69288fbee4904\x00"}, wantErr: `<nil>`},
		{name: "when ParseEdit with the working tree unreadable then returns an error reading nothing else", workingTree: func() (string, error) { return "", errors.New("exit status 128") }, want: nil, wantErr: `cannot compute the hash of the working tree: exit status 128`},
		{name: "when ParseEdit with no hash of the working tree then returns an error reading nothing else", workingTree: func() (string, error) { return "", nil }, want: nil, wantErr: `git gave no hash of the working tree: "" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseEdit with a failed edit check that is not JSON then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Present{Content: []byte(`{`)} }, misbehaved: func() LedgerRead { return Absent{} }, want: nil, wantErr: `the failed edit check is not one JSON object: unexpected end of JSON input`},
		{name: "when ParseEdit with a failed edit check without a report then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}
		}, misbehaved: func() LedgerRead { return Absent{} }, want: nil, wantErr: `the failed edit check lacks "report"`},
		{name: "when ParseEdit with a failed edit check on no tree then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Present{Content: []byte(`{"tree":"x","report":"found TODO"}`)} }, misbehaved: func() LedgerRead { return Absent{} }, want: nil, wantErr: `the "tree" of the failed edit check: "x" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseEdit with an unreadable failed edit check then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Unreadable{Err: errors.New("permission denied")} }, misbehaved: func() LedgerRead { return Absent{} }, want: nil, wantErr: `cannot read the failed edit check from the ledger: permission denied`},
		{name: "when ParseEdit with a misbehaving edit check on another tree then returns the working tree with what changed since the passed one", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5"}`)}
		}, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"3b18e512dba79e4c8300dd08aeb37f8e728b8dad","report":"cannot measure"}`)}
		}, changedSince: func(from Tree, to Tree) ([]byte, error) {
			return fmt.Appendf(nil, "%s..%s\x00", from, to), nil
		}, want: Edited{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Changed: "9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5..4b825dc642cb6eb9a060e54bf8d69288fbee4904\x00"}, wantErr: `<nil>`},
		{name: "when ParseEdit with a failed edit check on another tree and a misbehaving one on the working tree then returns the misbehaving report", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"3b18e512dba79e4c8300dd08aeb37f8e728b8dad","report":"found TODO"}`)}
		}, misbehaved: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","report":"cannot measure"}`)}
		}, want: Remisbehaved{Report: "cannot measure"}, wantErr: `<nil>`},
		{name: "when ParseEdit with a misbehaving edit check without a report then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}
		}, want: nil, wantErr: `the misbehaving edit check lacks "report"`},
		{name: "when ParseEdit with a misbehaving edit check on no tree then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Present{Content: []byte(`{"tree":"x","report":"cannot measure"}`)} }, want: nil, wantErr: `the "tree" of the misbehaving edit check: "x" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseEdit with an unreadable misbehaving edit check then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Unreadable{Err: errors.New("permission denied")} }, want: nil, wantErr: `cannot read the misbehaving edit check from the ledger: permission denied`},
		{name: "when ParseEdit with a passed edit check holding an unknown key then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5","report":"found TODO"}`)}
		}, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Absent{} }, want: nil, wantErr: `the passed edit check holds the unknown key "report"`},
		{name: "when ParseEdit with a passed edit check on no tree then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Present{Content: []byte(`{"tree":"x"}`)} }, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Absent{} }, want: nil, wantErr: `the "tree" of the passed edit check: "x" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseEdit with an unreadable passed edit check then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Unreadable{Err: errors.New("permission denied")} }, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Absent{} }, want: nil, wantErr: `cannot read the passed edit check from the ledger: permission denied`},
		{name: "when ParseEdit with the tree of the branch head unreadable then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Absent{} }, headTree: func() ([]byte, error) {
			return nil, errors.New("exit status 128")
		}, want: nil, wantErr: `cannot read the tree of the branch head: exit status 128`},
		{name: "when ParseEdit with no tree of the branch head then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead { return Absent{} }, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Absent{} }, headTree: func() ([]byte, error) {
			return nil, nil
		}, want: nil, wantErr: `git gave no tree of the branch head: "" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseEdit with what changed unreadable then returns an error", workingTree: func() (string, error) { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil }, passed: func() LedgerRead {
			return Present{Content: []byte(`{"tree":"9bc0b5c8a3a0b8e2c1d0d3c0b6a1f0e9d8c7b6a5"}`)}
		}, failed: func() LedgerRead { return Absent{} }, misbehaved: func() LedgerRead { return Absent{} }, changedSince: func(Tree, Tree) ([]byte, error) {
			return nil, errors.New("exit status 128")
		}, want: nil, wantErr: `cannot read what changed since the last edit check that passed: exit status 128`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEdit(tt.workingTree, tt.passed, tt.failed, tt.misbehaved, tt.headTree, tt.changedSince)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
