package change

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

//sumtype:decl
type Remark interface {
	remark()
}

type Abandoning struct {
	Answer Answer
}

type Commenting struct {
	Comment Comment
}

type Following struct {
	Thread ThreadID
	Turn   Turn
}

func (Abandoning) remark() {}
func (Commenting) remark() {}
func (Following) remark()  {}

func ParseRemark(input []byte) (Remark, error) {
	fields, err := parseFields("answer", input)
	if err != nil {
		return nil, err
	}
	thread := func(target *ThreadID) field {
		return func(path string, value json.RawMessage) error {
			var id int
			if err := json.Unmarshal(value, &id); err != nil {
				return fmt.Errorf("%s is of the wrong type: %w", path, err)
			}
			if id < 1 {
				return fmt.Errorf("%s is %d, not a thread number from 1", path, id)
			}
			*target = ThreadID(id)
			return nil
		}
	}
	keys := slices.DeleteFunc(slices.Sorted(maps.Keys(fields)), func(key string) bool {
		return slices.Contains(classificationKeys, key)
	})
	parse, known := map[string]func() (Remark, error){
		"answer,choice": func() (Remark, error) {
			var answer Answer
			if err := parseObject("the answer", "", "an abandon", fields, map[string]field{
				"answer": wordOf(&answer.Answer),
				"choice": chosen(abandon),
			}); err != nil {
				return nil, err
			}
			return Abandoning{Answer: answer}, nil
		},
		"answer,at": func() (Remark, error) {
			comment, err := commentOf(fields)
			if err != nil {
				return nil, err
			}
			return Commenting{Comment: comment}, nil
		},
		"answer,thread": func() (Remark, error) {
			var id ThreadID
			var answer ThreadAnswer
			if err := classified(&answer.Classification, func(parsers map[string]field) error {
				maps.Copy(parsers, map[string]field{
					"answer": wordOf(&answer.Answer),
					"thread": thread(&id),
				})
				return parseObject("the answer", "", "an answer in a thread", fields, parsers, classificationKeys...)
			}); err != nil {
				return nil, err
			}
			return Following{Thread: id, Turn: answer}, nil
		},
		"answer,choice,thread": func() (Remark, error) {
			var id ThreadID
			var resolution Resolve
			if err := classified(&resolution.Classification, func(parsers map[string]field) error {
				maps.Copy(parsers, map[string]field{
					"answer": wordOf(&resolution.Answer),
					"choice": chosen(resolve),
					"thread": thread(&id),
				})
				return parseObject("the answer", "", "a resolution of a thread", fields, parsers, classificationKeys...)
			}); err != nil {
				return nil, err
			}
			return Following{Thread: id, Turn: resolution}, nil
		},
	}[strings.Join(keys, ",")]
	if !known {
		return nil, fmt.Errorf("the answer holds the keys %q, but in HumanReview aoni answer takes an \"answer\" with an \"at\" to open a thread, with a \"thread\" to answer in it, with a \"thread\" and the \"choice\" %q to resolve it, or with the \"choice\" %q", keys, resolve, abandon)
	}
	return parse()
}
