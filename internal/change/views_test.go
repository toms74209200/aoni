//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"testing/quick"

	"github.com/BurntSushi/toml"
)

func TestParseViews(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     Views
		wantErr  string
	}{
		{name: "when ParseViews with no settings then returns no view", settings: "", want: Views{}, wantErr: `<nil>`},
		{name: "when ParseViews with a human-review table without views then returns no view", settings: "[state-machine.human-review]\nguide = \"Open difit\"\n", want: Views{}, wantErr: `<nil>`},
		{name: "when ParseViews with a view of show alone then returns it always applying", settings: "[[state-machine.human-review.views]]\nshow = \"overview\"\n", want: Views{{Show: "overview", Occasion: Whenever{}}}, wantErr: `<nil>`},
		{name: "when ParseViews with a view with in then returns it labelled with where it is shown", settings: "[[state-machine.human-review.views]]\nshow = \"diff\"\nin = \"difit\"\n", want: Views{{Show: "diff", In: new("difit"), Occasion: Whenever{}}}, wantErr: `<nil>`},
		{name: "when ParseViews with a view with paths then returns it touching their patterns", settings: "state-machine.human-review.views = [{ show = \"screenshot\", paths = [\"web/**\", \"*.html\"] }]\n", want: Views{{Show: "screenshot", Occasion: Touching{Paths: []Glob{{Text: "web/**", Pattern: regexp.MustCompile(`^web/.*$`)}, {Text: "*.html", Pattern: regexp.MustCompile(`^[^/]*\.html$`)}}}}}, wantErr: `<nil>`},
		{name: "when ParseViews with a view with changed-lines then returns it reaching them", settings: "state-machine.human-review.views = [{ show = \"diagram\", changed-lines = 20 }]\n", want: Views{{Show: "diagram", Occasion: Reaching{Lines: 20}}}, wantErr: `<nil>`},
		{name: "when ParseViews with a view with when then returns it with its condition", settings: "state-machine.human-review.views = [{ show = \"diagram\", in = \"HTML\", when = \"the flow changes\" }]\n", want: Views{{Show: "diagram", In: new("HTML"), Occasion: Conditioned{Condition: "the flow changes"}}}, wantErr: `<nil>`},
		{name: "when ParseViews with settings that are not TOML then returns an error", settings: "[state-machine.human-review\n", wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [[state-machine.human-review.views]] an array of tables`},
		{name: "when ParseViews with views that are a string then returns an error", settings: "state-machine.human-review.views = \"diff\"\n", wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [[state-machine.human-review.views]] an array of tables`},
		{name: "when ParseViews with a view without show then returns an error", settings: "state-machine.human-review.views = [{ in = \"difit\" }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml shows <nil>, which is none of overview, diagram, screenshot and diff`},
		{name: "when ParseViews with a show other than the four then returns an error", settings: "state-machine.human-review.views = [{ show = \"diff\" }, { show = \"video\" }]\n", wantErr: `the view 2 of [[state-machine.human-review.views]] of .shampoo/settings.toml shows "video", which is none of overview, diagram, screenshot and diff`},
		{name: "when ParseViews with an in that is not a string then returns an error", settings: "state-machine.human-review.views = [{ show = \"diff\", in = 1 }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has the in 1, which is not a string`},
		{name: "when ParseViews with paths that are not a list then returns an error", settings: "state-machine.human-review.views = [{ show = \"diff\", paths = \"web/**\" }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has the paths "web/**", which is not a list`},
		{name: "when ParseViews with a path that is not a string then returns an error", settings: "state-machine.human-review.views = [{ show = \"diff\", paths = [1] }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has the path 1, which is not a string, or is empty or holds one of [, ], ! and +`},
		{name: "when ParseViews with a path holding a bracket then returns an error", settings: "state-machine.human-review.views = [{ show = \"diff\", paths = [\"web/[a]\"] }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has the path "web/[a]", which is not a string, or is empty or holds one of [, ], ! and +`},
		{name: "when ParseViews with changed-lines that are a string then returns an error", settings: "state-machine.human-review.views = [{ show = \"diff\", changed-lines = \"20\" }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has the changed-lines "20", which is not a whole number of zero or more`},
		{name: "when ParseViews with negative changed-lines then returns an error", settings: "state-machine.human-review.views = [{ show = \"diff\", changed-lines = -1 }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has the changed-lines -1, which is not a whole number of zero or more`},
		{name: "when ParseViews with a when that is not a string then returns an error", settings: "state-machine.human-review.views = [{ show = \"diff\", when = true }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has the when true, which is not a string`},
		{name: "when ParseViews with a key a view does not name then returns an error", settings: "state-machine.human-review.views = [{ show = \"diff\", tool = \"difit\" }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has the key "tool", which is none of show, in, paths, changed-lines and when`},
		{name: "when ParseViews with paths and when then returns an error", settings: "state-machine.human-review.views = [{ show = \"diagram\", paths = [\"web/**\"], when = \"the flow changes\" }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has more than one of paths, changed-lines and when`},
		{name: "when ParseViews with changed-lines and when then returns an error", settings: "state-machine.human-review.views = [{ show = \"diagram\", changed-lines = 20, when = \"the flow changes\" }]\n", wantErr: `the view 1 of [[state-machine.human-review.views]] of .shampoo/settings.toml has more than one of paths, changed-lines and when`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}

			got, err := ParseViews(settings)

			if err == nil && !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseViewsProperties(t *testing.T) {
	tests := []struct {
		name     string
		view     func(string) map[string]any
		property func(Views, string) bool
	}{
		{name: "when ParseViews with any in then returns it as written", view: func(in string) map[string]any { return map[string]any{"show": "diff", "in": in} }, property: func(views Views, in string) bool {
			return len(views) == 1 && views[0].In != nil && *views[0].In == in
		}},
		{name: "when ParseViews with any when then returns it as the condition as written", view: func(when string) map[string]any { return map[string]any{"show": "diagram", "when": when} }, property: func(views Views, when string) bool {
			return len(views) == 1 && views[0].Occasion == Conditioned{Condition: when}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(arbitrary string) bool {
				settings, err := toml.Marshal(map[string]any{"state-machine": map[string]any{"human-review": map[string]any{"views": []map[string]any{tt.view(arbitrary)}}}})
				keys := map[settingsKey]toml.Primitive{}
				meta, decodeErr := toml.Decode(string(settings), &keys)

				views, parseErr := ParseViews(settingsTables{meta: meta, keys: keys})

				return err == nil && decodeErr == nil && parseErr == nil && tt.property(views, arbitrary)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestViewsShowing(t *testing.T) {
	tests := []struct {
		name    string
		views   Views
		changed string
		numstat string
		want    Showing
	}{
		{name: "when Showing with no views then returns nothing", views: Views{}, want: ""},
		{name: "when Showing with views that always apply then returns them in order under the line to show them", views: Views{{Show: "overview", Occasion: Whenever{}}, {Show: "diff", In: new("difit"), Occasion: Whenever{}}}, want: "\n\nShow the change to the human in each of these views:\n- overview\n- diff in difit"},
		{name: "when Showing with views with when then returns them in order under the line to judge them", views: Views{{Show: "diagram", Occasion: Conditioned{Condition: "the flow changes"}}, {Show: "screenshot", In: new("HTML"), Occasion: Conditioned{Condition: "a page changes"}}}, want: "\n\nJudge from the change whether each of these views applies, and show the change in each that does:\n- diagram, when the flow changes\n- screenshot in HTML, when a page changes"},
		{name: "when Showing with paths covering a changed file then returns the view", views: Views{{Show: "screenshot", In: new("HTML"), Occasion: Touching{Paths: []Glob{{Text: "web/**", Pattern: regexp.MustCompile(`^web/.*$`)}}}}}, changed: "greeting.txt\x00web/pages/index.html\x00", want: "\n\nShow the change to the human in each of these views:\n- screenshot in HTML"},
		{name: "when Showing with paths covering no changed file then returns nothing", views: Views{{Show: "screenshot", In: new("HTML"), Occasion: Touching{Paths: []Glob{{Text: "web/*", Pattern: regexp.MustCompile(`^web/[^/]*$`)}}}}}, changed: "greeting.txt\x00web/pages/index.html\x00", want: ""},
		{name: "when Showing with changed-lines the change reaches then returns the view", views: Views{{Show: "diagram", Occasion: Reaching{Lines: 20}}}, numstat: "15\t3\tgreeting.txt\n2\t0\tfarewell.txt\n-\t-\timage.png\n", want: "\n\nShow the change to the human in each of these views:\n- diagram"},
		{name: "when Showing with changed-lines the change falls short of then returns nothing", views: Views{{Show: "diagram", Occasion: Reaching{Lines: 20}}}, numstat: "15\t3\tgreeting.txt\n1\t0\tfarewell.txt\n", want: ""},
		{name: "when Showing with views of every occasion then returns those shown before those to judge", views: Views{{Show: "diagram", Occasion: Conditioned{Condition: "the flow changes"}}, {Show: "screenshot", Occasion: Touching{Paths: []Glob{{Text: "web/**", Pattern: regexp.MustCompile(`^web/.*$`)}}}}, {Show: "diff", In: new("difit"), Occasion: Whenever{}}}, changed: "web/index.html\x00", want: "\n\nShow the change to the human in each of these views:\n- screenshot\n- diff in difit\n\nJudge from the change whether each of these views applies, and show the change in each that does:\n- diagram, when the flow changes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.views.Showing(func() (string, error) { return tt.changed, nil }, func() (string, error) { return tt.numstat, nil })

			if got != tt.want || err != nil {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestViewsShowingErrors(t *testing.T) {
	tests := []struct {
		name       string
		views      Views
		changed    error
		numstat    string
		numstatErr error
		want       Showing
		wantErr    string
	}{
		{name: "when Showing with paths and no diff git gives then returns an error", views: Views{{Show: "screenshot", Occasion: Touching{Paths: []Glob{{Text: "web/**", Pattern: regexp.MustCompile(`^web/.*$`)}}}}}, changed: errors.New("not a git repository"), want: "", wantErr: "cannot read what changed since the branch was created: not a git repository"},
		{name: "when Showing with changed-lines and no numstat git gives then returns an error", views: Views{{Show: "diagram", Occasion: Reaching{Lines: 20}}}, numstatErr: errors.New("not a git repository"), want: "", wantErr: "cannot read the lines changed since the branch was created: not a git repository"},
		{name: "when Showing with changed-lines and numstat with no path then returns an error", views: Views{{Show: "diagram", Occasion: Reaching{Lines: 20}}}, numstat: "15\t3\n", want: "", wantErr: "git gave no lines changed since the branch was created: the line \"15\\t3\\n\" of git diff --numstat has no path"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.views.Showing(func() (string, error) { return tt.numstat, tt.changed }, func() (string, error) { return tt.numstat, tt.numstatErr })

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
