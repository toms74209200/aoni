package change

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Dispatch struct {
	Stream   string
	Refs     []string
	prefix   string
	replaced []string
}

func ParseDispatch(remote string, sent LastSending, batch Batch, at time.Time, writer string) (Dispatch, error) {
	holds, err := json.Marshal(batch.Holds)
	if err != nil {
		return Dispatch{}, err
	}
	month, day, number, from := at.UTC().Format("2006-01"), at.UTC().Day(), 1, ""
	dispatch := Dispatch{prefix: "refs/aoni/sent/" + remote + "/"}
	switch last := sent.(type) {
	case NothingSent:
	case SentLast:
		dispatch.replaced = []string{last.Month + "/" + last.Writer}
		if last.Month != month {
			break
		}
		dispatch.Refs = []string{last.Month + "/" + last.Writer}
		from = "from " + string(last.Commit) + "\n"
		if last.Day == day {
			number = last.Number + 1
		}
	}
	dispatch.Refs = append(dispatch.Refs, month+"/"+writer)
	file := fmt.Sprintf("%02d/%04d.jsonl", day, number)
	message := fmt.Sprintf("Add %s\n\n%s\n", file, holds)
	dispatch.Stream = fmt.Sprintf("feature done\ncommit refs/aoni/sending\nmark :1\ncommitter aoni <> %d +0000\ndata %d\n%s\n%sM 100644 inline %s\ndata %d\n%s\nget-mark :1\nreset refs/aoni/sending\n\ndone\n", at.Unix(), len(message), message, from, file, len(batch.Lines), batch.Lines)
	return dispatch, nil
}

func (d Dispatch) Taken(ref string, commit CommitID) string {
	var noted strings.Builder
	fmt.Fprintf(&noted, "update %s%s %s\n", d.prefix, ref, commit)
	for _, before := range d.replaced {
		if before != ref {
			fmt.Fprintf(&noted, "delete %s%s\n", d.prefix, before)
		}
	}
	return noted.String()
}
