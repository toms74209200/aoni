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

func ParseReview(input []byte, latest Latest) (Review, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return Review{}, fmt.Errorf("the review is not one JSON object: %w", err)
	}
	if fields == nil {
		return Review{}, fmt.Errorf("the review is not one JSON object: %s", input)
	}
	var review Review
	if err := parseObject("the review", "", "the review", fields, reviewFields(&review, latest)); err != nil {
		return Review{}, err
	}
	return review, nil
}

func ParseRecord(content []byte, latest Latest) (ReviewRecord, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(content, &fields); err != nil {
		return ReviewRecord{}, fmt.Errorf("the review is not one JSON object: %w", err)
	}
	if fields == nil {
		return ReviewRecord{}, fmt.Errorf("the review is not one JSON object: %s", content)
	}
	record := ReviewRecord{Saw: Unkept{}}
	recorded := reviewFields(&record.Review, latest)
	recorded["tree"] = func(path string, value json.RawMessage) error {
		var id string
		if err := json.Unmarshal(value, &id); err != nil {
			return fmt.Errorf("%s is of the wrong type: %w", path, err)
		}
		tree, err := ParseTree(id)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		record.Saw = Kept{Tree: tree}
		return nil
	}
	if err := parseObject("the review", "", "the review", fields, recorded, "tree"); err != nil {
		return ReviewRecord{}, err
	}
	return record, nil
}

func reviewFields(review *Review, latest Latest) map[string]field {
	return map[string]field{
		"findings": func(path string, value json.RawMessage) error {
			findings, err := parseList(path, value, func(path string, input json.RawMessage) (Finding, error) {
				return parseFinding(path, input, latest)
			})
			review.Findings = findings
			return err
		},
	}
}

func parseFinding(path string, input json.RawMessage, latest Latest) (Finding, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return nil, fmt.Errorf("%s is not one JSON object: %w", path, err)
	}
	if fields == nil {
		return nil, fmt.Errorf("%s is not one JSON object: %s", path, input)
	}
	value, given := fields["severity"]
	if !given {
		return nil, fmt.Errorf("%s lacks \"severity\"", path)
	}
	var severity string
	if err := json.Unmarshal(value, &severity); err != nil {
		return nil, fmt.Errorf("%s.severity is of the wrong type: %w", path, err)
	}
	prefix := path + "."
	parsed := func(string, json.RawMessage) error {
		return nil
	}
	severities := map[string]func() (Finding, error){
		"must": func() (Finding, error) {
			var must Must
			err := parseObject(path, prefix, "a must finding", fields, map[string]field{
				"severity":  parsed,
				"policy":    text(&must.Policy),
				"at":        places(&must.At),
				"evidence":  text(&must.Evidence),
				"fix":       text(&must.Fix),
				"caused_by": places(&must.CausedBy),
				"repeats": func(path string, value json.RawMessage) error {
					if err := json.Unmarshal(value, &must.Repeats); err != nil {
						return fmt.Errorf("%s is of the wrong type: %w", path, err)
					}
					if !slices.Contains(latest.Musts(), must.Repeats) {
						return fmt.Errorf("%s %d names no must finding of the latest review", path, must.Repeats)
					}
					return nil
				},
			}, "caused_by", "repeats")
			return must, err
		},
		"task": func() (Finding, error) {
			var task Task
			err := parseObject(path, prefix, "a task finding", fields, map[string]field{
				"severity": parsed,
				"title":    text(&task.Title),
				"cases": func(path string, value json.RawMessage) error {
					if err := json.Unmarshal(value, &task.Cases); err != nil {
						return fmt.Errorf("%s is of the wrong type: %w", path, err)
					}
					if len(task.Cases) == 0 || slices.Contains(task.Cases, "") {
						return fmt.Errorf("%s holds no case, or an empty or null one", path)
					}
					return nil
				},
			})
			return task, err
		},
		"imo": func() (Finding, error) {
			var imo Imo
			err := parseObject(path, prefix, "an imo finding", fields, map[string]field{
				"severity":    parsed,
				"alternative": text(&imo.Alternative),
				"tradeoff":    text(&imo.Tradeoff),
			})
			return imo, err
		},
		"nit": func() (Finding, error) {
			var nit Nit
			err := parseObject(path, prefix, "a nit finding", fields, map[string]field{
				"severity": parsed,
				"fix":      text(&nit.Fix),
			})
			return nit, err
		},
	}
	parse, known := severities[severity]
	if !known {
		return nil, fmt.Errorf("%s.severity %q is none of must, task, imo and nit", path, severity)
	}
	finding, err := parse()
	if err != nil {
		return nil, err
	}
	return finding, nil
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
			"commit": text(&place.Sha),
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
			side, known := map[string]Side{"old": OldSide{}}[name]
			if !known {
				return fmt.Errorf("%s %q is not \"old\", the side of a removed line", path, name)
			}
			place.Side = side
			return nil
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

func places(target *[]Place) field {
	return func(path string, value json.RawMessage) error {
		parsed, err := parseList(path, value, parsePlace)
		if err != nil {
			return err
		}
		if len(parsed) == 0 {
			return fmt.Errorf("%s holds no place", path)
		}
		*target = parsed
		return nil
	}
}
