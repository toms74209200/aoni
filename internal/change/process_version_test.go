//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseProcessVersion(t *testing.T) {
	tests := []struct {
		name    string
		files   ProcessFiles
		want    Version
		wantErr string
	}{
		{name: "when ParseProcessVersion with files that were read and some that were not then returns the digest of each it has", files: ProcessFiles{Settings: FileContent("[state-machine.review]\r\nmax-reviews = 3\n"), Rules: DirectoryUnlisted{}, Checks: DirectoryListed{}, Policies: DirectoryListed{{Name: "errors", Reading: FileUnread{}}, {Name: "", Reading: FileContent("")}}}, want: Version{Settings: Digest("be9898673da104de"), Rules: Unlistable{}, Checks: FileDigests{}, Policies: FileDigests{"errors": Undigested{}, "": Digest("e3b0c44298fc1c14")}}, wantErr: "<nil>"},
		{name: "when ParseProcessVersion with no settings file then returns no settings", files: ProcessFiles{Settings: NoFile{}, Rules: DirectoryListed{}, Checks: DirectoryListed{}, Policies: DirectoryListed{}}, want: Version{Settings: NoSettings{}, Rules: FileDigests{}, Checks: FileDigests{}, Policies: FileDigests{}}, wantErr: "<nil>"},
		{name: "when ParseProcessVersion with a settings file that cannot be read then returns them without a digest", files: ProcessFiles{Settings: FileUnread{}, Rules: DirectoryListed{}, Checks: DirectoryListed{}, Policies: DirectoryListed{}}, want: Version{Settings: Undigested{}, Rules: FileDigests{}, Checks: FileDigests{}, Policies: FileDigests{}}, wantErr: "<nil>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.want.Aoni = tt.name
			seen := Instant(len(tt.name))
			got, err := ParseProcessVersion(tt.name, tt.files, seen)
			if want := (ProcessVersion{Seen: seen, Version: tt.want}); !reflect.DeepEqual(got, want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %+v, %v, want %+v, %s", got, err, want, tt.wantErr)
			}
		})
	}
}

func TestParseProcessVersionOfNone(t *testing.T) {
	tests := []struct {
		name    string
		files   ProcessFiles
		wantErr string
	}{
		{name: "when ParseProcessVersion with names of files that are not UTF-8 then returns an error naming one of each directory", files: ProcessFiles{Settings: NoFile{}, Rules: DirectoryListed{{Name: "\xff", Reading: FileContent("")}}, Checks: DirectoryListed{{Name: "a", Reading: FileContent("")}, {Name: "b\xfe", Reading: FileUnread{}}}, Policies: DirectoryListed{{Name: "\xfd", Reading: FileContent("")}}}, wantErr: "the name of the file \"\\xff\".toml is not UTF-8\nthe name of the file \"b\\xfe\".toml is not UTF-8\nthe name of the file \"\\xfd\".toml is not UTF-8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseProcessVersion(tt.name, tt.files, Instant(len(tt.name))); fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, want %s", err, tt.wantErr)
			}
		})
	}
}
