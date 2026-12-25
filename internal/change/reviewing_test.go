//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestParseReviewing(t *testing.T) {
	tests := []struct {
		name        string
		review      AgentReview
		branch      string
		created     Known
		root        func() (string, error)
		policies    []PolicyFile
		policiesErr error
		settled     func() (SettingsFile, error)
		treeOf      func(Hash) (string, error)
		headTree    func() (string, error)
		want        Reviewing
		wantErr     string
	}{
		{name: "when ParseReviewing with a later round then returns the policies for review, the requirements and the change since the latest review", review: AgentReview{Latest: ReviewRecord{Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}}, branch: "add-greeting", created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, policies: []PolicyFile{{Name: "tests", Content: []byte("review = true\ntext = 't'")}, {Name: "naming", Content: []byte("text = 'n'")}}, settled: func() (SettingsFile, error) {
			keys := map[settingsKey]toml.Primitive{}
			meta, err := toml.Decode("[state-machine.review.requirements]\nmodel = \"m\"", &keys)
			return settingsTables{meta: meta, keys: keys}, err
		}, treeOf: func(start Hash) (string, error) { return strings.Repeat(string(start), 40), nil }, headTree: func() (string, error) { return strings.Repeat("b", 40), nil }, want: Reviewing{Review: AgentReview{Latest: ReviewRecord{Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}}, Branch: "add-greeting", Policies: []string{"tests"}, Requirements: map[string]any{"model": "m"}, InUse: InUse{severities: []Severity{{Severity: "must", Fields: []string{"policy", "at", "evidence", "fix"}, meaning: "the change breaks a policy. `at` lists where in the change: lines of a file, {\"file\": \"<path>\", \"line\": <n>} (with \"side\": \"old\" for a removed line), or commits, {\"commit\": \"<sha>\"} (with \"body-line\": <n> for a line of its body). What lies outside the change is not a must finding, unless the change causes it: then `caused_by` lists the locations in the change that cause it, like those of `at`"}, {Severity: "task", Fields: []string{"title", "cases"}, meaning: "a case outside what makes the task done"}, {Severity: "imo", Fields: []string{"alternative", "tradeoff"}, meaning: "another design"}, {Severity: "nit", Fields: []string{"fix"}, meaning: "wording or layout"}}}, Change: Span{From: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", To: Tree(strings.Repeat("b", 40))}}, wantErr: `<nil>`},
		{name: "when ParseReviewing with no root then returns an error", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "", errors.New("no repository") }, wantErr: `cannot find the root of the repository: no repository`},
		{name: "when ParseReviewing with unreadable policies then returns an error", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, policiesErr: errors.New("denied"), wantErr: `cannot read the policies: denied`},
		{name: "when ParseReviewing with a policy that is not TOML then returns an error naming it", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, policies: []PolicyFile{{Name: "tests", Content: []byte("review = ")}}, wantErr: `.shampoo/policies/tests.toml is not TOML`},
		{name: "when ParseReviewing with unreadable settings then returns an error", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, settled: func() (SettingsFile, error) { return nil, errors.New("cannot read .shampoo/settings.toml: denied") }, wantErr: `cannot read .shampoo/settings.toml: denied`},
		{name: "when ParseReviewing with requirements that are not a table then returns an error", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, settled: func() (SettingsFile, error) {
			keys := map[settingsKey]toml.Primitive{}
			meta, err := toml.Decode("[state-machine.review]\nrequirements = 1", &keys)
			return settingsTables{meta: meta, keys: keys}, err
		}, wantErr: `[state-machine.review] requirements of .shampoo/settings.toml is not a table`},
		{name: "when ParseReviewing with severities in use without must then returns an error", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, settled: func() (SettingsFile, error) {
			keys := map[settingsKey]toml.Primitive{}
			meta, err := toml.Decode("[state-machine.review]\nseverities = [\"nit\"]", &keys)
			return settingsTables{meta: meta, keys: keys}, err
		}, wantErr: `[state-machine.review] severities of .shampoo/settings.toml does not hold must`},
		{name: "when ParseReviewing with no tree of the creation then returns an error", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, settled: func() (SettingsFile, error) { return settingsTables{}, nil }, treeOf: func(Hash) (string, error) { return "", errors.New("bad object") }, wantErr: `cannot read the tree of the commit the branch was created from: bad object`},
		{name: "when ParseReviewing with a tree of the creation that is no object id then returns an error", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, settled: func() (SettingsFile, error) { return settingsTables{}, nil }, treeOf: func(Hash) (string, error) { return "t", nil }, wantErr: `git gave no tree of the commit the branch was created from: "t" is not a hex object id`},
		{name: "when ParseReviewing with no tree of the head then returns an error", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, settled: func() (SettingsFile, error) { return settingsTables{}, nil }, treeOf: func(start Hash) (string, error) { return strings.Repeat(string(start), 40), nil }, headTree: func() (string, error) { return "", errors.New("no HEAD") }, wantErr: `cannot read the tree of the branch head: no HEAD`},
		{name: "when ParseReviewing with a tree of the head that is no object id then returns an error", review: AgentReview{Latest: FirstRound{}}, created: Known{Start: "a"}, root: func() (string, error) { return "/repo", nil }, settled: func() (SettingsFile, error) { return settingsTables{}, nil }, treeOf: func(start Hash) (string, error) { return strings.Repeat(string(start), 40), nil }, headTree: func() (string, error) { return "t", nil }, wantErr: `git gave no tree of the branch head: "t" is not a hex object id`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReviewing(tt.review, tt.branch, tt.created, tt.root, func(string) ([]PolicyFile, error) { return tt.policies, tt.policiesErr }, tt.settled, tt.treeOf, tt.headTree)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestReviewingMarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		reviewing Reviewing
		want      map[string]bool
		wantErr   string
	}{
		{name: "when MarshalJSON with the first round then returns the review action with a prompt naming the branch, the policies, the change, the severities and aoni review", reviewing: Reviewing{Review: AgentReview{Latest: FirstRound{}}, Branch: "add-greeting", Policies: []string{"functions", "tests"}, InUse: InUse{severities: []Severity{{Severity: "must", Fields: []string{"policy", "at", "evidence", "fix"}, meaning: "the change breaks a policy. `at` lists where in the change: lines of a file, {\"file\": \"<path>\", \"line\": <n>} (with \"side\": \"old\" for a removed line), or commits, {\"commit\": \"<sha>\"} (with \"body-line\": <n> for a line of its body). What lies outside the change is not a must finding, unless the change causes it: then `caused_by` lists the locations in the change that cause it, like those of `at`"}, {Severity: "task", Fields: []string{"title", "cases"}, meaning: "a case outside what makes the task done"}, {Severity: "imo", Fields: []string{"alternative", "tradeoff"}, meaning: "another design"}, {Severity: "nit", Fields: []string{"fix"}, meaning: "wording or layout"}}}, Change: Span{From: "f", To: "t"}}, want: map[string]bool{`{"state":"AgentReview","action":"review","findings":[],"branch":"add-greeting","policies":["functions","tests"],"severities":[{"severity":"must","fields":["policy","at","evidence","fix"]},{"severity":"task","fields":["title","cases"]},{"severity":"imo","fields":["alternative","tradeoff"]},{"severity":"nit","fields":["fix"]}],"change":{"from":"f","to":"t"},"prompt":"Review the change on branch add-greeting against the policies functions, tests.\n\nBefore you look at the change, run ` + "`aoni policies`" + `, which prints the policies of .shampoo/policies/, and read each of these in full.\n\nThe change to review is ` + "`git diff f t`" + `.\n\nGive each`: true, `- imo (alternative, tradeoff): another design\n`: true, "| aoni review`": true, "repeats": false, "requirements": false, "latest review": false}, wantErr: `<nil>`},
		{name: "when MarshalJSON with must and nit in use then returns only them in the severities and the prompt", reviewing: Reviewing{Review: AgentReview{Latest: FirstRound{}}, Branch: "add-greeting", Policies: []string{"functions"}, InUse: InUse{severities: []Severity{{Severity: "must", Fields: []string{"policy", "at", "evidence", "fix"}, meaning: "the change breaks a policy. `at` lists where in the change: lines of a file, {\"file\": \"<path>\", \"line\": <n>} (with \"side\": \"old\" for a removed line), or commits, {\"commit\": \"<sha>\"} (with \"body-line\": <n> for a line of its body). What lies outside the change is not a must finding, unless the change causes it: then `caused_by` lists the locations in the change that cause it, like those of `at`"}, {Severity: "nit", Fields: []string{"fix"}, meaning: "wording or layout"}}}, Change: Span{From: "f", To: "t"}}, want: map[string]bool{`"severities":[{"severity":"must","fields":["policy","at","evidence","fix"]},{"severity":"nit","fields":["fix"]}]`: true, "- must (policy, at, evidence, fix): ": true, `- nit (fix): wording or layout\n`: true, "title, cases": false, "alternative, tradeoff": false}, wantErr: `<nil>`},
		{name: "when MarshalJSON with a later round and policies for review then returns the instruction to read them with aoni policies in the prompt", reviewing: Reviewing{Review: AgentReview{Latest: ReviewRecord{Saw: Unkept{}}}, Branch: "b", Policies: []string{"functions", "tests"}, Change: Span{From: "f", To: "t"}}, want: map[string]bool{"run `aoni policies`, which prints the policies of .shampoo/policies/, and read each of these in full.": true, `It is the change since the latest review`: true}, wantErr: `<nil>`},
		{name: "when MarshalJSON with no policy for review then returns a prompt that says so with no policy to read", reviewing: Reviewing{Review: AgentReview{Latest: FirstRound{}}, Branch: "b", Policies: []string{}, Change: Span{From: "f", To: "t"}}, want: map[string]bool{`Review the change on branch b. No policy is marked for review.\n\nThe change to review is `: true, "aoni policies": false}, wantErr: `<nil>`},
		{name: "when MarshalJSON with a later round then returns the findings of the latest review in the prompt with the instruction on repeats", reviewing: Reviewing{Review: AgentReview{Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}, Nit{Fix: "n"}}}, Saw: Unkept{}, closed: []Resolution{{ID: 2, Settlement: Accepted{}}}}}, Branch: "b", Policies: []string{}, Requirements: map[string]any{"model": "m"}, Change: Span{From: "f", To: "t"}}, want: map[string]bool{`"findings":[{"at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","id":1,"policy":"p","severity":"must"},{"fix":"n","id":2,"resolution":"accepted","severity":"nit"}]`: true, `"requirements":{"model":"m"}`: true, `It is the change since the latest review`: true, `with \"repeats\": \u003cits id\u003e`: true, `The latest review's findings: [{\"at\":[{\"commit\":\"abcdef0\"}],\"evidence\":\"e\",\"fix\":\"f\",\"id\":1,\"policy\":\"p\",\"severity\":\"must\"},{\"fix\":\"n\",\"id\":2,\"resolution\":\"accepted\",\"severity\":\"nit\"}]`: true}, wantErr: `<nil>`},
		{name: "when MarshalJSON with a later round and a must finding kept after a dispute then returns it kept in the prompt with the instruction not to dispute it again", reviewing: Reviewing{Review: AgentReview{Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsDisputed(1)}}}, Saw: Unkept{}, disputes: []disputed{{id: 1, dispute: KeptAfterDispute{}}}}}, Branch: "b", Policies: []string{}, Change: Span{From: "f", To: "t"}}, want: map[string]bool{`"findings":[{"at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","id":1,"kept":true,"policy":"p","repeats":1,"severity":"must"}]`: true, `The latest review's findings: [{\"at\":[{\"commit\":\"abcdef0\"}],\"evidence\":\"e\",\"fix\":\"f\",\"id\":1,\"kept\":true`: true, `A must finding with \"kept\": true was kept after its dispute already: the agent does not dispute it again, so record it again with \"repeats\": \u003cits id\u003e while it is left unfixed.`: true}, wantErr: `<nil>`},
		{name: "when MarshalJSON with a later round and a disputed must finding then returns its dispute in the prompt with the instruction to keep or withdraw it", reviewing: Reviewing{Review: AgentReview{Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, disputes: []disputed{{id: 1, dispute: Dispute{Reason: "greet parses the name"}}}}}, Branch: "b", Policies: []string{}, Change: Span{From: "f", To: "t"}}, want: map[string]bool{`"findings":[{"at":[{"commit":"abcdef0"}],"dispute":"greet parses the name","evidence":"e","fix":"f","id":1,"policy":"p","severity":"must"}]`: true, `The latest review's findings: [{\"at\":[{\"commit\":\"abcdef0\"}],\"dispute\":\"greet parses the name\"`: true, `A must finding with a \"dispute\" was disputed by the agent that did the work: read its reason against the policy, then keep the finding by recording it again with \"repeats\": \u003cits id\u003e, or withdraw it by leaving it out.`: true}, wantErr: `<nil>`},
		{name: "when MarshalJSON with a finding of the latest review that cannot be listed then returns an error", reviewing: Reviewing{Review: AgentReview{Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{At: []Place{FileLine{File: "g.go", Line: 1}}, Repeats: RepeatsNothing{}}}}, Saw: Unkept{}}}}, want: map[string]bool{"{": false}, wantErr: `the findings of the latest review cannot be listed: json: error calling MarshalJSON for type *change.Listed: the finding 1 cannot be listed: json: error calling MarshalJSON for type *change.FileLine: the line 1 of "g.go" is on no side`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.reviewing.MarshalJSON()

			for fragment, contained := range tt.want {
				if strings.Contains(string(got), fragment) != contained {
					t.Errorf("got %s, want it to contain %q: %v", got, fragment, contained)
				}
			}
			if !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, want %s", err, tt.wantErr)
			}
		})
	}
}
