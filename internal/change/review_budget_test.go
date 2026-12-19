//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/BurntSushi/toml"
)

func TestParseReviewBudget(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     ReviewBudget
		wantErr  string
	}{
		{name: "when ParseReviewBudget with no settings then returns 5 reviews and 2 charges", settings: "", want: ReviewBudget{Reviews: 5, Charges: 2}, wantErr: `<nil>`},
		{name: "when ParseReviewBudget with a review table without the keys then returns 5 reviews and 2 charges", settings: "[state-machine.review]\n", want: ReviewBudget{Reviews: 5, Charges: 2}, wantErr: `<nil>`},
		{name: "when ParseReviewBudget with the keys beside other keys then returns them ignoring the others", settings: "[orchestrator]\nmerge = 1\n\n[state-machine.review]\nmax-reviews = 3\nmax-failed-attempts = 1\nrequirements = 1\n", want: ReviewBudget{Reviews: 3, Charges: 1}, wantErr: `<nil>`},
		{name: "when ParseReviewBudget with inline keys then returns them", settings: "state-machine = { review = { max-reviews = 1, max-failed-attempts = 0 } }\n", want: ReviewBudget{Reviews: 1, Charges: 0}, wantErr: `<nil>`},
		{name: "when ParseReviewBudget with settings that are not TOML then returns an error", settings: "[state-machine.review\n", wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review] a table`},
		{name: "when ParseReviewBudget with a review that is an integer then returns an error", settings: "state-machine.review = 3\n", wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review] a table`},
		{name: "when ParseReviewBudget with a max-reviews that is a float then returns an error", settings: "state-machine.review.max-reviews = 1.5\n", wantErr: `[state-machine.review] max-reviews of .shampoo/settings.toml is not an integer`},
		{name: "when ParseReviewBudget with a max-reviews of zero then returns an error naming it", settings: "state-machine.review.max-reviews = 0\n", wantErr: `[state-machine.review] max-reviews 0 of .shampoo/settings.toml is less than one`},
		{name: "when ParseReviewBudget with a max-failed-attempts that is a string then returns an error", settings: "state-machine.review.max-failed-attempts = \"2\"\n", wantErr: `[state-machine.review] max-failed-attempts of .shampoo/settings.toml is not an integer`},
		{name: "when ParseReviewBudget with a max-failed-attempts that is a float then returns an error", settings: "state-machine.review.max-failed-attempts = 1.5\n", wantErr: `[state-machine.review] max-failed-attempts of .shampoo/settings.toml is not an integer`},
		{name: "when ParseReviewBudget with a negative max-failed-attempts then returns an error naming it", settings: "state-machine.review.max-failed-attempts = -1\n", wantErr: `[state-machine.review] max-failed-attempts -1 of .shampoo/settings.toml is negative`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got, err := ParseReviewBudget(settings)

			if got != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseMusts(t *testing.T) {
	tests := []struct {
		name   string
		review Review
		want   Musts
	}{
		{name: "when ParseMusts with no findings then returns no must", review: Review{Findings: []Finding{}}, want: NoMust{}},
		{name: "when ParseMusts with task, imo and nit findings then returns no must", review: Review{Findings: []Finding{Task{Title: "t", Cases: []Word{"c"}}, Imo{Alternative: "a", Tradeoff: "t"}, Nit{Fix: "f"}}}, want: NoMust{}},
		{name: "when ParseMusts with one must finding then returns it alone", review: Review{Findings: []Finding{Nit{Fix: "f"}, Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, want: MustFindings{First: Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}, Rest: []Must{}}},
		{name: "when ParseMusts with must findings then returns the first and the rest in order", review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}, Nit{Fix: "f"}, Must{Policy: "q", Repeats: RepeatsNothing{}}, Must{Policy: "r", Repeats: RepeatsNothing{}}}}, want: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}, Rest: []Must{{Policy: "q", Repeats: RepeatsNothing{}}, {Policy: "r", Repeats: RepeatsNothing{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseMusts(tt.review)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestConverge(t *testing.T) {
	musts := func(policies ...string) Review {
		findings := []Finding{}
		for _, policy := range policies {
			findings = append(findings, Must{Policy: Word(policy), Repeats: RepeatsNothing{}})
		}
		return Review{Findings: findings}
	}
	tests := []struct {
		name    string
		earlier []Review
		musts   MustFindings
		budget  ReviewBudget
		want    Convergence
	}{
		{name: "when Converge with the first review counted then returns Converging", earlier: []Review{}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 5, Charges: 0}, want: Converging{}},
		{name: "when Converge with fewer must findings than the review before then returns Converging", earlier: []Review{musts("p", "q")}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 5, Charges: 0}, want: Converging{}},
		{name: "when Converge with as many must findings as the review before beyond the charges then returns Diverged", earlier: []Review{musts("p")}, musts: MustFindings{First: Must{Policy: "q", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 5, Charges: 0}, want: Diverged{Policies: []string{"q"}}},
		{name: "when Converge with more must findings than the review before beyond the charges then returns Diverged", earlier: []Review{musts("p")}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}, Rest: []Must{{Policy: "q", Repeats: RepeatsNothing{}}}}, budget: ReviewBudget{Reviews: 5, Charges: 0}, want: Diverged{Policies: []string{"p", "q"}}},
		{name: "when Converge with a charged review within the charges then returns Converging", earlier: []Review{musts("p"), musts("p")}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 5, Charges: 2}, want: Converging{}},
		{name: "when Converge with a charged review beyond the charges then returns Diverged", earlier: []Review{musts("p"), musts("p"), musts("p")}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 5, Charges: 2}, want: Diverged{Policies: []string{"p"}}},
		{name: "when Converge with charges beyond the budget but this review uncharged then returns Converging", earlier: []Review{musts("p"), musts("p"), musts("p", "q")}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 5, Charges: 0}, want: Converging{}},
		{name: "when Converge with a must finding after a review of no must finding beyond the charges then returns Diverged", earlier: []Review{musts()}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 5, Charges: 0}, want: Diverged{Policies: []string{"p"}}},
		{name: "when Converge with a review of no must finding after another counted as a charge beyond the charges then returns Diverged", earlier: []Review{musts(), musts()}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 5, Charges: 1}, want: Diverged{Policies: []string{"p"}}},
		{name: "when Converge with the reviews beyond max-reviews then returns Diverged", earlier: []Review{musts("p", "q", "r"), musts("p", "q")}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 2, Charges: 2}, want: Diverged{Policies: []string{"p"}}},
		{name: "when Converge with the reviews at max-reviews then returns Converging", earlier: []Review{musts("p", "q")}, musts: MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, budget: ReviewBudget{Reviews: 2, Charges: 2}, want: Converging{}},
		{name: "when Converge with policies repeated beyond the budget then returns Diverged naming each once in the order of the findings", earlier: []Review{musts("p")}, musts: MustFindings{First: Must{Policy: "q", Repeats: RepeatsNothing{}}, Rest: []Must{{Policy: "p", Repeats: RepeatsNothing{}}, {Policy: "q", Repeats: RepeatsNothing{}}}}, budget: ReviewBudget{Reviews: 5, Charges: 0}, want: Diverged{Policies: []string{"q", "p"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Converge(tt.earlier, tt.musts, tt.budget)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestConvergeProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Converge with as many reviews as max-reviews each with fewer must findings then returns Converging", property: func(reviews uint8, charges uint8) bool {
			earlier := []Review{}
			for i := int(reviews); i > 0; i-- {
				findings := []Finding{}
				for range i + 1 {
					findings = append(findings, Must{Policy: "p", Repeats: RepeatsNothing{}})
				}
				earlier = append(earlier, Review{Findings: findings})
			}
			got := Converge(earlier, MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, ReviewBudget{Reviews: int(reviews) + 1, Charges: int(charges)})
			return got == Converging{}
		}},
		{name: "when Converge with more reviews than max-reviews then returns Diverged with the policy", property: func(reviews uint8, over uint8, charges uint8) bool {
			earlier := make([]Review, int(reviews)+int(over)+1)
			for i := range earlier {
				earlier[i] = Review{Findings: []Finding{}}
			}
			got := Converge(earlier, MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, ReviewBudget{Reviews: int(reviews) + 1, Charges: int(charges)})
			return reflect.DeepEqual(got, Diverged{Policies: []string{"p"}})
		}},
		{name: "when Converge with every review of one must finding beyond the charges then returns Diverged", property: func(charges uint8) bool {
			earlier := make([]Review, int(charges)+1)
			for i := range earlier {
				earlier[i] = Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}}}
			}
			got := Converge(earlier, MustFindings{First: Must{Policy: "p", Repeats: RepeatsNothing{}}}, ReviewBudget{Reviews: int(charges) + 2, Charges: int(charges)})
			return reflect.DeepEqual(got, Diverged{Policies: []string{"p"}})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
