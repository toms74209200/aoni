package change

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

type Review struct {
	Findings []Finding
}

type field func(path string, value json.RawMessage) error

func (r Review) MarshalJSON() ([]byte, error) {
	findings := make([]any, 0, len(r.Findings))
	for _, finding := range r.Findings {
		switch f := finding.(type) {
		case Must:
			findings = append(findings, struct {
				Severity string `json:"severity"`
				Must
			}{Severity: "must", Must: f})
		case Task:
			findings = append(findings, struct {
				Severity string `json:"severity"`
				Task
			}{Severity: "task", Task: f})
		case Imo:
			findings = append(findings, struct {
				Severity string `json:"severity"`
				Imo
			}{Severity: "imo", Imo: f})
		case Nit:
			findings = append(findings, struct {
				Severity string `json:"severity"`
				Nit
			}{Severity: "nit", Nit: f})
		default:
			return nil, fmt.Errorf("the finding %v has no severity", finding)
		}
	}
	return json.Marshal(struct {
		Findings []any `json:"findings"`
	}{Findings: findings})
}

func ParseReview(input []byte, latest Latest) (Gathering, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return Gathering{}, fmt.Errorf("the review is not one JSON object: %w", err)
	}
	if fields == nil {
		return Gathering{}, fmt.Errorf("the review is not one JSON object: %s", input)
	}
	var gathering Gathering
	if err := parseObject("the review", "", "the review", fields, reviewFields(&gathering, latest)); err != nil {
		return Gathering{}, err
	}
	gathering.Musts = ParseMusts(Review{Findings: gathering.findings})
	return gathering, nil
}

func reviewFields(gathering *Gathering, latest Latest) map[string]field {
	return map[string]field{
		"findings": func(path string, value json.RawMessage) error {
			var items []json.RawMessage
			if err := json.Unmarshal(value, &items); err != nil {
				return fmt.Errorf("%s is not a JSON list: %w", path, err)
			}
			if items == nil {
				return fmt.Errorf("%s is not a JSON list: %s", path, value)
			}
			*gathering = Gathering{findings: make([]Finding, 0, len(items))}
			for i, item := range items {
				parseFinding(i, fmt.Sprintf("%s[%d]", path, i), item, latest, gathering)
			}
			return nil
		},
	}
}

func parseFinding(at int, path string, input json.RawMessage, latest Latest, gathering *Gathering) {
	whole := order{finding: at}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		gathering.violations = append(gathering.violations, violation{order: whole, err: fmt.Errorf("%s is not one JSON object: %w", path, err)})
		return
	}
	if fields == nil {
		gathering.violations = append(gathering.violations, violation{order: whole, err: fmt.Errorf("%s is not one JSON object: %s", path, input)})
		return
	}
	value, given := fields["severity"]
	if !given {
		gathering.violations = append(gathering.violations, violation{order: whole, err: fmt.Errorf("%s lacks \"severity\"", path)})
		return
	}
	var severity string
	if err := json.Unmarshal(value, &severity); err != nil {
		gathering.violations = append(gathering.violations, violation{order: whole, err: fmt.Errorf("%s.severity is of the wrong type: %w", path, err)})
		return
	}
	prefix := path + "."
	parsed := func(string, order, json.RawMessage) Violations {
		return nil
	}
	named := func(target *Word) func(string, order, json.RawMessage) Violations {
		return func(path string, where order, value json.RawMessage) Violations {
			if err := wordOf(target)(path, value); err != nil {
				return Violations{{order: where, err: err}}
			}
			return nil
		}
	}
	word := func(target *Word) func(string, order, json.RawMessage) Violations {
		return func(path string, where order, value json.RawMessage) Violations {
			if refused := named(target)(path, where, value); len(refused) > 0 {
				return refused
			}
			gathering.texts = append(gathering.texts, said{order: where, path: path, word: *target})
			return nil
		}
	}
	words := func(target *[]Word) func(string, order, json.RawMessage) Violations {
		return func(path string, where order, value json.RawMessage) Violations {
			var items []json.RawMessage
			if err := json.Unmarshal(value, &items); err != nil {
				return Violations{{order: where, err: fmt.Errorf("%s is not a JSON list: %w", path, err)}}
			}
			if items == nil {
				return Violations{{order: where, err: fmt.Errorf("%s is not a JSON list: %s", path, value)}}
			}
			if len(items) == 0 {
				return Violations{{order: where, err: fmt.Errorf("%s holds no item", path)}}
			}
			var violations Violations
			for i, item := range items {
				var said Word
				if refused := word(&said)(fmt.Sprintf("%s[%d]", path, i), order{finding: where.finding, stage: where.stage, rank: where.rank, item: i}, item); len(refused) > 0 {
					violations = append(violations, refused...)
					continue
				}
				*target = append(*target, said)
			}
			return violations
		}
	}
	places := func(target *[]Place, judged *spots) func(string, order, json.RawMessage) Violations {
		return func(path string, where order, value json.RawMessage) Violations {
			var items []json.RawMessage
			if err := json.Unmarshal(value, &items); err != nil {
				return Violations{{order: where, err: fmt.Errorf("%s is not a JSON list: %w", path, err)}}
			}
			if items == nil {
				return Violations{{order: where, err: fmt.Errorf("%s is not a JSON list: %s", path, value)}}
			}
			if len(items) == 0 {
				return Violations{{order: where, err: fmt.Errorf("%s holds no place", path)}}
			}
			var violations Violations
			for i, item := range items {
				place, err := parsePlace(fmt.Sprintf("%s[%d]", path, i), item)
				if err != nil {
					violations = append(violations, violation{order: where, err: err})
					continue
				}
				*target = append(*target, place)
				judged.places = append(judged.places, spot{index: i, place: place})
			}
			return violations
		}
	}
	type part struct {
		key   string
		stage stage
		parse func(path string, where order, value json.RawMessage) Violations
	}
	type form struct {
		what     string
		parts    []part
		optional []string
		value    func() Finding
		judge    func()
	}
	forms := map[string]func() form{
		"must": func() form {
			must := Must{Repeats: RepeatsNothing{}}
			judged := spots{finding: at, field: "at"}
			late := func(fresh spots) {
				gathering.fresh = append(gathering.fresh, fresh)
			}
			return form{
				what: "a must finding",
				parts: []part{
					{key: "severity", parse: parsed},
					{key: "policy", parse: func(path string, where order, value json.RawMessage) Violations {
						if refused := named(&must.Policy)(path, where, value); len(refused) > 0 {
							return refused
						}
						gathering.named = append(gathering.named, said{order: where, path: path, word: must.Policy})
						return nil
					}},
					{key: "at", parse: places(&must.At, &judged)},
					{key: "evidence", parse: word(&must.Evidence)},
					{key: "fix", parse: word(&must.Fix)},
					{key: "caused_by", parse: func(path string, where order, value json.RawMessage) Violations {
						judged = spots{finding: at, field: "caused_by"}
						return places(&must.CausedBy, &judged)(path, where, value)
					}},
					{key: "repeats", stage: stageRepeats, parse: func(path string, where order, value json.RawMessage) Violations {
						late = func(spots) {}
						var id FindingID
						if err := json.Unmarshal(value, &id); err != nil {
							return Violations{{order: where, err: fmt.Errorf("%s is of the wrong type: %w", path, err)}}
						}
						for _, listed := range latest.Listing() {
							switch f := listed.Finding.(type) {
							case ListedMust:
								if listed.ID != id {
									continue
								}
								switch f.Dispute.(type) {
								case Dispute, KeptAfterDispute:
									must.Repeats = RepeatsDisputed(id)
								case Undisputed:
									must.Repeats = RepeatsUndisputed(id)
								}
								return nil
							case Task, Imo, Nit:
							}
						}
						return Violations{{order: where, err: fmt.Errorf("%s %d names no must finding of the latest review", path, id)}}
					}},
				},
				optional: []string{"caused_by", "repeats"},
				value: func() Finding {
					return must
				},
				judge: func() {
					if len(judged.places) == 0 {
						return
					}
					gathering.judged = append(gathering.judged, judged)
					late(judged)
				},
			}
		},
		"task": func() form {
			var task Task
			return form{
				what: "a task finding",
				parts: []part{
					{key: "severity", parse: parsed},
					{key: "title", parse: word(&task.Title)},
					{key: "cases", parse: words(&task.Cases)},
				},
				value: func() Finding {
					return task
				},
				judge: func() {},
			}
		},
		"imo": func() form {
			var imo Imo
			return form{
				what: "an imo finding",
				parts: []part{
					{key: "severity", parse: parsed},
					{key: "alternative", parse: word(&imo.Alternative)},
					{key: "tradeoff", parse: word(&imo.Tradeoff)},
				},
				value: func() Finding {
					return imo
				},
				judge: func() {},
			}
		},
		"nit": func() form {
			var nit Nit
			return form{
				what: "a nit finding",
				parts: []part{
					{key: "severity", parse: parsed},
					{key: "fix", parse: word(&nit.Fix)},
				},
				value: func() Finding {
					return nit
				},
				judge: func() {},
			}
		},
	}
	build, known := forms[severity]
	if !known {
		gathering.violations = append(gathering.violations, violation{order: whole, err: fmt.Errorf("%s.severity %q is none of must, task, imo and nit", path, severity)})
		return
	}
	gathering.graded = append(gathering.graded, said{order: whole, path: prefix + "severity", word: Word(severity)})
	shape := build()
	var violations Violations
	for rank, p := range shape.parts {
		where := order{finding: at, stage: p.stage, rank: rank}
		value, given := fields[p.key]
		switch {
		case given:
			violations = append(violations, p.parse(prefix+p.key, where, value)...)
		case !slices.Contains(shape.optional, p.key):
			violations = append(violations, violation{order: where, err: fmt.Errorf("%s lacks %q", path, p.key)})
		}
	}
	for rank, key := range slices.Sorted(maps.Keys(fields)) {
		if !slices.ContainsFunc(shape.parts, func(p part) bool { return p.key == key }) {
			where := order{finding: at, stage: stageStray, rank: rank}
			violations = append(violations, violation{order: where, err: fmt.Errorf("%s%s is not a field of %s", prefix, key, shape.what)})
			var policy Word
			if key == "policy" && wordOf(&policy)(prefix+key, fields[key]) == nil {
				gathering.named = append(gathering.named, said{order: where, path: prefix + key, word: policy})
			}
		}
	}
	shape.judge()
	if len(violations) == 0 {
		gathering.findings = append(gathering.findings, shape.value())
	}
	gathering.violations = append(gathering.violations, violations...)
}

func parsePlace(path string, input json.RawMessage) (Place, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return nil, fmt.Errorf("%s is not one JSON object: %w", path, err)
	}
	if fields == nil {
		return nil, fmt.Errorf("%s is not one JSON object: %s", path, input)
	}
	prefix := path + "."
	if _, commit := fields["commit"]; commit {
		place := Commit{Part: WholeCommit{}}
		if err := parseObject(path, prefix, "a commit", fields, map[string]field{
			"commit": func(path string, value json.RawMessage) error {
				var given string
				if err := text(&given)(path, value); err != nil {
					return err
				}
				sha, err := ParseSha(given)
				if err != nil {
					return fmt.Errorf("%s: %w", path, err)
				}
				place.Sha = sha
				return nil
			},
			"body-line": number(func(line int) {
				place.Part = BodyLine{Line: line}
			}),
		}, "body-line"); err != nil {
			return nil, err
		}
		return place, nil
	}
	place := FileLine{Side: NewSide{}}
	if err := parseObject(path, prefix, "a line of a file", fields, map[string]field{
		"file": text(&place.File),
		"line": number(func(line int) {
			place.Line = line
		}),
		"side": func(path string, value json.RawMessage) error {
			var name string
			if err := json.Unmarshal(value, &name); err != nil {
				return fmt.Errorf("%s is of the wrong type: %w", path, err)
			}
			if side, known := parseSide(name); known {
				if old, isOld := side.(OldSide); isOld {
					place.Side = old
					return nil
				}
			}
			return fmt.Errorf("%s %q is not \"old\", the side of a removed line", path, name)
		},
	}, "side"); err != nil {
		return nil, err
	}
	return place, nil
}

func parseObject(path string, prefix string, what string, values map[string]json.RawMessage, fields map[string]field, optional ...string) error {
	for _, key := range slices.Sorted(maps.Keys(values)) {
		parse, known := fields[key]
		if !known {
			return fmt.Errorf("%s%s is not a field of %s", prefix, key, what)
		}
		if err := parse(prefix+key, values[key]); err != nil {
			return err
		}
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if _, given := values[key]; !given && !slices.Contains(optional, key) {
			return fmt.Errorf("%s lacks %q", path, key)
		}
	}
	return nil
}

func parseList[T any](path string, value json.RawMessage, parse func(string, json.RawMessage) (T, error)) ([]T, error) {
	var items []json.RawMessage
	if err := json.Unmarshal(value, &items); err != nil {
		return nil, fmt.Errorf("%s is not a JSON list: %w", path, err)
	}
	if items == nil {
		return nil, fmt.Errorf("%s is not a JSON list: %s", path, value)
	}
	parsed := make([]T, 0, len(items))
	for i, item := range items {
		element, err := parse(fmt.Sprintf("%s[%d]", path, i), item)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, element)
	}
	return parsed, nil
}

func text(target *string) field {
	return func(path string, value json.RawMessage) error {
		if err := json.Unmarshal(value, target); err != nil {
			return fmt.Errorf("%s is of the wrong type: %w", path, err)
		}
		if *target == "" {
			return fmt.Errorf("%s is empty or null", path)
		}
		return nil
	}
}

func number(set func(int)) field {
	return func(path string, value json.RawMessage) error {
		var line int
		if err := json.Unmarshal(value, &line); err != nil {
			return fmt.Errorf("%s is of the wrong type: %w", path, err)
		}
		if line < 1 {
			return fmt.Errorf("%s is %d, not a line number from 1", path, line)
		}
		set(line)
		return nil
	}
}
