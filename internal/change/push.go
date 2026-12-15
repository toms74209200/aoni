package change

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var ErrNoRepository = errors.New("names no repository: its path gives no owner or no name")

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

func ParsePush(remote string, pushURL func(string) (string, error)) (Push, error) {
	name := strings.TrimSuffix(remote, "\n")
	if name == "" || name == "." {
		return Unpushed{}, nil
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
		return Unpushed{}, nil
	}
	parts := strings.Split(path, "/")
	if len(parts) < 2 || slices.Contains(parts[len(parts)-2:], "") {
		return nil, fmt.Errorf("the push URL %q of the remote %q %w", strings.TrimSuffix(url, "\n"), name, ErrNoRepository)
	}
	return PushedTo{Owner: parts[len(parts)-2], Name: parts[len(parts)-1]}, nil
}
