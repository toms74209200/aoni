package change

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

type CommentLimit int

type said struct {
	order order
	path  string
	word  Word
}

//sumtype:decl
type Wording interface {
	wording()
}

type Wordless struct{}

type Worded struct {
	texts []said
}

func (Wordless) wording() {}
func (Worded) wording()   {}

func ParseCommentLimit(settings SettingsFile) (CommentLimit, error) {
	section, err := parseFindingsSection(settings)
	if err != nil {
		return 0, err
	}
	limit, integer := section.MaxCommentLength.(int64)
	if !integer {
		return 0, errors.New("[state-machine.review.findings] max-comment-length of .shampoo/settings.toml is not an integer")
	}
	if limit < 1 {
		return 0, fmt.Errorf("[state-machine.review.findings] max-comment-length %d of .shampoo/settings.toml is less than one", limit)
	}
	return CommentLimit(limit), nil
}

func (d Dispute) Words() Worded {
	return Worded{texts: []said{{path: "reason", word: d.Reason}}}
}

func (l CommentLimit) Judge(worded Worded) Violations {
	var violations Violations
	for _, text := range worded.texts {
		if length := utf8.RuneCountInString(string(text.word)); length > int(l) {
			violations = append(violations, violation{order: text.order, err: fmt.Errorf("%s has %d characters, more than max-comment-length %d of [state-machine.review.findings] of .shampoo/settings.toml; shorten it and record it again", text.path, length, l)})
		}
	}
	return violations
}
