//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParsePush(t *testing.T) {
	tests := []struct {
		name             string
		branch           string
		remote           string
		remoteErr        error
		urls             map[string]string
		urlErr           error
		want             Push
		wantErr          string
		wantNoRepository bool
	}{
		{name: "when ParsePush with no push remote then returns Unpushed", branch: "add-greeting", remote: "\n", urls: map[string]string{}, urlErr: nil, want: Unpushed{}, wantErr: `<nil>`},
		{name: "when ParsePush with an HTTPS URL then returns its owner and name", branch: "add-greeting", remote: "fork\n", urls: map[string]string{"fork": "https://github.com/agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`},
		{name: "when ParsePush with an HTTPS URL without .git then returns its owner and name", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/agent/aoni\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`},
		{name: "when ParsePush with an HTTPS URL ending in .git/ then returns its owner and name", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/agent/aoni.git/\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`},
		{name: "when ParsePush with an scp URL then returns its owner and name", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "git@github.com:agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`},
		{name: "when ParsePush with an SSH URL with a port then returns its owner and name", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "ssh://git@github.com:22/agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`},
		{name: "when ParsePush with a URL of another host then returns its owner and name", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "https://git.example.com/agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`},
		{name: "when ParsePush with a URL of a longer path then returns its last two parts", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "https://git.example.com/group/agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`},
		{name: "when ParsePush with a name ending in .git twice then returns the name with one .git removed", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/agent/aoni.git.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni.git"}, wantErr: `<nil>`},
		{name: "when ParsePush with an absolute local path then returns Unpushed", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "/srv/git/agent/aoni.git\n"}, urlErr: nil, want: Unpushed{}, wantErr: `<nil>`},
		{name: "when ParsePush with a relative local path holding a colon then returns Unpushed", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "./agent:x/aoni.git\n"}, urlErr: nil, want: Unpushed{}, wantErr: `<nil>`},
		{name: "when ParsePush with a file URL then returns Unpushed", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "file:///srv/git/agent/aoni.git\n"}, urlErr: nil, want: Unpushed{}, wantErr: `<nil>`},
		{name: "when ParsePush with the remote . then returns Unpushed", branch: "add-greeting", remote: ".\n", urls: map[string]string{}, urlErr: errors.New("exit status 2"), want: Unpushed{}, wantErr: `<nil>`},
		{name: "when ParsePush with an scp URL of one part then returns the error NoRepository naming it", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "git@github.com:aoni.git\n"}, urlErr: nil, want: nil, wantErr: `the push URL "git@github.com:aoni.git" of the remote "origin" names no repository: its path gives no owner or no name`, wantNoRepository: true},
		{name: "when ParsePush with an HTTPS URL of one part then returns the error NoRepository naming it", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/aoni.git\n"}, urlErr: nil, want: nil, wantErr: `the push URL "https://github.com/aoni.git" of the remote "origin" names no repository: its path gives no owner or no name`, wantNoRepository: true},
		{name: "when ParsePush with an HTTPS URL with an empty owner then returns the error NoRepository naming it", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "https://github.com//aoni.git\n"}, urlErr: nil, want: nil, wantErr: `the push URL "https://github.com//aoni.git" of the remote "origin" names no repository: its path gives no owner or no name`, wantNoRepository: true},
		{name: "when ParsePush with an HTTPS URL with an empty name then returns the error NoRepository naming it", branch: "add-greeting", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/agent//\n"}, urlErr: nil, want: nil, wantErr: `the push URL "https://github.com/agent//" of the remote "origin" names no repository: its path gives no owner or no name`, wantNoRepository: true},
		{name: "when ParsePush with a failing read of the URL then returns an error", branch: "add-greeting", remote: "gone\n", urls: map[string]string{}, urlErr: errors.New("exit status 2"), want: nil, wantErr: `cannot read from git the repository the branch "add-greeting" is pushed to: cannot read the push URL of the remote "gone": exit status 2`},
		{name: "when ParsePush with a failing read of the push remote then returns an error", branch: "add-greeting", remoteErr: errors.New("exit status 128"), want: nil, wantErr: `cannot read from git the repository the branch "add-greeting" is pushed to: exit status 128`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePush(tt.branch, func() ([]byte, error) {
				return []byte(tt.remote), tt.remoteErr
			}, func(name string) ([]byte, error) {
				return []byte(tt.urls[name]), tt.urlErr
			})
			_, noRepository := err.(NoRepository)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr || noRepository != tt.wantNoRepository {
				t.Errorf("got %v, %v, of a push URL without a repository %v, want %v, %s, %v", got, err, noRepository, tt.want, tt.wantErr, tt.wantNoRepository)
			}
		})
	}
}
