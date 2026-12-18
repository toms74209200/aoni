package change

import (
	"fmt"
	"strings"
)

//sumtype:decl
type MergeBody interface {
	Arguments() []string
	mergeBody()
}

type Trailer struct {
	Text string
}

type NoTrailer struct{}

func (Trailer) mergeBody()   {}
func (NoTrailer) mergeBody() {}

func (t Trailer) Arguments() []string {
	return []string{"--body", t.Text}
}

func (NoTrailer) Arguments() []string {
	return []string{}
}

func MergeBodyOf(method MergeMethod, approval Approval) MergeBody {
	switch method.(type) {
	case MergeCommit, SquashMerge:
	case RebaseMerge:
		return NoTrailer{}
	}
	switch by := approval.By.(type) {
	case ApprovedByRule:
		if by.Rules == nil {
			return Trailer{Text: "Aoni-Human-Review: skipped"}
		}
		return Trailer{Text: fmt.Sprintf("Aoni-Human-Review: skipped (%s)", strings.Join(by.Rules, ", "))}
	case ApprovedByHuman, ApprovedByUnknown:
	}
	return NoTrailer{}
}
