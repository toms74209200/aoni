package main

import "strings"

type config struct {
	found []string
}

func (c *config) set(entry string) {
	key, _, _ := strings.Cut(entry, "=")
	if strings.EqualFold(key, "core.hooksPath") {
		c.found = append(c.found, "git -c "+entry)
	}
}
