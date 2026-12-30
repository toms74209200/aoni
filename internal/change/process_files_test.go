//go:build small

package change

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseReadable(t *testing.T) {
	tests := []struct {
		name      string
		directory DirectoryReading
		want      []CheckFile
		wantErr   error
	}{
		{name: "when ParseReadable with files that were all read then returns the content of each in order", directory: DirectoryListed{{Name: "lint", Reading: FileContent("a")}, {Name: "test", Reading: FileContent("b")}}, want: []CheckFile{{Name: "lint", Content: []byte("a")}, {Name: "test", Content: []byte("b")}}, wantErr: nil},
		{name: "when ParseReadable with no files then returns none", directory: DirectoryListed{}, want: []CheckFile{}, wantErr: nil},
		{name: "when ParseReadable with files that cannot be read then returns why the first cannot", directory: DirectoryListed{{Name: "lint", Reading: FileContent("a")}, {Name: "test", Reading: FileUnread{Err: fs.ErrPermission}}, {Name: "types", Reading: FileUnread{Err: fs.ErrInvalid}}}, want: nil, wantErr: fs.ErrPermission},
		{name: "when ParseReadable with a directory that cannot be listed then returns why", directory: DirectoryUnlisted{Err: fs.ErrInvalid}, want: nil, wantErr: fs.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReadable[CheckFile](tt.directory)
			if err != tt.wantErr || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestFileContentDigest(t *testing.T) {
	tests := []struct {
		name    string
		content FileContent
		want    Digest
	}{
		{name: "when Digest with the settings the spec names then returns their digest", content: FileContent("[state-machine.review]\nmax-reviews = 3\n"), want: "be9898673da104de"},
		{name: "when Digest with CR LF at the end of each line then returns the digest with LF", content: FileContent("[state-machine.review]\r\nmax-reviews = 3\r\n"), want: "be9898673da104de"},
		{name: "when Digest with nothing in the file then returns the digest of nothing", content: FileContent(""), want: "e3b0c44298fc1c14"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.content.Digest(); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestFileContentDigestLaws(t *testing.T) {
	tests := []struct {
		name string
		law  func(content, other []byte) bool
	}{
		{name: "when Digest with a CR alone put in then returns another digest", law: func(content, other []byte) bool {
			return FileContent(slices.Concat(content, []byte("\r"), []byte("x"), other)).Digest() != FileContent(slices.Concat(content, []byte("x"), other)).Digest()
		}},
		{name: "when Digest with either line ending in the middle then returns the same digest", law: func(content, other []byte) bool {
			return FileContent(slices.Concat(content, []byte("\r\n"), other)).Digest() == FileContent(slices.Concat(content, []byte("\n"), other)).Digest() || bytes.HasSuffix(content, []byte("\r"))
		}},
		{name: "when Digest with any content then returns 16 hexadecimal digits in lower case", law: func(content, _ []byte) bool {
			got := string(FileContent(content).Digest())
			return len(got) == 16 && strings.Trim(got, "0123456789abcdef") == ""
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.law, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestProcessFilesUnread(t *testing.T) {
	tests := []struct {
		name  string
		files ProcessFiles
		want  string
	}{
		{name: "when Unread with files that were all read then returns nil", files: ProcessFiles{Settings: FileContent("a"), Rules: DirectoryListed{{Name: "a", Reading: FileContent("a")}}, Checks: DirectoryListed{}, Policies: DirectoryListed{}}, want: "<nil>"},
		{name: "when Unread with no settings file then returns nil", files: ProcessFiles{Settings: NoFile{}, Rules: DirectoryListed{}, Checks: DirectoryListed{}, Policies: DirectoryListed{}}, want: "<nil>"},
		{name: "when Unread with files and a directory that cannot be read then returns why of each", files: ProcessFiles{Settings: FileUnread{Err: errors.New("settings")}, Rules: DirectoryListed{{Name: "a", Reading: FileUnread{Err: errors.New("rule a")}}, {Name: "b", Reading: FileUnread{Err: errors.New("rule b")}}}, Checks: DirectoryUnlisted{Err: errors.New("checks")}, Policies: DirectoryListed{{Name: "a", Reading: FileUnread{Err: errors.New("policy")}}}}, want: "settings\nrule a\nrule b\nchecks\npolicy"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fmt.Sprint(tt.files.Unread()); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
