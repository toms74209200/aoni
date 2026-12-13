//go:build small

package change

import (
	"errors"
	"io/fs"
	"os"
	"reflect"
	"syscall"
	"testing"
)

func TestParseRecording(t *testing.T) {
	tests := []struct {
		name    string
		link    error
		cleanup error
		want    Recording
	}{
		{name: "when ParseRecording with the ledger linked and cleaned up then returns Recorded", link: nil, cleanup: nil, want: Recorded{}},
		{name: "when ParseRecording with a ledger already in place then returns AlreadyAgreed", link: &os.LinkError{Op: "link", Old: "tmp", New: "decisions.json", Err: syscall.EEXIST}, cleanup: nil, want: AlreadyAgreed{}},
		{name: "when ParseRecording with a link that fails otherwise then returns RecordFailed with the error", link: &os.LinkError{Op: "link", Old: "tmp", New: "decisions.json", Err: syscall.EACCES}, cleanup: nil, want: RecordFailed{Err: &os.LinkError{Op: "link", Old: "tmp", New: "decisions.json", Err: syscall.EACCES}}},
		{name: "when ParseRecording with the ledger linked but not cleaned up then returns RecordFailed with the cleanup error", link: nil, cleanup: &fs.PathError{Op: "remove", Path: "tmp", Err: fs.ErrPermission}, want: RecordFailed{Err: errors.Join(nil, &fs.PathError{Op: "remove", Path: "tmp", Err: fs.ErrPermission})}},
		{name: "when ParseRecording with a ledger already in place and no cleanup then returns RecordFailed with both errors", link: &os.LinkError{Op: "link", Old: "tmp", New: "decisions.json", Err: syscall.EEXIST}, cleanup: &fs.PathError{Op: "remove", Path: "tmp", Err: fs.ErrPermission}, want: RecordFailed{Err: errors.Join(&os.LinkError{Op: "link", Old: "tmp", New: "decisions.json", Err: syscall.EEXIST}, &fs.PathError{Op: "remove", Path: "tmp", Err: fs.ErrPermission})}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseRecording(tt.link, tt.cleanup)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
