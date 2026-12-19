package change

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"
)

type Timekeeping struct {
	Sizes  TestSizes
	Budget TimeCount
	Stop   TimeCount
}

type TestSizes struct {
	Small  time.Duration
	Medium time.Duration
	Large  time.Duration
}

type TimeCount struct {
	Violations int
	Runs       int
}

func ParseTimekeeping(settings SettingsFile) (Timekeeping, error) {
	var fields struct {
		TestSizes  any
		TimeBudget any
	}
	fields.TestSizes = map[string]any{}
	fields.TimeBudget = map[string]any{}
	keyed := []struct {
		key  settingsKey
		into *any
	}{{key: "test-sizes", into: &fields.TestSizes}, {key: "time-budget", into: &fields.TimeBudget}}
	for _, k := range keyed {
		if err := settings.decode(k.key, k.into); err != nil {
			return Timekeeping{}, fmt.Errorf(".shampoo/settings.toml is not TOML, so neither [test-sizes] nor [time-budget] can be read: %w", err)
		}
	}
	keeping := Timekeeping{
		Sizes:  TestSizes{Small: 60 * time.Second, Medium: 300 * time.Second, Large: 900 * time.Second},
		Budget: TimeCount(defaultCounts.Budget),
		Stop:   TimeCount(defaultCounts.Stop),
	}
	sizes, table := fields.TestSizes.(map[string]any)
	if !table {
		return Timekeeping{}, errors.New("[test-sizes] of .shampoo/settings.toml is not a table")
	}
	limits := map[string]*time.Duration{"small": &keeping.Sizes.Small, "medium": &keeping.Sizes.Medium, "large": &keeping.Sizes.Large}
	for _, name := range slices.Sorted(maps.Keys(sizes)) {
		limit, known := limits[name]
		if !known {
			return Timekeeping{}, fmt.Errorf("[test-sizes.%s] of .shampoo/settings.toml is not small, medium or large", name)
		}
		size, table := sizes[name].(map[string]any)
		if !table {
			return Timekeeping{}, fmt.Errorf("[test-sizes.%s] of .shampoo/settings.toml is not a table", name)
		}
		seconds, given := size["max-seconds"]
		if !given {
			continue
		}
		whole, integer := seconds.(int64)
		if !integer || whole < 1 {
			return Timekeeping{}, fmt.Errorf("[test-sizes.%s] max-seconds of .shampoo/settings.toml is %#v, not a positive integer", name, seconds)
		}
		*limit = time.Duration(whole) * time.Second
	}
	budget, table := fields.TimeBudget.(map[string]any)
	if !table {
		return Timekeeping{}, errors.New("[time-budget] of .shampoo/settings.toml is not a table")
	}
	counts := []struct {
		name  string
		count *TimeCount
	}{{name: "budget", count: &keeping.Budget}, {name: "stop", count: &keeping.Stop}}
	for _, c := range counts {
		name, count := c.name, c.count
		value, given := budget[name]
		if !given {
			continue
		}
		keys, table := value.(map[string]any)
		if !table {
			return Timekeeping{}, fmt.Errorf("[time-budget] %s of .shampoo/settings.toml is not a table of violations and runs", name)
		}
		keyed := []struct {
			key   string
			value *int
		}{{key: "violations", value: &count.Violations}, {key: "runs", value: &count.Runs}}
		for _, f := range keyed {
			key := f.key
			number, given := keys[key]
			if !given {
				continue
			}
			whole, integer := number.(int64)
			if !integer {
				return Timekeeping{}, fmt.Errorf("[time-budget] %s.%s of .shampoo/settings.toml is %#v, not an integer", name, key, number)
			}
			*f.value = int(whole)
		}
		if count.Runs < 1 || count.Violations < 1 || count.Violations > count.Runs {
			return Timekeeping{}, fmt.Errorf("[time-budget] %s of .shampoo/settings.toml is %d in the latest %d runs, but runs must be at least 1 and violations from 1 to runs", name, count.Violations, count.Runs)
		}
	}
	return keeping, nil
}
