package main

import "strings"

type launcher struct {
	values     string
	longValues []string
	then       func(operands []string, denied func([]string) []string) []string
	modes      map[rune]func(operands []string, denied func([]string) []string) []string
}

func wrapped(operands []string, denied func([]string) []string) []string {
	return denied(operands)
}

func evaluated(operands []string, denied func([]string) []string) []string {
	var found []string
	for _, words := range Commands(strings.Join(operands, " ")) {
		found = append(found, denied(words)...)
	}
	return found
}

func commandString(operands []string, denied func([]string) []string) []string {
	return evaluated(operands[:min(1, len(operands))], denied)
}

func scriptFile([]string, func([]string) []string) []string {
	return nil
}

var shell = launcher{values: "oO", longValues: []string{"rcfile", "init-file"}, then: scriptFile, modes: map[rune]func([]string, func([]string) []string) []string{'c': commandString}}

func (c launcher) launch(words []string, denied func([]string) []string) []string {
	then := c.then
	i := 1
options:
	for ; i < len(words) && strings.HasPrefix(words[i], "-"); i++ {
		arg := words[i]
		switch {
		case arg == "--":
			i++
			break options
		case strings.HasPrefix(arg, "--"):
			long, _, assigned := strings.Cut(arg[2:], "=")
			for _, v := range c.longValues {
				if !assigned && strings.HasPrefix(v, long) {
					i++
					break
				}
			}
		default:
			for k, flag := range arg[1:] {
				if mode, ok := c.modes[flag]; ok {
					then = mode
				}
				if strings.ContainsRune(c.values, flag) {
					if k == len(arg)-2 {
						i++
					}
					break
				}
			}
		}
	}
	return then(words[min(i, len(words)):], denied)
}

var runners = map[string]func(words []string, denied func([]string) []string) []string{
	"git":     git,
	"command": launcher{then: wrapped}.launch,
	"eval":    launcher{then: evaluated}.launch,
	"sh":      shell.launch,
	"bash":    shell.launch,
	"dash":    shell.launch,
	"ksh":     shell.launch,
	"zsh":     shell.launch,
	"env":     launcher{values: "uC", longValues: []string{"unset", "chdir"}, then: wrapped}.launch,
	"exec":    launcher{values: "a", then: wrapped}.launch,
	"nohup":   launcher{then: wrapped}.launch,
	"time":    launcher{then: wrapped}.launch,
	"xargs":   launcher{values: "adEILnPs", longValues: []string{"arg-file", "delimiter", "max-args", "max-procs", "max-chars", "process-slot-var"}, then: wrapped}.launch,
}
