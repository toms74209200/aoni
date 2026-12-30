//go:build small

package change

import (
	"io/fs"
	"reflect"
	"testing"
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
