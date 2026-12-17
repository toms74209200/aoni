package change

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

type CommentLimit int

type said struct {
	path string
	word Word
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

func ParseCommentLimit(settings []byte) (CommentLimit, error) {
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

func (r Review) Words() Wording {
	texts := []said{}
	for i, finding := range r.Findings {
		path := fmt.Sprintf("findings[%d].", i)
		switch f := finding.(type) {
		case Must:
			texts = append(texts, said{path: path + "evidence", word: f.Evidence}, said{path: path + "fix", word: f.Fix})
		case Task:
			texts = append(texts, said{path: path + "title", word: f.Title})
			for j, c := range f.Cases {
				texts = append(texts, said{path: fmt.Sprintf("%scases[%d]", path, j), word: c})
			}
		case Imo:
			texts = append(texts, said{path: path + "alternative", word: f.Alternative}, said{path: path + "tradeoff", word: f.Tradeoff})
		case Nit:
			texts = append(texts, said{path: path + "fix", word: f.Fix})
		}
	}
	if len(texts) == 0 {
		return Wordless{}
	}
	return Worded{texts: texts}
}

func (d Dispute) Words() Worded {
	return Worded{texts: []said{{path: "reason", word: d.Reason}}}
}

func (l CommentLimit) Judge(worded Worded) error {
	for _, text := range worded.texts {
		if length := utf8.RuneCountInString(string(text.word)); length > int(l) {
			return fmt.Errorf("%s has %d characters, more than max-comment-length %d of [state-machine.review.findings] of .shampoo/settings.toml; shorten it and record it again", text.path, length, l)
		}
	}
	return nil
}
