package change

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

type View struct {
	Show     string
	In       *string
	Occasion Occasion
}

type Views []View

//sumtype:decl
type Occasion interface {
	occasion()
}

type Whenever struct{}

type Touching struct {
	Paths []Glob
}

type Reaching struct {
	Lines Tally
}

type Conditioned struct {
	Condition string
}

func (Whenever) occasion()    {}
func (Touching) occasion()    {}
func (Reaching) occasion()    {}
func (Conditioned) occasion() {}

type Showing string

func ParseViews(settings SettingsFile) (Views, error) {
	var fields struct {
		HumanReview struct {
			Views []map[string]any `toml:"views"`
		} `toml:"human-review"`
	}
	if err := settings.decode("state-machine", &fields); err != nil {
		return nil, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [[state-machine.human-review.views]] an array of tables: %w", err)
	}
	views := make(Views, 0, len(fields.HumanReview.Views))
	for i, given := range fields.HumanReview.Views {
		view, err := parseView(given, fmt.Sprintf("the view %d of [[state-machine.human-review.views]] of .shampoo/settings.toml", i+1))
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

func parseView(given map[string]any, at string) (View, error) {
	show, text := given["show"].(string)
	if !text || !slices.Contains([]string{"overview", "diagram", "screenshot", "diff"}, show) {
		return View{}, fmt.Errorf("%s shows %#v, which is none of overview, diagram, screenshot and diff", at, given["show"])
	}
	view := View{Show: show, Occasion: Whenever{}}
	occasions := 0
	for _, key := range slices.Sorted(maps.Keys(given)) {
		value := given[key]
		switch key {
		case "show":
			continue
		case "in":
			in, text := value.(string)
			if !text {
				return View{}, fmt.Errorf("%s has the in %#v, which is not a string", at, value)
			}
			view.In = &in
			continue
		case "paths":
			globs, list := value.([]any)
			if !list {
				return View{}, fmt.Errorf("%s has the paths %#v, which is not a list", at, value)
			}
			touching := Touching{Paths: make([]Glob, 0, len(globs))}
			for _, glob := range globs {
				text, _ := glob.(string)
				pattern, valid := parseGlob(text)
				if !valid {
					return View{}, fmt.Errorf("%s has the path %#v, which is not a string, or is empty or holds one of [, ], ! and +", at, glob)
				}
				touching.Paths = append(touching.Paths, Glob{Text: text, Pattern: pattern})
			}
			view.Occasion = touching
		case "changed-lines":
			lines, whole := value.(int64)
			if !whole || lines < 0 {
				return View{}, fmt.Errorf("%s has the changed-lines %#v, which is not a whole number of zero or more", at, value)
			}
			view.Occasion = Reaching{Lines: Tally(lines)}
		case "when":
			condition, text := value.(string)
			if !text {
				return View{}, fmt.Errorf("%s has the when %#v, which is not a string", at, value)
			}
			view.Occasion = Conditioned{Condition: condition}
		default:
			return View{}, fmt.Errorf("%s has the key %q, which is none of show, in, paths, changed-lines and when", at, key)
		}
		occasions++
	}
	if occasions > 1 {
		return View{}, fmt.Errorf("%s has more than one of paths, changed-lines and when", at)
	}
	return view, nil
}

func (v Views) Showing(changed func() (string, error), numstat func() (string, error)) (Showing, error) {
	files, lines := sync.OnceValues(changed), sync.OnceValues(numstat)
	var shown, judged []string
	for _, view := range v {
		label := view.Show
		if view.In != nil {
			label += " in " + *view.In
		}
		switch o := view.Occasion.(type) {
		case Whenever:
			shown = append(shown, "- "+label)
		case Touching:
			diff, err := files()
			if err != nil {
				return "", fmt.Errorf("cannot read what changed since the branch was created: %w", err)
			}
			if slices.ContainsFunc(strings.FieldsFunc(diff, func(r rune) bool { return r == 0 }), func(path string) bool {
				return slices.ContainsFunc(o.Paths, func(glob Glob) bool { return glob.Pattern.MatchString(path) })
			}) {
				shown = append(shown, "- "+label)
			}
		case Reaching:
			counted, err := lines()
			if err != nil {
				return "", fmt.Errorf("cannot read the lines changed since the branch was created: %w", err)
			}
			changedLines, err := ParseChangedLines(counted)
			if err != nil {
				return "", fmt.Errorf("git gave no lines changed since the branch was created: %w", err)
			}
			if changedLines.Added+changedLines.Deleted >= o.Lines {
				shown = append(shown, "- "+label)
			}
		case Conditioned:
			judged = append(judged, "- "+label+", when "+o.Condition)
		}
	}
	var showing strings.Builder
	for _, list := range []struct {
		lead  string
		views []string
	}{{lead: "Show the change to the human in each of these views:", views: shown}, {lead: "Judge from the change whether each of these views applies, and show the change in each that does:", views: judged}} {
		if len(list.views) > 0 {
			showing.WriteString("\n\n" + list.lead + "\n" + strings.Join(list.views, "\n"))
		}
	}
	return Showing(showing.String()), nil
}
