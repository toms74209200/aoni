package change

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

func parseStrings(what string, input []byte, targets map[string]*string) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return fmt.Errorf("the %s is not one JSON object: %w", what, err)
	}
	if fields == nil {
		return fmt.Errorf("the %s is not one JSON object: %s", what, input)
	}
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
		if err := json.Unmarshal(value, targets[key]); err != nil {
			return fmt.Errorf("the %q of the %s is of the wrong type: %w", key, what, err)
		}
		if *targets[key] == "" {
			return fmt.Errorf("the %q of the %s is empty or null", key, what)
		}
	}
	return nil
}
