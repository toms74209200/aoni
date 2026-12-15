package change

import (
	"fmt"
	"slices"
	"strings"
)

//sumtype:decl
type Push interface {
	push()
}

type PushedTo struct {
	Owner string
	Name  string
}

type Unpushed struct{}

func (PushedTo) push() {}
func (Unpushed) push() {}

//sumtype:decl
type Pushing interface {
	pushing()
}

type Pushable struct {
	Push Push
}

type NoRepository struct {
	Remote string
	URL    string
}

func (Pushable) pushing()     {}
func (NoRepository) pushing() {}

func ParsePush(remote string, pushURL func(string) (string, error)) (Pushing, error) {
	name := strings.TrimSuffix(remote, "\n")
	if name == "" || name == "." {
		return Pushable{Push: Unpushed{}}, nil
	}
	url, err := pushURL(name)
	if err != nil {
		return nil, fmt.Errorf("cannot read the push URL of the remote %q: %w", name, err)
	}
	trimmed := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(url, "\n"), "/"), ".git")
	scheme, rest, isURL := strings.Cut(trimmed, "://")
	host, path, scp := strings.Cut(trimmed, ":")
	if isURL {
		host, path, _ = strings.Cut(rest, "/")
	}
	if isURL && scheme == "file" || !isURL && (!scp || strings.Contains(host, "/")) {
		return Pushable{Push: Unpushed{}}, nil
	}
	parts := strings.Split(path, "/")
	if len(parts) < 2 || slices.Contains(parts[len(parts)-2:], "") {
		return NoRepository{Remote: name, URL: strings.TrimSuffix(url, "\n")}, nil
	}
	return Pushable{Push: PushedTo{Owner: parts[len(parts)-2], Name: parts[len(parts)-1]}}, nil
}
