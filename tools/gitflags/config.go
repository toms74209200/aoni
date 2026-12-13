package main

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

type aliases map[string][]string

type config struct {
	found   []string
	aliases aliases
}

func (c *config) set(entry string) {
	key, value, _ := strings.Cut(entry, "=")
	section, name, _ := strings.Cut(key, ".")
	words := slices.Concat(Commands(value)...)
	switch {
	case strings.EqualFold(key, "core.hooksPath"):
		c.found = append(c.found, "git -c "+entry)
	case strings.EqualFold(section, "alias") && len(words) > 0:
		c.aliases[name] = words
	}
}

func (a aliases) expand(run func(name string, args []string) []string) func(name string, args []string) []string {
	return func(name string, args []string) []string {
		words, ok := a[name]
		if !ok {
			return run(name, args)
		}
		rest := maps.Clone(a)
		delete(rest, name)
		return rest.expand(run)(words[0], append(slices.Clone(words[1:]), args...))
	}
}

var configKey = regexp.MustCompile(`^GIT_CONFIG_KEY_[0-9]+$`)

func environment(assignments []string) []string {
	var found []string
	for _, assignment := range assignments {
		name, value, _ := strings.Cut(assignment, "=")
		for _, key := range keys(name, value) {
			if strings.EqualFold(key, "core.hooksPath") {
				found = append(found, assignment)
				break
			}
		}
	}
	return found
}

func keys(name, value string) []string {
	switch {
	case name == "GIT_CONFIG_PARAMETERS":
		var parsed []string
		for _, entry := range slices.Concat(Commands(value)...) {
			key, _, _ := strings.Cut(entry, "=")
			parsed = append(parsed, key)
		}
		return parsed
	case configKey.MatchString(name):
		return []string{value}
	}
	return nil
}
