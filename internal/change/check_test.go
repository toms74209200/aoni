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
				want = append(want, Check{Name: names[i], Command: Command(command)})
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
			return err == nil && reflect.DeepEqual(got, []Check{{Name: name, Command: Command(string(first) + command)}})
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
		{name: "when ParseChecks with a command and a size then returns the check", files: []CheckFile{{Name: "lint", Content: []byte("command = \"scripts/lint.sh --all\"\nsize = \"small\"\n")}}, want: []Check{{Name: "lint", Command: "scripts/lint.sh --all"}}, wantErr: `<nil>`},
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

func TestParseCheckEntriesProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseCheckEntries with names ending in .toml then returns each with its check name in order", property: func(names []string) bool {
			files := make([]string, 0, len(names))
			want := make([]CheckEntry, 0, len(names))
			for _, name := range names {
				files = append(files, name+".toml")
				want = append(want, CheckEntry{File: name + ".toml", Name: name})
			}
			return reflect.DeepEqual(ParseCheckEntries(files), want)
		}},
		{name: "when ParseCheckEntries with names not ending in .toml then returns none of them", property: func(names []string) bool {
			files := make([]string, 0, len(names))
			for _, name := range names {
				files = append(files, name+".toml.bak")
			}
			return reflect.DeepEqual(ParseCheckEntries(files), []CheckEntry{})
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

func TestParseCheckEntries(t *testing.T) {
	tests := []struct {
		name  string
		names []string
		want  []CheckEntry
	}{
		{name: "when ParseCheckEntries with no names then returns no entries", names: nil, want: []CheckEntry{}},
		{name: "when ParseCheckEntries with TOML among other files then returns only the TOML", names: []string{"README.md", "lint.toml", "test.toml~", "test.toml"}, want: []CheckEntry{{File: "lint.toml", Name: "lint"}, {File: "test.toml", Name: "test"}}},
		{name: "when ParseCheckEntries with a file named .toml then returns it with an empty check name", names: []string{".toml"}, want: []CheckEntry{{File: ".toml", Name: ""}}},
		{name: "when ParseCheckEntries with a suffix differing in case then returns nothing", names: []string{"lint.TOML"}, want: []CheckEntry{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCheckEntries(tt.names)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
