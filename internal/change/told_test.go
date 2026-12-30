//go:build small

package change_test

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"syscall"
	"testing"
	"testing/quick"
	"time"

	"github.com/toms74209200/aoni/internal/change"
)

func TestParseHappening(t *testing.T) {
	tests := []struct {
		name string
		told change.Told
		want change.Happening
	}{
		{name: "when ParseHappening with a run that ended by an exit then returns what Tell told", told: change.Told{Kind: "check-run", Body: jsontext.Value(`{"started-at":"2026-12-29T01:02:03.456Z","check":"lint","transition":"edit","outcome":{"exit":0},"duration-ms":12}`)}, want: change.CheckRun{Started: 1798506123456, Check: "lint", Transition: "edit", End: change.ShellExited{Code: 0}, DurationMS: 12}},
		{name: "when ParseHappening with a run that ended by a signal then returns what Tell told", told: change.Told{Kind: "check-run", Body: jsontext.Value(`{"started-at":"2026-12-29T01:02:03.000Z","check":"lint","transition":"task","outcome":{"signal":9},"duration-ms":0}`)}, want: change.CheckRun{Started: 1798506123000, Check: "lint", Transition: "task", End: change.ShellKilled{Signal: 9}}},
		{name: "when ParseHappening with a run of a check of an empty name then returns what Tell told with that name", told: change.Told{Kind: "check-run", Body: jsontext.Value(`{"started-at":"1970-01-01T00:00:00.000Z","check":"","transition":"task","outcome":{"exit":1},"duration-ms":0}`)}, want: change.CheckRun{Transition: "task", End: change.ShellExited{Code: 1}}},
		{name: "when ParseHappening with a state entered at a known time then returns what Tell told with both times", told: change.Told{Kind: "state-entry", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","state":"Editing","entered-at":"2026-12-29T01:02:03.000Z"}`)}, want: change.StateEntry{State: "Editing", Seen: 1798506123456, Entered: change.EnteredAt(1798506123000)}},
		{name: "when ParseHappening with a state entered at an unknown time then returns what Tell told without that time", told: change.Told{Kind: "state-entry", Body: jsontext.Value(`{"seen-at":"1970-01-01T00:00:00.000Z","state":"Merged"}`)}, want: change.StateEntry{State: "Merged", Entered: change.OnlySeen{}}},
		{name: "when ParseHappening with tokens with all they can tell then returns what Tell told", told: change.Told{Kind: "token-usage", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","state":"AgentReview","model":"claude-opus-4-5","used-by":"subagent","tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"parts":{"cache-creation-5m":0,"cache-creation-1h":2,"thinking":3}}`)}, want: change.TokenUsage{Seen: 1798506123456, Attribution: change.Attribution{State: change.InState{Name: "AgentReview"}, Model: change.NamedModel{Name: "claude-opus-4-5"}, UsedBy: change.UsedBySubagent}, Tokens: change.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, Parts: change.Parts{CacheCreation5m: new(change.Tally(0)), CacheCreation1h: new(change.Tally(2)), Thinking: new(change.Tally(3))}}},
		{name: "when ParseHappening with tokens whose state, model and parts are not known then returns what Tell told without them", told: change.Told{Kind: "token-usage", Body: jsontext.Value(`{"seen-at":"1970-01-01T00:00:00.000Z","used-by":"agent","tokens":{"input":1,"cache-creation":0,"cache-read":0,"output":0}}`)}, want: change.TokenUsage{Attribution: change.Attribution{State: change.InUntoldState{}, Model: change.UnnamedModel{}, UsedBy: change.UsedByAgent}, Tokens: change.Tokens{Input: 1}}},
		{name: "when ParseHappening with tokens that tell one part then returns what Tell told with that part alone", told: change.Told{Kind: "token-usage", Body: jsontext.Value(`{"seen-at":"1970-01-01T00:00:00.000Z","used-by":"agent","tokens":{"input":1,"cache-creation":0,"cache-read":0,"output":0},"parts":{"thinking":0}}`)}, want: change.TokenUsage{Attribution: change.Attribution{State: change.InUntoldState{}, Model: change.UnnamedModel{}, UsedBy: change.UsedByAgent}, Tokens: change.Tokens{Input: 1}, Parts: change.Parts{Thinking: new(change.Tally(0))}}},
		{name: "when ParseHappening with a review with findings then returns what Tell told with what is known of each", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"2026-12-29T01:02:03.456Z","review":2,"policies":["functions","tests"],"findings":[{"id":1,"severity":"must","policy":"tests"},{"id":2,"severity":"must","policy":"tests","repeats":3},{"id":3,"severity":"must","policy":"functions","repeats":1,"kept":true},{"id":4,"severity":"task"}]}`)}, want: change.RecordedReview{At: 1798506123456, Review: 2, Outline: change.ReviewOutline{Policies: change.MarkedPolicies{"functions", "tests"}, Findings: []change.FindingOutline{change.MustOutline{ID: 1, Policy: "tests", Repeats: change.RepeatsNothing{}}, change.MustOutline{ID: 2, Policy: "tests", Repeats: change.RepeatsUndisputed(3)}, change.MustOutline{ID: 3, Policy: "functions", Repeats: change.RepeatsDisputed(1)}, change.LesserOutline{ID: 4, Severity: "task"}}}}},
		{name: "when ParseHappening with a review with no finding and no policy then returns what Tell told with both empty", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"policies":[],"findings":[]}`)}, want: change.RecordedReview{Outline: change.ReviewOutline{Policies: change.MarkedPolicies{}, Findings: []change.FindingOutline{}}}},
		{name: "when ParseHappening with a review whose policies are not known then returns what Tell told without them", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"findings":[]}`)}, want: change.RecordedReview{Outline: change.ReviewOutline{Policies: change.UntoldPolicies{}, Findings: []change.FindingOutline{}}}},
		{name: "when ParseHappening with a finding accepted then returns what Tell told", told: change.Told{Kind: "finding-settlement", Body: jsontext.Value(`{"recorded-at":"2026-12-29T01:02:03.456Z","review":1,"finding":2,"resolution":"accepted"}`)}, want: change.SettledFinding{At: 1798506123456, Review: 1, Resolution: change.Resolution{ID: 2, Settlement: change.Accepted{}}}},
		{name: "when ParseHappening with a finding declined then returns what Tell told", told: change.Told{Kind: "finding-settlement", Body: jsontext.Value(`{"recorded-at":"2026-12-29T01:02:03.456Z","review":0,"finding":1,"resolution":"declined"}`)}, want: change.SettledFinding{At: 1798506123456, Review: 0, Resolution: change.Resolution{ID: 1, Settlement: change.Declined{}}}},
		{name: "when ParseHappening with a dispute then returns what Tell told", told: change.Told{Kind: "finding-dispute", Body: jsontext.Value(`{"recorded-at":"2026-12-29T01:02:03.456Z","review":1,"finding":2}`)}, want: change.DisputedFinding{At: 1798506123456, Review: 1, ID: 2}},
		{name: "when ParseHappening with a comment then returns what Tell told", told: change.Told{Kind: "thread-entry", Body: jsontext.Value(`{"recorded-at":"2026-12-29T01:02:03.456Z","review":2,"thread":3,"entry":1,"kind":"comment"}`)}, want: change.ThreadTrace{At: 1798506123456, Review: 2, Thread: 3, Entry: change.CommentOutline{}}},
		{name: "when ParseHappening with a reply that gives a policy then returns what Tell told", told: change.Told{Kind: "thread-entry", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"thread":1,"entry":2,"kind":"reply","severity":"must","shift-right":true,"policy":"tests"}`)}, want: change.ThreadTrace{Thread: 1, Entry: change.TurnOutline{Position: 2, Kind: change.TurnReply, Severity: change.MustGiven{Policy: change.PolicyID("tests")}, ShiftRight: change.ShiftedRight{}}}},
		{name: "when ParseHappening with a resolution of a lesser severity then returns what Tell told", told: change.Told{Kind: "thread-entry", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"thread":1,"entry":4,"kind":"resolution","severity":"nit","shift-right":false}`)}, want: change.ThreadTrace{Thread: 1, Entry: change.TurnOutline{Position: 4, Kind: change.TurnResolution, Severity: change.LesserSeverity("nit"), ShiftRight: change.NotShiftedRight{}}}},
		{name: "when ParseHappening with a run of a workflow whose names JSON would escape then returns what Tell told", told: change.Told{Kind: "workflow-run", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","started-at":"2026-12-29T01:00:00.001Z","workflow":"b\"u'i\\ld","event":"push","run":50000000001,"conclusion":"timed_out","created-at":"2026-12-29T00:59:59.000Z","updated-at":"2026-12-29T01:01:00.000Z"}`)}, want: change.WorkflowRun{Seen: 1798506123456, CompleteAttempt: change.CompleteAttempt{AttemptID: change.AttemptID{Run: 50000000001, Started: 1798506000001}, Workflow: `b"u'i\ld`, Event: "push", Conclusion: "timed_out", Created: 1798505999000, Updated: 1798506060000}}},
		{name: "when ParseHappening with a merge found then returns what Tell told without reviewers", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":4711,"changed-lines":{"added":2,"deleted":1},"approval":{"by":"human"},"opened-at":"2026-12-29T01:00:00.000Z"}`)}, want: change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Seen: 1798506123456, Number: 4711, Opened: 1798506000000, Approval: change.ApprovedByHuman{}, Merging: change.MergeFound{}}, Lines: change.ChangedLines{Added: 2, Deleted: 1}}},
		{name: "when ParseHappening with a merge made with no reviewer then returns what Tell told with 0 of them", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":4711,"changed-lines":{"added":2,"deleted":1},"approval":{"by":"rule","rules":["a","b"]},"opened-at":"2026-12-29T01:00:00.000Z","reviewers":0}`)}, want: change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Seen: 1798506123456, Number: 4711, Opened: 1798506000000, Approval: change.ApprovedByRule{Rules: []string{"a", "b"}}, Merging: change.MergeMade{Approvals: change.NoReviewers{}}}, Lines: change.ChangedLines{Added: 2, Deleted: 1}}},
		{name: "when ParseHappening with a merge made with reviewers then returns what Tell told with the last approval", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":4711,"changed-lines":{"added":2,"deleted":1},"approval":{"by":"rule"},"opened-at":"2026-12-29T01:00:00.000Z","reviewers":2,"reviewed-at":"2026-12-29T01:01:00.000Z"}`)}, want: change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Seen: 1798506123456, Number: 4711, Opened: 1798506000000, Approval: change.ApprovedByRule{}, Merging: change.MergeMade{Approvals: change.AllApproved{Reviewers: 2, Last: 1798506060000}}}, Lines: change.ChangedLines{Added: 2, Deleted: 1}}},
		{name: "when ParseHappening with a merge whose approver is not known then returns what Tell told without the approval", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":4711,"changed-lines":{"added":2,"deleted":1},"opened-at":"2026-12-29T01:00:00.000Z"}`)}, want: change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Seen: 1798506123456, Number: 4711, Opened: 1798506000000, Approval: change.ApprovedByUnknown{}, Merging: change.MergeFound{}}, Lines: change.ChangedLines{Added: 2, Deleted: 1}}},
		{name: "when ParseHappening with a version with files of every kind then returns what Tell told with the digest of each", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","aoni":"1.2.3","settings":"3218acf57e578d8a","rules":{"no-todo":"3218acf57e578d8a"},"checks":{"lint":"3218acf57e578d8a","test":"3218acf57e578d8a"},"policies":{}}`)}, want: change.ProcessVersion{Seen: 1798506123456, Version: change.Version{Aoni: "1.2.3", Settings: change.Digest("3218acf57e578d8a"), Rules: change.FileDigests{"no-todo": change.Digest("3218acf57e578d8a")}, Checks: change.FileDigests{"lint": change.Digest("3218acf57e578d8a"), "test": change.Digest("3218acf57e578d8a")}, Policies: change.FileDigests{}}}},
		{name: "when ParseHappening with a version with files and a directory that could not be read then returns what Tell told with null for each", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","aoni":"1.2.3","settings":null,"rules":null,"checks":{},"policies":{"errors":null,"naming":"3218acf57e578d8a"}}`)}, want: change.ProcessVersion{Seen: 1798506123456, Version: change.Version{Aoni: "1.2.3", Settings: change.Undigested{}, Rules: change.Unlistable{}, Checks: change.FileDigests{}, Policies: change.FileDigests{"errors": change.Undigested{}, "naming": change.Digest("3218acf57e578d8a")}}}},
		{name: "when ParseHappening with a version with no settings then returns what Tell told without them", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","aoni":"1.2.3","rules":{},"checks":{},"policies":{}}`)}, want: change.ProcessVersion{Seen: 1798506123456, Version: change.Version{Aoni: "1.2.3", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.FileDigests{}, Policies: change.FileDigests{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := change.ParseHappening(tt.told.Kind, tt.told.Body)
			told, tellErr := change.Tell(tt.want)

			if !reflect.DeepEqual(got, tt.want) || !reflect.DeepEqual(told, tt.told) || err != nil || tellErr != nil {
				t.Errorf("got %+v, %v, told as %s, %v, want %+v, told as %s", got, err, told, tellErr, tt.want, tt.told)
			}
		})
	}
}

func TestParseHappeningOfNone(t *testing.T) {
	tests := []struct {
		name string
		told change.Told
	}{
		{name: "when ParseHappening with no JSON then returns an error", told: change.Told{Kind: "state-entry", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with a run of a check that is no JSON then returns an error", told: change.Told{Kind: "check-run", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with tokens that is no JSON then returns an error", told: change.Told{Kind: "token-usage", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with a review that is no JSON then returns an error", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with a settlement that is no JSON then returns an error", told: change.Told{Kind: "finding-settlement", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with a dispute that is no JSON then returns an error", told: change.Told{Kind: "finding-dispute", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with an entry of a thread that is no JSON then returns an error", told: change.Told{Kind: "thread-entry", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with a run of a workflow that is no JSON then returns an error", told: change.Told{Kind: "workflow-run", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with no known type then returns an error", told: change.Told{Kind: "tokens", Body: jsontext.Value(`{}`)}},
		{name: "when ParseHappening with no type then returns an error", told: change.Told{Body: jsontext.Value(`{}`)}},
		{name: "when ParseHappening with a time that is none then returns an error", told: change.Told{Kind: "state-entry", Body: jsontext.Value(`{"seen-at":"yesterday","state":"Editing"}`)}},
		{name: "when ParseHappening with a run that does not tell how it ended then returns an error", told: change.Told{Kind: "check-run", Body: jsontext.Value(`{"started-at":"1970-01-01T00:00:00.000Z","check":"lint","transition":"edit","duration-ms":0}`)}},
		{name: "when ParseHappening with a run that ended by an unknown word then returns an error", told: change.Told{Kind: "check-run", Body: jsontext.Value(`{"started-at":"1970-01-01T00:00:00.000Z","check":"lint","transition":"edit","outcome":{"timeout":5},"duration-ms":0}`)}},
		{name: "when ParseHappening with a run that ended by an exit and a signal then returns an error", told: change.Told{Kind: "check-run", Body: jsontext.Value(`{"started-at":"1970-01-01T00:00:00.000Z","check":"lint","transition":"edit","outcome":{"exit":0,"signal":9},"duration-ms":0}`)}},
		{name: "when ParseHappening with a run of no check then returns an error", told: change.Told{Kind: "check-run", Body: jsontext.Value(`{"started-at":"1970-01-01T00:00:00.000Z","transition":"edit","outcome":{"exit":0},"duration-ms":0}`)}},
		{name: "when ParseHappening with a run at no known transition then returns an error", told: change.Told{Kind: "check-run", Body: jsontext.Value(`{"started-at":"1970-01-01T00:00:00.000Z","check":"lint","transition":"commit","outcome":{"exit":0},"duration-ms":0}`)}},
		{name: "when ParseHappening with an entry of no state then returns an error", told: change.Told{Kind: "state-entry", Body: jsontext.Value(`{"seen-at":"1970-01-01T00:00:00.000Z"}`)}},
		{name: "when ParseHappening with a state seen at no time then returns an error", told: change.Told{Kind: "state-entry", Body: jsontext.Value(`{"state":"Editing"}`)}},
		{name: "when ParseHappening with tokens used by an unknown word then returns an error", told: change.Told{Kind: "token-usage", Body: jsontext.Value(`{"seen-at":"1970-01-01T00:00:00.000Z","used-by":"nobody","tokens":{"input":1}}`)}},
		{name: "when ParseHappening with tokens that do not tell who used them then returns an error", told: change.Told{Kind: "token-usage", Body: jsontext.Value(`{"seen-at":"1970-01-01T00:00:00.000Z","tokens":{"input":1}}`)}},
		{name: "when ParseHappening with tokens that tell no number then returns an error", told: change.Told{Kind: "token-usage", Body: jsontext.Value(`{"seen-at":"1970-01-01T00:00:00.000Z","used-by":"agent"}`)}},
		{name: "when ParseHappening with a review that does not tell its findings then returns an error", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"policies":[]}`)}},
		{name: "when ParseHappening with a review whose findings are no list then returns an error", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"findings":1}`)}},
		{name: "when ParseHappening with a review with a finding of no known severity then returns an error", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"findings":[{"id":1}]}`)}},
		{name: "when ParseHappening with a review with a finding without an id then returns an error", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"findings":[{"severity":"task"}]}`)}},
		{name: "when ParseHappening with a review with a finding that repeats the finding 0 then returns an error", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"findings":[{"id":1,"severity":"must","policy":"tests","repeats":0}]}`)}},
		{name: "when ParseHappening with a review of an empty policy then returns an error", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"policies":["tests",""],"findings":[]}`)}},
		{name: "when ParseHappening with a review of a negative index then returns an error", told: change.Told{Kind: "agent-review", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":-1,"findings":[]}`)}},
		{name: "when ParseHappening with a settlement of no known resolution then returns an error", told: change.Told{Kind: "finding-settlement", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"finding":1,"resolution":"fixed"}`)}},
		{name: "when ParseHappening with a settlement of the finding 0 then returns an error", told: change.Told{Kind: "finding-settlement", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"finding":0,"resolution":"accepted"}`)}},
		{name: "when ParseHappening with a settlement in a review of a negative index then returns an error", told: change.Told{Kind: "finding-settlement", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":-1,"finding":1,"resolution":"accepted"}`)}},
		{name: "when ParseHappening with a dispute of the finding 0 then returns an error", told: change.Told{Kind: "finding-dispute", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"finding":0}`)}},
		{name: "when ParseHappening with a dispute in a review of a negative index then returns an error", told: change.Told{Kind: "finding-dispute", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":-1,"finding":1}`)}},
		{name: "when ParseHappening with an entry of a negative review then returns an error", told: change.Told{Kind: "thread-entry", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":-1,"thread":1,"entry":1,"kind":"comment"}`)}},
		{name: "when ParseHappening with an entry of the thread 0 then returns an error", told: change.Told{Kind: "thread-entry", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"thread":0,"entry":1,"kind":"comment"}`)}},
		{name: "when ParseHappening with an entry of an unknown kind then returns an error", told: change.Told{Kind: "thread-entry", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"thread":1,"entry":2,"kind":"filing"}`)}},
		{name: "when ParseHappening with an entry that tells nothing of it then returns an error", told: change.Told{Kind: "thread-entry", Body: jsontext.Value(`{"recorded-at":"1970-01-01T00:00:00.000Z","review":0,"thread":1}`)}},
		{name: "when ParseHappening with a run of a workflow that was not seen then returns an error", told: change.Told{Kind: "workflow-run", Body: jsontext.Value(`{"started-at":"2026-12-29T01:00:00.000Z","workflow":"build","event":"push","run":1,"conclusion":"success","created-at":"2026-12-29T01:00:00.000Z","updated-at":"2026-12-29T01:00:00.000Z"}`)}},
		{name: "when ParseHappening with a run of a workflow without its number then returns an error", told: change.Told{Kind: "workflow-run", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:00:00.000Z","started-at":"2026-12-29T01:00:00.000Z","workflow":"build","event":"push","conclusion":"success","created-at":"2026-12-29T01:00:00.000Z","updated-at":"2026-12-29T01:00:00.000Z"}`)}},
		{name: "when ParseHappening with a merge that is no JSON then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with a merge of no pull request then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","changed-lines":{"added":2,"deleted":1},"opened-at":"2026-12-29T01:00:00.000Z"}`)}},
		{name: "when ParseHappening with a merge that was not seen then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"pull-request":1,"changed-lines":{"added":2,"deleted":1},"opened-at":"2026-12-29T01:00:00.000Z"}`)}},
		{name: "when ParseHappening with a merge of no known size then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":1,"opened-at":"2026-12-29T01:00:00.000Z"}`)}},
		{name: "when ParseHappening with a merge of a pull request that was not opened then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":1,"changed-lines":{"added":2,"deleted":1}}`)}},
		{name: "when ParseHappening with a merge of a negative number of lines then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":4711,"changed-lines":{"added":-2,"deleted":1},"opened-at":"2026-12-29T01:00:00.000Z"}`)}},
		{name: "when ParseHappening with a merge approved by an unknown word then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":4711,"changed-lines":{"added":2,"deleted":1},"approval":{"by":"nobody"},"opened-at":"2026-12-29T01:00:00.000Z"}`)}},
		{name: "when ParseHappening with a merge with reviewers and no time of the last approval then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":4711,"changed-lines":{"added":2,"deleted":1},"opened-at":"2026-12-29T01:00:00.000Z","reviewers":1}`)}},
		{name: "when ParseHappening with a merge with no reviewer and a time of the last approval then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":4711,"changed-lines":{"added":2,"deleted":1},"opened-at":"2026-12-29T01:00:00.000Z","reviewers":0,"reviewed-at":"2026-12-29T01:01:00.000Z"}`)}},
		{name: "when ParseHappening with a merge with a time of the last approval and no number of reviewers then returns an error", told: change.Told{Kind: "change-merge", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","pull-request":4711,"changed-lines":{"added":2,"deleted":1},"opened-at":"2026-12-29T01:00:00.000Z","reviewed-at":"2026-12-29T01:01:00.000Z"}`)}},
		{name: "when ParseHappening with a version that is no JSON then returns an error", told: change.Told{Kind: "process-version", Body: jsontext.Value(`not JSON`)}},
		{name: "when ParseHappening with a version that was not seen then returns an error", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"aoni":"1.2.3","rules":{},"checks":{},"policies":{}}`)}},
		{name: "when ParseHappening with a version of no aoni then returns an error", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","rules":{},"checks":{},"policies":{}}`)}},
		{name: "when ParseHappening with a version that does not tell its rules then returns an error", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","aoni":"1.2.3","checks":{},"policies":{}}`)}},
		{name: "when ParseHappening with a version that does not tell its checks then returns an error", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","aoni":"1.2.3","rules":{},"policies":{}}`)}},
		{name: "when ParseHappening with a version that does not tell its policies then returns an error", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","aoni":"1.2.3","rules":{},"checks":{}}`)}},
		{name: "when ParseHappening with a version whose settings have no digest then returns an error", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","aoni":"1.2.3","settings":3,"rules":{},"checks":{},"policies":{}}`)}},
		{name: "when ParseHappening with a version whose digest is too short then returns an error", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","aoni":"1.2.3","rules":{},"checks":{},"policies":{"naming":"3218"}}`)}},
		{name: "when ParseHappening with a version whose digest is in upper case then returns an error", told: change.Told{Kind: "process-version", Body: jsontext.Value(`{"seen-at":"2026-12-29T01:02:03.456Z","aoni":"1.2.3","settings":"3218ACF57E578D8A","rules":{},"checks":{},"policies":{}}`)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := change.ParseHappening(tt.told.Kind, tt.told.Body); got != nil || err == nil {
				t.Errorf("got %+v, %v, want nothing and an error", got, err)
			}
		})
	}
}

func TestTellLaws(t *testing.T) {
	tests := []struct {
		name  string
		scale float64
		law   any
	}{
		{name: "when Tell with anything the parses of aoni make then returns what ParseHappening reads back as the same", scale: 20, law: func(name string, picks [6]uint8, status uint16, id int8, at int64, seconds uint32, nanoseconds uint64, took time.Duration, tally uint32) bool {
			names := []string{"", "tests", "unit-tests", "l\xffnt", `b"u'i\ld`, "<&>\u2028\x00", name}
			pick := func(place int) string { return names[int(picks[place])%len(names)] }
			clock := time.Unix(0, int64(nanoseconds>>1))
			instant := change.Instant(clock.UnixMilli())
			made := []change.Happening{}
			run, err := change.ParseCheckRun(pick(1), []change.Transition{change.OnEdit, change.OnTask, change.OnPR, change.OnMilestone}[picks[2]%4], change.ParseExited(syscall.WaitStatus(status), nil, clock, took))
			if err == nil {
				made = append(made, run)
			}
			found, foundErr := change.ParseFound(change.Settled{State: []change.State{change.Scoping{Agreeing: change.FirstScope{}}, change.Merged{}}[picks[2]%2]}, change.Known{At: []int64{at, int64(seconds)}[picks[3]%2]}, clock)
			moves, moveErr := change.ParseMoves(change.Editing{}, func() (change.State, error) { return change.AgentReview{}, nil }, clock)
			for _, entry := range found {
				made = append(made, change.StateEntry(entry))
			}
			for _, move := range moves {
				made = append(made, move)
			}
			policies, policiesErr := change.ParsePolicies([]change.PolicyFile{{Name: pick(1), Content: []byte("review = true\ntext = 't'\n")}})
			reading := []change.PolicyReading{change.PoliciesRead{Policies: policies}, change.PoliciesUnread{Err: policiesErr}}[picks[3]%2]
			outline, outlineErr := change.ParseReviewOutline(change.Review{Findings: []change.Finding{change.Must{Policy: change.Word(pick(4)), Repeats: []change.Repetition{change.RepeatsNothing{}, change.RepeatsDisputed(1), change.RepeatsUndisputed(2)}[picks[5]%3]}, change.Task{}, change.Imo{}, change.Nit{}}}, reading)
			resolution, resolutionErr := change.ParseResolution(fmt.Appendf(nil, `{"id":%d,"resolution":%q}`, id, []string{"accepted", "declined"}[picks[2]%2]))
			given := change.Classification{Severity: []change.Reading{change.Unread{}, change.ReadAsMust{Policy: change.NoPolicy{}}, change.ReadAsMust{Policy: change.NamedPolicy{Name: change.Word(pick(4))}}, change.ReadAsTask{}, change.ReadAsImo{}, change.ReadAsNit{}}[picks[5]%6], ShiftRight: []change.ShiftRight{change.Unmarked{}, change.ShiftedRight{}, change.NotShiftedRight{}}[picks[2]%3]}
			turn := change.ParseTurnOutline(change.EntryIndex(picks[2]), []change.Turn{change.Reply{Classification: given}, change.ThreadAnswer{Classification: given}, change.Resolve{Classification: given}}[picks[3]%3], func() change.PolicyReading { return reading })
			line, lineErr := json.Marshal(map[string]any{"message": map[string]any{"id": "m", "model": pick(4), "usage": map[string]any{"input_tokens": tally, "output_tokens_details": map[string]any{"thinking_tokens": tally}}}})
			_, uses, _ := change.Offsets{}.Read(change.NamedTranscript{Path: pick(5)}, change.Transcripts{"": append(line, '\n')})
			made = append(made, change.TokenReading{Seen: instant, Uses: uses}.Happenings(change.Course{})...)
			made = append(made, change.ThreadTrace{At: instant, Review: change.ReviewIndex(picks[4]), Thread: 1, Entry: change.CommentOutline{}}, change.ThreadTrace{At: instant, Thread: 1, Entry: turn})
			if outlineErr == nil {
				made = append(made, change.RecordedReview{At: instant, Review: change.ReviewIndex(picks[4]), Outline: outline})
			}
			if resolutionErr == nil {
				made = append(made, change.SettledFinding{At: instant, Resolution: resolution}, change.DisputedFinding{At: instant, ID: resolution.ID})
			}
			runs, runsErr := json.Marshal([]map[string]any{{"workflowName": pick(1), "headSha": "c", "status": "completed", "conclusion": []string{"success", "timed_out"}[picks[2]%2], "event": pick(4), "databaseId": id, "createdAt": instant, "startedAt": instant, "updatedAt": instant}})
			made = append(made, change.AttemptsSeen{At: instant, Attempts: change.ParseAttempts([]change.WorkflowName{change.WorkflowName(pick(1))}, []change.CommitID{"c"}, runs).Complete}.Happenings(change.Course{})...)
			approval, approvalErr := json.Marshal(map[string]any{"by": "rule", "rules": []string{"r" + pick(4)}})
			var approved change.RecordedApproval
			approvedErr := json.Unmarshal([][]byte{approval, []byte(`{"by":"human"}`), []byte(`{}`)}[picks[2]%3], &approved)
			reviews := []map[string]any{}
			for reviewer := range picks[3] % 3 {
				reviews = append(reviews, map[string]any{"user": map[string]any{"login": strconv.Itoa(int(reviewer))}, "state": "APPROVED", "commit_id": "0123456789abcdef0123456789abcdef01234567", "submitted_at": instant})
			}
			list, listErr := json.Marshal(reviews)
			reviewers, reviewersErr := change.ParseReviewers("", nil, change.HeadOnward{Head: "0123456789abcdef0123456789abcdef01234567"}, list)
			lines, linesErr := change.ParseChangedLines(fmt.Sprintf("%d\t%d\tgreeting", picks[4], picks[5]))
			for _, decision := range []change.Decision{change.FoundMerged{Number: change.PullRequestNumber(id), Opened: instant, By: approved.By}, change.MergeNow{Number: change.PullRequestNumber(id), Opened: instant, Approvals: reviewers.(change.ReviewersApproved).Approvals, By: approved.By}} {
				_, _, merges, err := decision.Settle("", func() (change.Settings, error) { return change.Settings{}, nil }, func() time.Time { return clock }, func(change.PullRequestNumber, change.MergeMethod) error { return nil })
				if err != nil {
					return false
				}
				for _, merge := range merges {
					made = append(made, change.ChangeMerge{PullRequestMerge: merge, Lines: lines})
				}
			}
			files := change.DirectoryListed{{Name: "a" + pick(1), Reading: change.FileContent(name)}, {Name: "b" + pick(2), Reading: change.FileUnread{}}}
			for _, process := range []change.ProcessFiles{
				{Settings: change.NoFile{}, Rules: files, Checks: change.DirectoryListed{}, Policies: change.DirectoryUnlisted{}},
				{Settings: change.FileContent(name), Rules: change.DirectoryUnlisted{}, Checks: files[:1], Policies: files},
				{Settings: change.FileUnread{}, Rules: change.DirectoryListed{}, Checks: files, Policies: files[1:]},
			} {
				if version, err := change.ParseProcessVersion(strconv.Itoa(int(id)), process, instant); err == nil {
					made = append(made, version)
				}
			}
			for _, what := range made {
				told, err := change.Tell(what)
				got, readErr := change.ParseHappening(told.Kind, told.Body)
				if err != nil || readErr != nil || !reflect.DeepEqual(got, what) {
					return false
				}
			}
			return errors.Join(lineErr, runsErr, moveErr, approvalErr, approvedErr, listErr, reviewersErr, linesErr) == nil && (foundErr == nil || picks[3]%2 == 0)
		}},
		{name: "when Tell with the kinds of a course alone then returns the course that all of them give", scale: 1, law: func(picks []uint8) bool {
			var all, ofCourse []change.Event
			for index, pick := range picks {
				what := []change.Happening{
					change.StateEntry{State: "Editing", Entered: change.OnlySeen{}},
					change.StateEntry{State: "PR", Entered: change.EnteredAt(1)},
					change.CheckRun{Transition: change.OnEdit, End: change.ShellExited{}},
					change.TokenUsage{Attribution: change.Attribution{State: change.InUntoldState{}, Model: change.UnnamedModel{}, UsedBy: change.UsedByAgent}},
					change.DisputedFinding{ID: 1},
					change.SettledFinding{Resolution: change.Resolution{ID: 1, Settlement: change.Accepted{}}},
					change.RecordedReview{Outline: change.ReviewOutline{Policies: change.UntoldPolicies{}}},
					change.ThreadTrace{Thread: 1, Entry: change.CommentOutline{}},
					change.WorkflowRun{CompleteAttempt: change.CompleteAttempt{AttemptID: change.AttemptID{Run: 1, Started: 1}, Workflow: "build", Event: "push", Conclusion: "success", Created: 1, Updated: 1}},
					change.WorkflowRun{CompleteAttempt: change.CompleteAttempt{AttemptID: change.AttemptID{Run: 2, Started: 1}, Workflow: "build", Event: "push", Conclusion: "success", Created: 1, Updated: 1}},
					change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Number: 1, Approval: change.ApprovedByHuman{}, Merging: change.MergeFound{}}},
					change.ChangeMerge{PullRequestMerge: change.PullRequestMerge{Number: 1, Approval: change.ApprovedByHuman{}, Merging: change.MergeMade{Approvals: change.NoReviewers{}}}},
					change.ProcessVersion{Version: change.Version{Aoni: "dev", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.Unlistable{}, Policies: change.FileDigests{}}},
					change.ProcessVersion{Version: change.Version{Aoni: "1.2.3", Settings: change.NoSettings{}, Rules: change.FileDigests{}, Checks: change.Unlistable{}, Policies: change.FileDigests{}}},
				}[int(pick)%14]
				event := change.Event{ID: change.EventID(strconv.Itoa(index)), What: what}
				told, err := change.Tell(what)
				if err != nil {
					return false
				}
				all = append(all, event)
				if told.Kind == change.KindStateEntry || told.Kind == change.KindWorkflowRun || told.Kind == change.KindChangeMerge || told.Kind == change.KindProcessVersion {
					ofCourse = append(ofCourse, event)
				}
			}
			return reflect.DeepEqual(change.ParseHistory(all).Courses[change.ChangeName{}], change.ParseHistory(ofCourse).Courses[change.ChangeName{}])
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.law, &quick.Config{MaxCountScale: tt.scale}); err != nil {
				t.Error(err)
			}
		})
	}
}
