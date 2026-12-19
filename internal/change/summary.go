package change

import (
	"fmt"
	"strings"
)

func Summary(decided Decided, approval Approval) string {
	fields := []noteField{{key: "tree", items: []string{string(approval.Tree)}}}
	switch by := approval.By.(type) {
	case ApprovedByHuman:
		fields = append(fields, noteField{key: "by", items: []string{fmt.Sprint(by)}})
	case ApprovedByRule:
		fields = append(fields, noteField{key: "by", items: []string{fmt.Sprint(by)}}, noteField{key: "rules", items: by.Rules})
	case ApprovedByUnknown:
	}
	notes := strings.Join(append(decisionBodies(decided), noteBody("Approval", fields...)), "\n\n")
	longest, run := 0, 0
	for _, r := range notes {
		run++
		if r != '`' {
			run = 0
		}
		longest = max(longest, run)
	}
	fence := strings.Repeat("`", max(3, longest+1))
	return fence + "\n" + notes + "\n" + fence
}
