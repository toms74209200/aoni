package main

import (
	"maps"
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
