package change

import (
	"fmt"
	"slices"
	"strconv"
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

type NoRepository struct {
	Remote string
	URL    string
}

func (n NoRepository) Error() string {
	return "the push URL " + strconv.Quote(n.URL) + " of the remote " + strconv.Quote(n.Remote) + " names no repository: its path gives no owner or no name"
}

func ParsePush(branch string, pushRemote func() ([]byte, error), pushURL func(string) ([]byte, error)) (Push, error) {
	remote, err := pushRemote()
	if err != nil {
		return nil, fmt.Errorf("cannot read from git the repository the branch %q is pushed to: %w", branch, err)
	}
	name := strings.TrimSuffix(string(remote), "\n")
	if name == "" || name == "." {
		return Unpushed{}, nil
	}
	given, err := pushURL(name)
	if err != nil {
		return nil, fmt.Errorf("cannot read from git the repository the branch %q is pushed to: cannot read the push URL of the remote %q: %w", branch, name, err)
	}
	url := string(given)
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
		return nil, NoRepository{Remote: name, URL: strings.TrimSuffix(url, "\n")}
	}
	return PushedTo{Owner: parts[len(parts)-2], Name: parts[len(parts)-1]}, nil
}
