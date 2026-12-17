package change

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

func parseStrings(what string, input []byte, targets map[string]field) error {
	fields, err := parseFields(what, input)
	if err != nil {
		return err
	}
	return stringsOf(what, fields, targets)
}

func parseFields(what string, input []byte) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return nil, fmt.Errorf("the %s is not one JSON object: %w", what, err)
	}
	if fields == nil {
		return nil, fmt.Errorf("the %s is not one JSON object: %s", what, input)
	}
	return fields, nil
}

func stringsOf(what string, fields map[string]json.RawMessage, targets map[string]field) error {
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if _, known := targets[key]; !known {
			return fmt.Errorf("the %s holds the unknown key %q", what, key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(targets)) {
		value, given := fields[key]
		if !given {
			return fmt.Errorf("the %s lacks %q", what, key)
		}
		if err := targets[key](fmt.Sprintf("the %q of the %s", key, what), value); err != nil {
			return err
		}
	}
	return nil
}
