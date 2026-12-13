package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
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

type document struct {
	delimiter string
	normalize func(string) string
}

type lexer struct {
	runes     []rune
	i         int
	text      strings.Builder
	words     []string
	commands  [][]string
	documents []document
	end       ending
	esac      func(l *lexer, close func(*lexer) state) func(*lexer) state
}

type state func(l *lexer, c rune) state

type ending func(l *lexer, w string, close func(*lexer) state) func(*lexer) state

const delimiters = " \t\n;&|()`<>"

func Commands(command string) [][]string {
	l := &lexer{runes: []rune(command + "\n"), end: first, esac: uncased}
	s := between(unopened)
	for ; l.i < len(l.runes); l.i++ {
		s = s(l, l.runes[l.i])
	}
	return l.commands
}

func uncased(_ *lexer, close func(*lexer) state) func(*lexer) state {
	return close
}

func first(l *lexer, w string, close func(*lexer) state) func(*lexer) state {
	switch w {
	case "!", "{", "}", "if", "then", "elif", "else", "fi", "while", "until", "do", "done":
		return close
	case "case":
		esac := l.esac
		l.esac = func(l *lexer, _ func(*lexer) state) func(*lexer) state {
			l.esac = esac
			return close
		}
		return unopened
	case "esac":
		return l.esac(l, close)
	}
	l.words = append(l.words, w)
	l.end = keep
	return close
}

func keep(l *lexer, w string, close func(*lexer) state) func(*lexer) state {
	l.words = append(l.words, w)
	return close
}

func drop(next ending) ending {
	return func(l *lexer, _ string, close func(*lexer) state) func(*lexer) state {
		l.end = next
		return close
	}
}

func heredoc(normalize func(string) string, next ending) ending {
	return func(l *lexer, w string, close func(*lexer) state) func(*lexer) state {
		l.documents = append(l.documents, document{delimiter: w, normalize: normalize})
		l.end = next
		return close
	}
}

func trimTabs(line string) string {
	return strings.TrimLeft(line, "\t")
}

func unopened(*lexer) state {
	return between(unopened)
}

func (l *lexer) open(resume state) state {
	l.i++
	text, words, end := l.text.String(), l.words, l.end
	l.text.Reset()
	l.words = nil
	l.end = first
	return between(func(l *lexer) state {
		l.text.WriteString(text)
		l.words = words
		l.end = end
		return resume
	})
}

func between(close func(*lexer) state) state {
	return func(l *lexer, c rune) state {
		switch {
		case c == '#':
			for l.runes[l.i+1] != '\n' {
				l.i++
			}
			return between(close)
		case c == '\\' && l.runes[l.i+1] == '\n':
			l.i++
			return between(close)
		case strings.ContainsRune(delimiters, c):
			return delimit(l, c, close)
		}
		return word(close)(l, c)
	}
}

func word(close func(*lexer) state) state {
	return func(l *lexer, c rune) state {
		switch {
		case c == '\'':
			return single(close)
		case c == '"':
			return double(close)
		case c == '\\':
			l.i++
			if l.runes[l.i] != '\n' {
				l.text.WriteRune(l.runes[l.i])
			}
		case c == '$' && l.runes[l.i+1] == '(':
			return l.open(word(close))
		case c == '$' && l.runes[l.i+1] == '\'':
			l.i++
			return ansi(close)
		case strings.ContainsRune(delimiters, c):
			next := l.end(l, l.text.String(), close)
			l.text.Reset()
			return delimit(l, c, next)
		default:
			l.text.WriteRune(c)
		}
		return word(close)
	}
}

func single(close func(*lexer) state) state {
	return func(l *lexer, c rune) state {
		if c == '\'' {
			return word(close)
		}
		l.text.WriteRune(c)
		return single(close)
	}
}

func ansi(close func(*lexer) state) state {
	return func(l *lexer, c rune) state {
		switch c {
		case '\'':
			return word(close)
		case '\\':
			escape := string(l.runes[l.i:min(l.i+10, len(l.runes))])
			value, _, tail, err := strconv.UnquoteChar(escape, '\'')
			if err == nil {
				l.text.WriteRune(value)
				l.i += utf8.RuneCountInString(escape[:len(escape)-len(tail)]) - 1
				return ansi(close)
			}
		}
		l.text.WriteRune(c)
		return ansi(close)
	}
}

func double(close func(*lexer) state) state {
	return func(l *lexer, c rune) state {
		switch {
		case c == '"':
			return word(close)
		case c == '\\' && strings.ContainsRune("\"\\$`\n", l.runes[l.i+1]):
			l.i++
			l.text.WriteRune(l.runes[l.i])
		case c == '$' && l.runes[l.i+1] == '(':
			return l.open(double(close))
		default:
			l.text.WriteRune(c)
		}
		return double(close)
	}
}

func delimit(l *lexer, c rune, close func(*lexer) state) state {
	switch {
	case c == ' ' || c == '\t':
	case c == '<' && l.runes[l.i+1] == '<' && l.runes[l.i+2] == '-':
		l.i += 2
		l.end = heredoc(trimTabs, l.end)
	case c == '<' && l.runes[l.i+1] == '<' && l.runes[l.i+2] != '<':
		l.i++
		l.end = heredoc(strings.Clone, l.end)
	case c == '<' || c == '>':
		for strings.ContainsRune("<>&|", l.runes[l.i+1]) {
			l.i++
		}
		l.end = drop(l.end)
	case c == '&' && l.runes[l.i+1] == '>':
		for l.runes[l.i+1] == '>' {
			l.i++
		}
		l.end = drop(l.end)
	default:
		if len(l.words) > 0 {
			l.commands = append(l.commands, l.words)
			l.words = nil
		}
		l.end = first
	}
	switch c {
	case ')':
		return close(l)
	case '(':
		return between(func(*lexer) state { return between(close) })
	case '\n':
		for _, doc := range l.documents {
			for l.i+1 < len(l.runes) {
				end := l.i + 1
				for l.runes[end] != '\n' {
					end++
				}
				line := string(l.runes[l.i+1 : end])
				l.i = end
				if doc.normalize(line) == doc.delimiter {
					break
				}
			}
		}
		l.documents = nil
	}
	return between(close)
}

type options struct {
	values     string
	longValues []string
	denied     string
	longDenied []string
	positional func(name, arg string) []string
}

func anyPositional(string, string) []string {
	return nil
}

func plusRefspec(name, arg string) []string {
	if strings.HasPrefix(arg, "+") {
		return []string{fmt.Sprintf("git %s %s", name, arg)}
	}
	return nil
}

var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

var subcommands = map[string]options{
	"commit": {
		values:     "mFcCt",
		longValues: []string{"message", "file", "reuse-message", "reedit-message", "fixup", "squash", "author", "date", "template", "cleanup", "trailer", "pathspec-from-file"},
		denied:     "n",
		longDenied: []string{"no-verify"},
		positional: anyPositional,
	},
	"push": {
		values:     "o",
		longValues: []string{"repo", "receive-pack", "exec", "push-option", "recurse-submodules"},
		denied:     "f",
		longDenied: []string{"force-with-lease", "no-verify"},
		positional: plusRefspec,
	},
}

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

func Denied(words []string) []string {
	for len(words) > 0 && assignment.MatchString(words[0]) {
		words = words[1:]
	}
	if len(words) == 0 {
		return nil
	}
	run, ok := runners[path.Base(words[0])]
	if !ok {
		return nil
	}
	return run(words, Denied)
}

func git(words []string, _ func([]string) []string) []string {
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
	j := i + 1
arguments:
	for ; j < len(words); j++ {
		arg := words[j]
		switch {
		case arg == "--":
			j++
			break arguments
		case arg == "-" || !strings.HasPrefix(arg, "-"):
			found = append(found, opts.positional(name, arg)...)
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
	for _, arg := range words[min(j, len(words)):] {
		found = append(found, opts.positional(name, arg)...)
	}
	return found
}
