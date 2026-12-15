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
		name      string
		remote    string
		urls      map[string]string
		urlErr    error
		want      Push
		wantErr   string
		wantCause string
	}{
		{name: "when ParsePush with no push remote then returns Unpushed", remote: "\n", urls: map[string]string{}, urlErr: nil, want: Unpushed{}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with an HTTPS URL then returns its owner and name", remote: "fork\n", urls: map[string]string{"fork": "https://github.com/agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with an HTTPS URL without .git then returns its owner and name", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/agent/aoni\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with an HTTPS URL ending in .git/ then returns its owner and name", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/agent/aoni.git/\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with an scp URL then returns its owner and name", remote: "origin\n", urls: map[string]string{"origin": "git@github.com:agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with an SSH URL with a port then returns its owner and name", remote: "origin\n", urls: map[string]string{"origin": "ssh://git@github.com:22/agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with a URL of another host then returns its owner and name", remote: "origin\n", urls: map[string]string{"origin": "https://git.example.com/agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with a URL of a longer path then returns its last two parts", remote: "origin\n", urls: map[string]string{"origin": "https://git.example.com/group/agent/aoni.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni"}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with a name ending in .git twice then returns the name with one .git removed", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/agent/aoni.git.git\n"}, urlErr: nil, want: PushedTo{Owner: "agent", Name: "aoni.git"}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with an absolute local path then returns Unpushed", remote: "origin\n", urls: map[string]string{"origin": "/srv/git/agent/aoni.git\n"}, urlErr: nil, want: Unpushed{}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with a relative local path holding a colon then returns Unpushed", remote: "origin\n", urls: map[string]string{"origin": "./agent:x/aoni.git\n"}, urlErr: nil, want: Unpushed{}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with a file URL then returns Unpushed", remote: "origin\n", urls: map[string]string{"origin": "file:///srv/git/agent/aoni.git\n"}, urlErr: nil, want: Unpushed{}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with the remote . then returns Unpushed", remote: ".\n", urls: map[string]string{}, urlErr: errors.New("exit status 2"), want: Unpushed{}, wantErr: `<nil>`, wantCause: `<nil>`},
		{name: "when ParsePush with an scp URL of one part then returns an error that names no repository", remote: "origin\n", urls: map[string]string{"origin": "git@github.com:aoni.git\n"}, urlErr: nil, want: nil, wantErr: `the push URL "git@github.com:aoni.git" of the remote "origin" names no repository: its path gives no owner or no name`, wantCause: `names no repository: its path gives no owner or no name`},
		{name: "when ParsePush with an HTTPS URL of one part then returns an error that names no repository", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/aoni.git\n"}, urlErr: nil, want: nil, wantErr: `the push URL "https://github.com/aoni.git" of the remote "origin" names no repository: its path gives no owner or no name`, wantCause: `names no repository: its path gives no owner or no name`},
		{name: "when ParsePush with an HTTPS URL with an empty owner then returns an error that names no repository", remote: "origin\n", urls: map[string]string{"origin": "https://github.com//aoni.git\n"}, urlErr: nil, want: nil, wantErr: `the push URL "https://github.com//aoni.git" of the remote "origin" names no repository: its path gives no owner or no name`, wantCause: `names no repository: its path gives no owner or no name`},
		{name: "when ParsePush with an HTTPS URL with an empty name then returns an error that names no repository", remote: "origin\n", urls: map[string]string{"origin": "https://github.com/agent//\n"}, urlErr: nil, want: nil, wantErr: `the push URL "https://github.com/agent//" of the remote "origin" names no repository: its path gives no owner or no name`, wantCause: `names no repository: its path gives no owner or no name`},
		{name: "when ParsePush with a failing read of the URL then returns an error", remote: "gone\n", urls: map[string]string{}, urlErr: errors.New("exit status 2"), want: nil, wantErr: `cannot read the push URL of the remote "gone": exit status 2`, wantCause: `exit status 2`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePush(tt.remote, func(name string) (string, error) {
				return tt.urls[name], tt.urlErr
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr || fmt.Sprint(errors.Unwrap(err)) != tt.wantCause {
				t.Errorf("got %v, %v, want %v, %s caused by %s", got, err, tt.want, tt.wantErr, tt.wantCause)
			}
		})
	}
}
