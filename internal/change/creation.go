package change

import "strings"

type Creation string

func ParseCreation(reflog string) Creation {
	entries := strings.Split(strings.TrimSuffix(reflog, "\n"), "\n")
	return Creation(entries[len(entries)-1])
}
