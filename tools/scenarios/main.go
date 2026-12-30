package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"strings"
)

type File struct {
	Path       string
	Annotation Annotation
}

func main() {
	var files []File
	paths := bufio.NewScanner(os.Stdin)
	for paths.Scan() {
		data, err := os.ReadFile(paths.Text())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		files = append(files, File{Path: paths.Text(), Annotation: Annotate(paths.Text(), string(data))})
	}
	if err := paths.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	switch strings.Join(os.Args[1:], " ") {
	case "":
		var missing []string
		for _, file := range files {
			missing = append(missing, file.Annotation.Missing...)
		}
		if len(missing) > 0 {
			fmt.Fprintln(os.Stderr, "a scenario without a matching @sha carries @skip (.shampoo/rules/scenario-annotations.toml):")
			fmt.Fprintln(os.Stderr, strings.Join(missing, "\n"))
			os.Exit(1)
		}
	case "--sha":
		for _, file := range files {
			for _, hash := range file.Annotation.Hashes {
				fmt.Println(hash)
			}
		}
	case "--enforced":
		for _, file := range files {
			for _, enforced := range file.Annotation.Enforced {
				fmt.Println(enforced)
			}
		}
	case "--write":
		for _, file := range files {
			if !file.Annotation.Changed {
				continue
			}
			if err := os.WriteFile(file.Path, []byte(file.Annotation.Annotated), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: scenarios [--sha | --enforced | --write]")
		os.Exit(2)
	}
}

type Annotation struct {
	Missing   []string
	Hashes    []string
	Enforced  []string
	Changed   bool
	Annotated string
}

func Annotate(path, text string) Annotation {
	keywords := []string{"Scenario:", "Scenario Outline:", "Scenario Template:", "Example:"}
	stops := append(slices.Clone(keywords), "Feature:", "Rule:", "Background:")
	var annotation Annotation
	lines := strings.Split(text, "\n")
	var tags []string
	var tagLines []int
	stale := map[int]bool{}
	inserts := map[int]string{}
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "@") {
			tags = append(tags, strings.Fields(line)...)
			tagLines = append(tagLines, i)
			continue
		}
		if !slices.ContainsFunc(keywords, func(k string) bool { return strings.HasPrefix(line, k) }) {
			if line != "" && !strings.HasPrefix(line, "#") {
				tags, tagLines = nil, nil
			}
			continue
		}
		scenario := i
		start := i + 1
		content := []string{line}
		for i+1 < len(lines) {
			next := strings.TrimSpace(lines[i+1])
			if strings.HasPrefix(next, "@") || slices.ContainsFunc(stops, func(k string) bool { return strings.HasPrefix(next, k) }) {
				break
			}
			i++
			if next != "" && !strings.HasPrefix(next, "#") {
				content = append(content, next)
			}
		}
		sum := sha256.Sum256([]byte(strings.Join(content, "\n")))
		hash := hex.EncodeToString(sum[:])[:12]
		annotation.Hashes = append(annotation.Hashes, fmt.Sprintf("%s:%d: @sha:%s", path, start, hash))
		if !slices.Contains(tags, "@sha:"+hash) && !slices.Contains(tags, "@skip") {
			annotation.Missing = append(annotation.Missing, fmt.Sprintf("%s:%d: %s", path, start, line))
		}
		if slices.Contains(tags, "@sha:"+hash) && !slices.Contains(tags, "@skip") {
			annotation.Enforced = append(annotation.Enforced, path+": @sha:"+hash)
		}
		if !slices.Contains(tags, "@sha:"+hash) {
			for _, at := range tagLines {
				stale[at] = true
			}
			indent := lines[scenario][:len(lines[scenario])-len(strings.TrimLeft(lines[scenario], " \t"))]
			inserts[scenario] = indent + "@sha:" + hash
		}
		tags, tagLines = nil, nil
	}
	if len(inserts) == 0 {
		return annotation
	}
	var out []string
	for i, line := range lines {
		if stale[i] {
			kept := slices.DeleteFunc(strings.Fields(line), func(tag string) bool { return strings.HasPrefix(tag, "@sha:") })
			if len(kept) > 0 {
				indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
				out = append(out, indent+strings.Join(kept, " "))
			}
		} else {
			out = append(out, line)
		}
		if tag, ok := inserts[i]; ok {
			out = append(out[:len(out)-1], tag, line)
		}
	}
	annotation.Changed = true
	annotation.Annotated = strings.Join(out, "\n")
	return annotation
}
