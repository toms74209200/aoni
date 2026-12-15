//go:build small

package change

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestPatternsUnmarshalYAML(t *testing.T) {
	tests := []struct {
		name    string
		globs   string
		want    patterns
		wantErr string
	}{
		{name: "when UnmarshalYAML with a double star then returns a pattern of any characters", globs: `['src/**']`, want: patterns{including{expr: regexp.MustCompile(`^src/.*$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with a star then returns a pattern of any characters but a slash", globs: `['*.go']`, want: patterns{including{expr: regexp.MustCompile(`^[^/]*\.go$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with a question mark a plus or a range then returns them as a regular expression", globs: `['v[0-9]+.x?']`, want: patterns{including{expr: regexp.MustCompile(`^v[0-9]+\.x?$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with a pattern led by an exclamation mark then returns it excluding", globs: `['**.go', '!vendor/**']`, want: patterns{including{expr: regexp.MustCompile(`^.*\.go$`)}, excluding{expr: regexp.MustCompile(`^vendor/.*$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with other characters then returns them quoted", globs: `['a(b)|c$']`, want: patterns{including{expr: regexp.MustCompile(`^a\(b\)\|c\$$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with an empty pattern then returns an error", globs: `['']`, want: nil, wantErr: `"" is no pattern`},
		{name: "when UnmarshalYAML with an exclamation mark alone then returns an error", globs: `['!']`, want: nil, wantErr: `"!" is no pattern`},
		{name: "when UnmarshalYAML with a pattern that is not a regular expression then returns an error", globs: `['[a']`, want: nil, wantErr: `"[a" is no pattern`},
		{name: "when UnmarshalYAML with a string instead of a list then returns an error", globs: `main`, want: nil, wantErr: `yaml: unmarshal errors:`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got patterns

			err := yaml.Unmarshal([]byte(tt.globs), &got)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestPatternsTakeIn(t *testing.T) {
	tests := []struct {
		name     string
		patterns patterns
		names    []string
		want     []string
	}{
		{name: "when takeIn with no patterns then returns no names", patterns: patterns{}, names: []string{"main"}, want: []string{}},
		{name: "when takeIn with a pattern matching a name then returns it", patterns: patterns{including{expr: regexp.MustCompile(`^release/.*$`)}}, names: []string{"main", "release/1.0"}, want: []string{"release/1.0"}},
		{name: "when takeIn with an excluding pattern after a matching one then returns the name left out", patterns: patterns{including{expr: regexp.MustCompile(`^.*\.go$`)}, excluding{expr: regexp.MustCompile(`^vendor/.*$`)}}, names: []string{"vendor/a.go", "a.go"}, want: []string{"a.go"}},
		{name: "when takeIn with a matching pattern after an excluding one then returns the name taken back in", patterns: patterns{excluding{expr: regexp.MustCompile(`^release/.*$`)}, including{expr: regexp.MustCompile(`^release/1\.0$`)}}, names: []string{"release/1.0", "release/2.0"}, want: []string{"release/1.0"}},
		{name: "when takeIn with only an excluding pattern then returns no names", patterns: patterns{excluding{expr: regexp.MustCompile(`^main$`)}}, names: []string{"main", "develop"}, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.patterns.takeIn(tt.names)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
