//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/BurntSushi/toml"
)

func TestParseChecksProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseChecks with a command in each configuration then returns the checks in their order", property: func(names []string, commands []string, first rune) bool {
			files := make([]CheckFile, 0, len(names))
			want := make([]Check, 0, len(names))
			for i := range min(len(names), len(commands)) {
				command := string(first) + commands[i]
				content, err := toml.Marshal(map[string]string{"command": command})
				if err != nil {
					return false
				}
				files = append(files, CheckFile{Name: names[i], Content: content})
				want = append(want, Check{Name: names[i], Command: Command(command), Size: Unsized{}})
			}
			got, err := ParseChecks(files)
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseChecks with a key besides the command then returns the check without it", property: func(name string, command string, key string, value string, first rune) bool {
			content, err := toml.Marshal(map[string]string{"command": string(first) + command, "x" + key: value})
			if err != nil {
				return false
			}
			got, err := ParseChecks([]CheckFile{{Name: name, Content: content}})
			return err == nil && reflect.DeepEqual(got, []Check{{Name: name, Command: Command(string(first) + command), Size: Unsized{}}})
		}},
		{name: "when ParseChecks with a configuration that has no command then returns an error naming its check", property: func(passing string, name string, first rune, command string) bool {
			content, err := toml.Marshal(map[string]string{"command": string(first) + command})
			if err != nil {
				return false
			}
			got, err := ParseChecks([]CheckFile{{Name: passing, Content: content}, {Name: name, Content: []byte("size = \"small\"\n")}})
			return got == nil && fmt.Sprint(err) == fmt.Sprintf("the configuration of the check %q has no command, or an empty one", name)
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

func TestParseChecks(t *testing.T) {
	tests := []struct {
		name    string
		files   []CheckFile
		want    []Check
		wantErr string
	}{
		{name: "when ParseChecks with no configuration then returns no checks", files: nil, want: []Check{}, wantErr: `<nil>`},
		{name: "when ParseChecks with a command and a size then returns the check", files: []CheckFile{{Name: "lint", Content: []byte("command = \"scripts/lint.sh --all\"\nsize = \"small\"\n")}}, want: []Check{{Name: "lint", Command: "scripts/lint.sh --all", Size: Sized{Size: Small{}}}}, wantErr: `<nil>`},
		{name: "when ParseChecks with the checks it needs then returns the check with them", files: []CheckFile{{Name: "acceptance", Content: []byte("command = \"scripts/test-acceptance.sh\"\nneeds = [\"build\", \"lint\"]\nsize = \"medium\"\n")}}, want: []Check{{Name: "acceptance", Command: "scripts/test-acceptance.sh", Needs: []string{"build", "lint"}, Size: Sized{Size: Medium{}}}}, wantErr: `<nil>`},
		{name: "when ParseChecks with no size then returns the check unsized", files: []CheckFile{{Name: "lint", Content: []byte("command = \"scripts/lint.sh\"\n")}}, want: []Check{{Name: "lint", Command: "scripts/lint.sh", Size: Unsized{}}}, wantErr: `<nil>`},
		{name: "when ParseChecks with the size large then returns the check large", files: []CheckFile{{Name: "e2e", Content: []byte("command = \"scripts/e2e.sh\"\nsize = \"large\"\n")}}, want: []Check{{Name: "e2e", Command: "scripts/e2e.sh", Size: Sized{Size: Large{}}}}, wantErr: `<nil>`},
		{name: "when ParseChecks with a size other than small, medium or large then returns an error naming its check", files: []CheckFile{{Name: "lint", Content: []byte("command = \"scripts/lint.sh\"\nsize = \"huge\"\n")}}, wantErr: `the configuration of the check "lint" has the size "huge", which is not small, medium or large`},
		{name: "when ParseChecks with a size that is not a string then returns an error naming its check", files: []CheckFile{{Name: "lint", Content: []byte("command = \"scripts/lint.sh\"\nsize = [1]\n")}}, wantErr: `the configuration of the check "lint" has a size that is not a string`},
		{name: "when ParseChecks with a string for the checks it needs then returns an error naming its check", files: []CheckFile{{Name: "acceptance", Content: []byte("command = \"scripts/test-acceptance.sh\"\nneeds = \"build\"\n")}}, wantErr: `the configuration of the check "acceptance" is not TOML in the shape of a check: `},
		{name: "when ParseChecks with an empty configuration then returns an error naming its check", files: []CheckFile{{Name: "lint", Content: []byte("")}}, wantErr: `the configuration of the check "lint" has no command, or an empty one`},
		{name: "when ParseChecks with an empty command then returns an error naming its check", files: []CheckFile{{Name: "lint", Content: []byte("command = \"\"\n")}}, wantErr: `the configuration of the check "lint" has no command, or an empty one`},
		{name: "when ParseChecks with a configuration that is not TOML then returns an error naming its check", files: []CheckFile{{Name: "lint", Content: []byte("command: scripts/lint.sh\n")}}, wantErr: `the configuration of the check "lint" is not TOML in the shape of a check: `},
		{name: "when ParseChecks with a list for the command then returns an error naming its check", files: []CheckFile{{Name: "lint", Content: []byte("command = [\"scripts/lint.sh\"]\n")}}, wantErr: `the configuration of the check "lint" is not TOML in the shape of a check: `},
		{name: "when ParseChecks with a number for the command then returns an error naming its check", files: []CheckFile{{Name: "lint", Content: []byte("command = 1\n")}}, wantErr: `the configuration of the check "lint" is not TOML in the shape of a check: `},
		{name: "when ParseChecks with a malformed configuration after a valid one then returns an error naming the malformed check", files: []CheckFile{{Name: "lint", Content: []byte("command = \"scripts/lint.sh\"\n")}, {Name: "test", Content: []byte("command =\n")}}, wantErr: `the configuration of the check "test" is not TOML in the shape of a check: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseChecks(tt.files)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseTOMLEntriesProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseTOMLEntries with names ending in .toml then returns each with its name in order", property: func(names []string) bool {
			files := make([]string, 0, len(names))
			want := make([]TOMLEntry, 0, len(names))
			for _, name := range names {
				files = append(files, name+".toml")
				want = append(want, TOMLEntry{File: name + ".toml", Name: name})
			}
			return reflect.DeepEqual(ParseTOMLEntries(files), want)
		}},
		{name: "when ParseTOMLEntries with names not ending in .toml then returns none of them", property: func(names []string) bool {
			files := make([]string, 0, len(names))
			for _, name := range names {
				files = append(files, name+".toml.bak")
			}
			return reflect.DeepEqual(ParseTOMLEntries(files), []TOMLEntry{})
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

func TestParseTOMLEntries(t *testing.T) {
	tests := []struct {
		name  string
		names []string
		want  []TOMLEntry
	}{
		{name: "when ParseTOMLEntries with no names then returns no entries", names: nil, want: []TOMLEntry{}},
		{name: "when ParseTOMLEntries with TOML among other files then returns only the TOML", names: []string{"README.md", "lint.toml", "test.toml~", "test.toml"}, want: []TOMLEntry{{File: "lint.toml", Name: "lint"}, {File: "test.toml", Name: "test"}}},
		{name: "when ParseTOMLEntries with a file named .toml then returns it with an empty name", names: []string{".toml"}, want: []TOMLEntry{{File: ".toml", Name: ""}}},
		{name: "when ParseTOMLEntries with a suffix differing in case then returns nothing", names: []string{"lint.TOML"}, want: []TOMLEntry{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseTOMLEntries(tt.names)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
