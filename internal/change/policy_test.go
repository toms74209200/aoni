//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParsePolicies(t *testing.T) {
	tests := []struct {
		name    string
		files   []PolicyFile
		want    []string
		wantErr string
	}{
		{name: "when ParsePolicies with no policies then returns none marked", files: []PolicyFile{}, want: []string{}, wantErr: `<nil>`},
		{name: "when ParsePolicies with policies for review, not for review and without review then returns those for review in their order", files: []PolicyFile{{Name: "tests", Content: []byte("review = true\n")}, {Name: "naming", Content: []byte("review = false\n")}, {Name: "layout", Content: []byte("text = 't'\n")}, {Name: "functions", Content: []byte("review = true\n")}}, want: []string{"tests", "functions"}, wantErr: `<nil>`},
		{name: "when ParsePolicies with a policy for review with a text and an example then returns it ignoring them", files: []PolicyFile{{Name: "functions", Content: []byte("review = true\ntext = 't'\nexample = '''\ne\n'''\n")}}, want: []string{"functions"}, wantErr: `<nil>`},
		{name: "when ParsePolicies with a policy that is not TOML then returns an error naming its file", files: []PolicyFile{{Name: "functions", Content: []byte("text = 'unclosed\n")}}, want: nil, wantErr: `.shampoo/policies/functions.toml is not TOML in the shape of a policy, with its review a boolean: `},
		{name: "when ParsePolicies with a review that is a string then returns an error naming its file", files: []PolicyFile{{Name: "tests", Content: []byte("review = \"true\"\n")}}, want: nil, wantErr: `.shampoo/policies/tests.toml is not TOML in the shape of a policy, with its review a boolean: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePolicies(tt.files)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
