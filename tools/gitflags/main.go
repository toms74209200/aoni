package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
)

func main() {
	var input struct {
		ToolInput struct {
			Command string `json:"command"`
		} `json:"tool_input"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		fmt.Fprintln(os.Stderr, "gitflags: cannot read the hook input:", err)
		os.Exit(2)
	}
	var found []string
	for _, words := range Commands(input.ToolInput.Command) {
		found = append(found, Denied(words)...)
	}
	if len(found) > 0 {
		fmt.Fprintln(os.Stderr, "these git options skip the hooks or rewrite the remote, which the loop relies on; run the command without them:")
		fmt.Fprintln(os.Stderr, strings.Join(found, "\n"))
		os.Exit(2)
	}
}

type target int

const (
	word target = iota
	redirect
	heredoc
	heredocTabs
)

type document struct {
	delimiter string
	tabs      bool
}

func Commands(command string) [][]string {
	runes := []rune(command + "\n")
	var commands [][]string
	var words []string
	var documents []document
	var text strings.Builder
	inWord := false
	pending := word
	var quote rune
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if quote == '\'' {
			if c == '\'' {
				quote = 0
			} else {
				text.WriteRune(c)
			}
			continue
		}
		if quote == '"' {
			switch {
			case c == '"':
				quote = 0
			case c == '\\' && strings.ContainsRune("\"\\$`\n", runes[i+1]):
				i++
				text.WriteRune(runes[i])
			default:
				text.WriteRune(c)
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
			inWord = true
			continue
		case '\\':
			i++
			if runes[i] != '\n' {
				text.WriteRune(runes[i])
				inWord = true
			}
			continue
		case '#':
			if inWord {
				text.WriteRune(c)
				continue
			}
			for runes[i+1] != '\n' {
				i++
			}
			continue
		case ' ', '\t', '\n', ';', '&', '|', '(', ')', '`', '<', '>':
		default:
			text.WriteRune(c)
			inWord = true
			continue
		}
		if inWord {
			switch pending {
			case word:
				words = append(words, text.String())
			case heredoc, heredocTabs:
				documents = append(documents, document{delimiter: text.String(), tabs: pending == heredocTabs})
			}
			text.Reset()
			inWord = false
			pending = word
		}
		switch {
		case c == ' ' || c == '\t':
		case c == '<' && runes[i+1] == '<' && runes[i+2] == '-':
			i += 2
			pending = heredocTabs
		case c == '<' && runes[i+1] == '<' && runes[i+2] != '<':
			i++
			pending = heredoc
		case c == '<' || c == '>':
			for strings.ContainsRune("<>&|", runes[i+1]) {
				i++
			}
			pending = redirect
		case c == '&' && runes[i+1] == '>':
			for runes[i+1] == '>' {
				i++
			}
			pending = redirect
		default:
			if len(words) > 0 {
				commands = append(commands, words)
				words = nil
			}
			pending = word
		}
		if c != '\n' {
			continue
		}
		for _, doc := range documents {
			for i+1 < len(runes) {
				end := i + 1
				for runes[end] != '\n' {
					end++
				}
				line := string(runes[i+1 : end])
				i = end
				if doc.tabs {
					line = strings.TrimLeft(line, "\t")
				}
				if line == doc.delimiter {
					break
				}
			}
		}
		documents = nil
	}
	return commands
}

type options struct {
	values     string
	longValues []string
	denied     string
	longDenied []string
	plus       bool
}

var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

var subcommands = map[string]options{
	"commit": {
		values:     "mFcCt",
		longValues: []string{"message", "file", "reuse-message", "reedit-message", "fixup", "squash", "author", "date", "template", "cleanup", "trailer", "pathspec-from-file"},
		denied:     "n",
		longDenied: []string{"no-verify"},
	},
	"push": {
		values:     "o",
		longValues: []string{"repo", "receive-pack", "exec", "push-option", "recurse-submodules"},
		denied:     "f",
		longDenied: []string{"force-with-lease", "no-verify"},
		plus:       true,
	},
}

func Denied(words []string) []string {
	for len(words) > 0 && assignment.MatchString(words[0]) {
		words = words[1:]
	}
	if len(words) == 0 || path.Base(words[0]) != "git" {
		return nil
	}
	i := 1
	for ; i < len(words) && strings.HasPrefix(words[i], "-"); i++ {
		switch words[i] {
		case "-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env", "--super-prefix":
			i++
		}
	}
	if i >= len(words) {
		return nil
	}
	name := words[i]
	opts, ok := subcommands[name]
	if !ok {
		return nil
	}
	var found []string
	positional := false
	for j := i + 1; j < len(words); j++ {
		arg := words[j]
		switch {
		case positional || arg == "-" || !strings.HasPrefix(arg, "-"):
			if opts.plus && strings.HasPrefix(arg, "+") {
				found = append(found, fmt.Sprintf("git %s %s", name, arg))
			}
		case arg == "--":
			positional = true
		case strings.HasPrefix(arg, "--"):
			long, _, assigned := strings.Cut(arg[2:], "=")
			for _, d := range opts.longDenied {
				if strings.HasPrefix(d, long) {
					found = append(found, fmt.Sprintf("git %s %s", name, arg))
				}
			}
			for _, v := range opts.longValues {
				if !assigned && strings.HasPrefix(v, long) {
					j++
					break
				}
			}
		default:
			for k, flag := range arg[1:] {
				if strings.ContainsRune(opts.denied, flag) {
					found = append(found, fmt.Sprintf("git %s -%c", name, flag))
				}
				if strings.ContainsRune(opts.values, flag) {
					if k == len(arg)-2 {
						j++
					}
					break
				}
			}
		}
	}
	return found
}
