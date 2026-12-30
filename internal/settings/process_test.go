//go:build medium

package settings

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestReadProcess(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		dirs  []string
		want  change.ProcessFiles
	}{
		{name: "when ReadProcess with files of every kind then returns the content of each named by file in name order", files: map[string]string{".shampoo/settings.toml": "[review]\r\n", ".shampoo/rules/no-todo.toml": "check = \"lint\"\n", ".shampoo/rules/no-fmt.toml": "", ".shampoo/checks/test.toml": "command = \"make test\"\n", ".shampoo/checks/lint.toml": "command = \"make lint\"\n", ".shampoo/policies/tests.toml": "text = \"t\"\n", ".shampoo/policies/errors.toml": "text = \"e\"\n"}, dirs: []string{".shampoo/rules", ".shampoo/checks", ".shampoo/policies"}, want: change.ProcessFiles{
			Settings: change.FileContent("[review]\r\n"),
			Rules:    change.DirectoryListed{{Name: "no-fmt", Reading: change.FileContent("")}, {Name: "no-todo", Reading: change.FileContent("check = \"lint\"\n")}},
			Checks:   change.DirectoryListed{{Name: "lint", Reading: change.FileContent("command = \"make lint\"\n")}, {Name: "test", Reading: change.FileContent("command = \"make test\"\n")}},
			Policies: change.DirectoryListed{{Name: "errors", Reading: change.FileContent("text = \"e\"\n")}, {Name: "tests", Reading: change.FileContent("text = \"t\"\n")}},
		}},
		{name: "when ReadProcess with files that are not TOML or lie deeper then returns the TOML ones alone", files: map[string]string{".shampoo/checks/lint.toml": "x", ".shampoo/checks/README.md": "# r\n", ".shampoo/checks/lint.toml.bak": "x", ".shampoo/checks/old/test.toml": "x"}, dirs: []string{".shampoo/checks/old"}, want: change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{{Name: "lint", Reading: change.FileContent("x")}}, Policies: change.DirectoryListed{}}},
		{name: "when ReadProcess with no .shampoo directory then returns no file of any kind", files: map[string]string{}, dirs: []string{}, want: change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{}}},
		{name: "when ReadProcess with directories named like files then returns why each cannot be read beside those that can", files: map[string]string{".shampoo/policies/tests.toml": "x"}, dirs: []string{".shampoo/settings.toml", ".shampoo/policies/errors.toml"}, want: change.ProcessFiles{Settings: change.FileUnread{Err: syscall.EISDIR}, Rules: change.DirectoryListed{}, Checks: change.DirectoryListed{}, Policies: change.DirectoryListed{{Name: "errors", Reading: change.FileUnread{Err: syscall.EISDIR}}, {Name: "tests", Reading: change.FileContent("x")}}}},
		{name: "when ReadProcess with files where the directories go then returns why each cannot be listed", files: map[string]string{".shampoo/rules": "", ".shampoo/checks": "", ".shampoo/policies": ""}, dirs: []string{".shampoo"}, want: change.ProcessFiles{Settings: change.NoFile{}, Rules: change.DirectoryUnlisted{Err: syscall.ENOTDIR}, Checks: change.DirectoryUnlisted{Err: syscall.ENOTDIR}, Policies: change.DirectoryUnlisted{Err: syscall.ENOTDIR}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for _, dir := range tt.dirs {
				if err := os.MkdirAll(filepath.Join(root, dir), os.ModePerm); err != nil {
					t.Fatal(err)
				}
			}
			for path, content := range tt.files {
				if err := os.WriteFile(filepath.Join(root, path), []byte(content), os.ModePerm); err != nil {
					t.Fatal(err)
				}
			}

			got := ReadProcess(root)

			if unread, is := got.Settings.(change.FileUnread); is {
				got.Settings = change.FileUnread{Err: errors.Unwrap(unread.Err)}
			}
			for _, directory := range []*change.DirectoryReading{&got.Rules, &got.Checks, &got.Policies} {
				switch d := (*directory).(type) {
				case change.DirectoryUnlisted:
					*directory = change.DirectoryUnlisted{Err: errors.Unwrap(d.Err)}
				case change.DirectoryListed:
					for index, file := range d {
						if unread, is := file.Reading.(change.FileUnread); is {
							d[index].Reading = change.FileUnread{Err: errors.Unwrap(unread.Err)}
						}
					}
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReadProcess() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
