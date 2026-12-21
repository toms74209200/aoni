package change

import (
	"regexp"
	"strings"
)

type Glob struct {
	Text    string
	Pattern *regexp.Regexp
}

func parseGlob(glob string) (*regexp.Regexp, bool) {
	if glob == "" || strings.ContainsAny(glob, "[]!+") {
		return nil, false
	}
	var expression strings.Builder
	for i := 0; i < len(glob); i++ {
		switch {
		case strings.HasPrefix(glob[i:], "**"):
			expression.WriteString(".*")
			i++
		case glob[i] == '*':
			expression.WriteString("[^/]*")
		case glob[i] == '?':
			expression.WriteString("[^/]?")
		default:
			expression.WriteString(regexp.QuoteMeta(glob[i : i+1]))
		}
	}
	return regexp.MustCompile("^" + expression.String() + "$"), true
}
