//go:build small

package change

import (
	"cmp"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestMarshalText(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  string
	}{
		{name: "when MarshalText with Scoping then returns its name", state: Scoping{}, want: "Scoping"},
		{name: "when MarshalText with Editing then returns its name", state: Editing{}, want: "Editing"},
		{name: "when MarshalText with Asking from Editing then returns its own name", state: Asking{From: FromEditing{}}, want: "Asking"},
		{name: "when MarshalText with AgentReview then returns its name", state: AgentReview{}, want: "AgentReview"},
		{name: "when MarshalText with HumanReview then returns its name", state: HumanReview{}, want: "HumanReview"},
		{name: "when MarshalText with PR then returns its name", state: PR{Approval: Approval{Tree: "t"}}, want: "PR"},
		{name: "when MarshalText with Merged then returns its name", state: Merged{}, want: "Merged"},
		{name: "when MarshalText with Stuck then returns its name", state: Stuck{}, want: "Stuck"},
		{name: "when MarshalText with Abandoned then returns its name", state: Abandoned{}, want: "Abandoned"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.state.MarshalText()

			if err != nil || string(got) != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name string
		from AskedFrom
		want string
	}{
		{name: "when String with FromScoping then returns the name of Scoping", from: FromScoping{}, want: "Scoping"},
		{name: "when String with FromEditing then returns the name of Editing", from: FromEditing{}, want: "Editing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.from.String()

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReview(t *testing.T) {
	tests := []struct {
		name     string
		from     AskedFrom
		last     Verdict
		next     ReviewIndex
		latest   Latest
		counting Counting
		seen     Saw
		want     State
		wantErr  error
	}{
		{name: "when Review with FromEditing and no review yet then returns AgentReview with the next review", from: FromEditing{}, last: Unreviewed{}, next: 2, latest: FirstRound{}, want: AgentReview{Review: 2, Awaiting: Unreviewed{}, Latest: FirstRound{}}},
		{name: "when Review with FromEditing and the last review sending the work back then returns AgentReview with the next review", from: FromEditing{Round: 1}, last: SentBack{}, next: 1, latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Unkept{}, Convergence: Converging{}}, want: AgentReview{Review: 1, Awaiting: Unreviewed{}, Latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Unkept{}, Convergence: Converging{}}}},
		{name: "when Review with FromEditing and findings to settle then returns AgentReview awaiting their settlement before the next review", from: FromEditing{Round: 1}, last: Unsettled{Listed: []Listed{{ID: 1, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}}, next: 3, latest: FirstRound{}, want: AgentReview{Review: 3, Awaiting: Unsettled{Listed: []Listed{{ID: 1, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}}, Latest: FirstRound{}}},
		{name: "when Review with FromEditing and the reviews counted since the latest direction then returns AgentReview counting them", from: FromEditing{Round: 2}, last: SentBack{}, next: 2, latest: FirstRound{}, counting: Counting{Direction: 1, Reviews: []Review{{Findings: []Finding{Nit{Fix: "f"}}}}}, want: AgentReview{Review: 2, Awaiting: Unreviewed{}, Latest: FirstRound{}, Counting: Counting{Direction: 1, Reviews: []Review{{Findings: []Finding{Nit{Fix: "f"}}}}}}},
		{name: "when Review with FromEditing and a clean review unapproved then returns HumanReview of the last review with the skip agreed", from: FromEditing{Skip: Skipped{}}, last: Clean{Review: 1, Saw: Unkept{}, Threads: UnopenedThreads{Discussions: Discussions{}}}, next: 2, seen: Unkept{}, want: HumanReview{Review: 1, Skip: Skipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when Review with FromEditing and a clean review unapproved then returns HumanReview of the change from the tree seen before to the tree of the review", from: FromEditing{Skip: Unskipped{}}, last: Clean{Review: 2, Saw: Kept{Tree: "0000000000000000000000000000000000000001"}, Threads: UnopenedThreads{Discussions: Discussions{}}}, next: 3, seen: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, want: HumanReview{Review: 2, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, To: Kept{Tree: "0000000000000000000000000000000000000001"}}}},
		{name: "when Review with FromEditing and a clean review unapproved then returns HumanReview with the next direction", from: FromEditing{Skip: Unskipped{}}, last: Clean{Review: 1, Saw: Unkept{}, Threads: OpenThreads{Discussions: Discussions{ResolvedThread{}}}}, next: 2, counting: Counting{Direction: 3}, seen: Unkept{}, want: HumanReview{Review: 1, Skip: Unskipped{}, Direction: 3, Threads: OpenThreads{Discussions: Discussions{ResolvedThread{}}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when Review with FromEditing and a clean review approved then returns PR with the approval", from: FromEditing{}, last: Approved{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, next: 1, want: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Action: OpenPR{}}},
		{name: "when Review with FromEditing and no verdict then returns an error", from: FromEditing{}, last: nil, next: 1, wantErr: errors.New("the reviews in the ledger reach no verdict: <nil>")},
		{name: "when Review with FromScoping then returns an error", from: FromScoping{}, last: Unreviewed{}, next: 0, wantErr: errors.New("the ledger is broken: it records the work done before the scope was agreed")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.from.Review(tt.last, tt.next, tt.latest, tt.counting, tt.seen)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestSettleProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Settle with FromScoping then returns Scoping with the next question and the way its scope is agreed", property: func(next uint16) bool {
			got, err := FromScoping{Agreeing: Rescoped{Direction: 1}}.Settle(NextQuestion(next), Going{})
			return err == nil && got == Scoping{Next: NextQuestion(next), Agreeing: Rescoped{Direction: 1}}
		}},
		{name: "when Settle with FromEditing going then returns Editing with the next question and direction in its round", property: func(next uint16, round uint16, direction uint16) bool {
			got, err := FromEditing{Round: Round(round), Sent: Unsent{}}.Settle(NextQuestion(next), Going{Direction: NextDirection(direction)})
			return err == nil && got == Editing{Next: NextQuestion(next), Round: Round(round), Direction: NextDirection(direction), Sent: Unsent{}}
		}},
		{name: "when Settle with FromEditing going after a review that sent the change back then returns Editing carrying that review", property: func(next uint16, review uint16, policy string) bool {
			sent := SentBack{Review: ReviewIndex(review), Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: Word(policy), Repeats: RepeatsNothing{}}}}}}
			got, err := FromEditing{Sent: sent}.Settle(NextQuestion(next), Going{})
			return err == nil && reflect.DeepEqual(got, Editing{Next: NextQuestion(next), Sent: sent})
		}},
		{name: "when Settle with FromEditing stuck then returns Stuck awaiting its direction", property: func(next uint16, round uint16, direction uint16) bool {
			got, err := FromEditing{Round: Round(round)}.Settle(NextQuestion(next), Stuck{Direction: NextDirection(direction), Cause: FailedRuns{}})
			return err == nil && got == Stuck{Direction: NextDirection(direction), Cause: FailedRuns{}}
		}},
		{name: "when Settle with FromEditing abandoned then returns Abandoned", property: func(next uint16, round uint16) bool {
			got, err := FromEditing{Round: Round(round)}.Settle(NextQuestion(next), Abandoned{})
			return err == nil && got == Abandoned{}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSettle(t *testing.T) {
	tests := []struct {
		name    string
		from    AskedFrom
		next    NextQuestion
		halt    Halt
		wantErr error
	}{
		{name: "when Settle with FromScoping stuck then returns an error", from: FromScoping{}, next: 1, halt: Stuck{}, wantErr: errors.New("the ledger is broken: it records the change stuck before the scope was agreed")},
		{name: "when Settle with FromScoping abandoned then returns an error", from: FromScoping{}, next: 1, halt: Abandoned{}, wantErr: errors.New("the ledger is broken: it records the change abandoned before the scope was agreed")},
		{name: "when Settle with FromScoping and no halt then returns an error", from: FromScoping{}, halt: nil, wantErr: errors.New("the ledger reaches no halt: <nil>")},
		{name: "when Settle with FromEditing and no halt then returns an error", from: FromEditing{}, halt: nil, wantErr: errors.New("the ledger reaches no halt: <nil>")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.from.Settle(tt.next, tt.halt)

			if got != nil || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %v", got, err, tt.wantErr)
			}
		})
	}
}

func TestParseStateProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseState with as many answers as questions then returns Scoping with the next question after the answers", property: func(answers uint16) bool {
			got, err := ParseState(Facts{Decisions: func() LedgerRead {
				return Absent{}
			}, LegacyDone: func() Declaration {
				return Undeclared{}
			}, Declarations: func() Count {
				return Counted{}
			}, Questions: func() Count {
				return Counted{Entries: int(answers)}
			}, Answers: func() Count {
				return Counted{Entries: int(answers)}
			}, Stops: func() Count {
				return Counted{}
			}, Directions: func() Count {
				return Counted{}
			}, Reviews: func() Count {
				return Counted{}
			}}, nil)
			return err == nil && reflect.DeepEqual(got, Scoping{Next: NextQuestion(answers), Agreeing: FirstScope{}})
		}},
		{name: "when ParseState with one question more than answers then returns Asking with the open question after the answers", property: func(answers uint16) bool {
			got, err := ParseState(Facts{Decisions: func() LedgerRead {
				return Absent{}
			}, LegacyDone: func() Declaration {
				return Undeclared{}
			}, Declarations: func() Count {
				return Counted{}
			}, Questions: func() Count {
				return Counted{Entries: int(answers) + 1}
			}, Answers: func() Count {
				return Counted{Entries: int(answers)}
			}, Stops: func() Count {
				return Counted{}
			}, Directions: func() Count {
				return Counted{}
			}, Reviews: func() Count {
				return Counted{}
			}}, nil)
			return err == nil && reflect.DeepEqual(got, Asking{From: FromScoping{Agreeing: FirstScope{}}, Question: OpenQuestion(answers)})
		}},
		{name: "when ParseState with recorded decisions, the work declared done and as many answers as questions then returns AgentReview", property: func(answers uint16) bool {
			got, err := ParseState(Facts{Decisions: func() LedgerRead {
				return Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
			}, LegacyDone: func() Declaration {
				return Declared{}
			}, Declarations: func() Count {
				return Counted{}
			}, Questions: func() Count {
				return Counted{Entries: int(answers)}
			}, Answers: func() Count {
				return Counted{Entries: int(answers)}
			}, Stops: func() Count {
				return Counted{}
			}, Directions: func() Count {
				return Counted{}
			}, Reviews: func() Count {
				return Counted{}
			}}, nil)
			return err == nil && reflect.DeepEqual(got, AgentReview{Awaiting: Unreviewed{}, Latest: FirstRound{}, Counting: Counting{Reviews: []Review{}}})
		}},
		{name: "when ParseState with every review but the last sending the work back and every round declared done then returns AgentReview after the last review", property: func(sentBack uint8) bool {
			got, err := ParseState(Facts{Decisions: func() LedgerRead {
				return Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}
			}, LegacyDone: func() Declaration {
				return Undeclared{}
			}, Declarations: func() Count {
				return Counted{Entries: int(sentBack) + 1}
			}, Questions: func() Count {
				return Counted{}
			}, Answers: func() Count {
				return Counted{}
			}, Stops: func() Count {
				return Counted{}
			}, Directions: func() Count {
				return Counted{}
			}, Reviews: func() Count {
				return Counted{Entries: int(sentBack) + 1}
			}, Review: func(index ReviewIndex) LedgerRead {
				return map[bool]LedgerRead{
					true:  Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)},
					false: Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)},
				}[int(index) < int(sentBack)]
			}, Resolutions: func(ReviewIndex) Count {
				return Counted{}
			}, Dispute: func(ReviewIndex, FindingID) LedgerRead {
				return Absent{}
			}, Threads: func(ReviewIndex) Count {
				return Counted{}
			}}, nil)
			reviews := []Review{}
			for range sentBack {
				reviews = append(reviews, Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}})
			}
			reviews = append(reviews, Review{Findings: []Finding{Nit{Fix: "f"}}})
			return err == nil && reflect.DeepEqual(got, AgentReview{Review: ReviewIndex(sentBack) + 1, Awaiting: Unsettled{Review: ReviewIndex(sentBack), Listed: []Listed{{ID: 1, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}}, Latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Unkept{}, Convergence: Converging{}}, Counting: Counting{Reviews: reviews}})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseState(t *testing.T) {
	tests := []struct {
		name         string
		decisions    LedgerRead
		legacyDone   Declaration
		declarations Count
		asked        Count
		answered     Count
		stopped      Count
		directed     Count
		directions   []LedgerRead
		rescoped     map[NextDirection]LedgerRead
		stop         LedgerRead
		reviewed     Count
		recorded     []LedgerRead
		resolved     []Count
		settled      [][]LedgerRead
		disputed     map[ReviewIndex]map[FindingID]LedgerRead
		threads      map[ReviewIndex]Count
		thread       map[ReviewIndex]map[ThreadID]LedgerRead
		said         map[ReviewIndex]map[ThreadID][]LedgerRead
		approval     LedgerRead
		earlier      map[ReviewIndex]LedgerRead
		legacy       LedgerRead
		headTree     func() (string, error)
		want         State
		wantErr      error
	}{
		{name: "when ParseState with the change stopped once more than directed then returns Stuck awaiting the next direction", stopped: Counted{Entries: 2}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a"}`)}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, stop: Present{Content: []byte{}}, want: Stuck{Direction: 1, Cause: FailedRuns{}}},
		{name: "when ParseState with the change stopped as often as directed then returns Editing with the next direction", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a"}`)}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, want: Editing{Direction: 1, Sent: Unsent{}}},
		{name: "when ParseState with the change stopped by reviews that did not converge then returns Stuck naming their policies", stopped: Counted{Entries: 1}, directed: Counted{}, stop: Present{Content: []byte(`{"policies":["p","q"]}`)}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, want: Stuck{Cause: Diverged{Policies: []string{"p", "q"}}}},
		{name: "when ParseState with a review that did not converge and no stop then returns Stuck naming its policies", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"diverged":{"policies":["p"]},"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, approval: Absent{}, want: Stuck{Cause: Diverged{Policies: []string{"p"}}}},
		{name: "when ParseState with a review that did not converge before a direction then returns Editing with the next direction", stopped: Counted{}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a"}`)}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"diverged":{"policies":["p"]},"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, approval: Absent{}, want: Editing{Round: 1, Direction: 1, Sent: SentBack{Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Diverged{Policies: []string{"p"}}}}}},
		{name: "when ParseState with a review that did not converge before a direction and a stop after it then returns Stuck by the stop", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a"}`)}}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"diverged":{"policies":["p"]},"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, approval: Absent{}, want: Stuck{Direction: 1, Cause: FailedRuns{}}},
		{name: "when ParseState with the change stopped but no stop held then returns an error", stopped: Counted{Entries: 1}, directed: Counted{}, stop: Absent{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger is broken: it holds no stop")},
		{name: "when ParseState with the work declared done while the change is stuck then returns an error", stopped: Counted{Entries: 1}, directed: Counted{}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger is broken: it records the work done while the change is stuck")},
		{name: "when ParseState with the work declared done and stops that cannot be counted then returns the error", stopped: Uncountable{Err: errors.New("permission denied")}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("cannot count the stops in the ledger: permission denied")},
		{name: "when ParseState with the work declared done after a direction then returns AgentReview counting only the reviews since the direction", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a"}`)}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 3}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}, Present{Content: []byte(`{"direction":1,"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, approval: Absent{}, want: AgentReview{Review: 2, Awaiting: Unreviewed{}, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Direction: 1, Convergence: Converging{}}, Counting: Counting{Direction: 1, Reviews: []Review{{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}}}}},
		{name: "when ParseState with the change stopped twice more than directed then returns an error", stopped: Counted{Entries: 2}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger is broken: it holds 2 stops and 0 reviews that did not converge but 0 directions")},
		{name: "when ParseState with stops that cannot be counted then returns the error", stopped: Uncountable{Err: errors.New("permission denied")}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("cannot count the stops in the ledger: permission denied")},
		{name: "when ParseState with directions that cannot be counted then returns the error", stopped: Counted{}, directed: Uncountable{Err: errors.New("permission denied")}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("cannot count the directions in the ledger: permission denied")},
		{name: "when ParseState with no ledger then returns Scoping", decisions: Absent{}, stopped: Counted{}, directed: Counted{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, want: Scoping{Agreeing: FirstScope{}}},
		{name: "when ParseState with recorded decisions then returns Editing", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, stopped: Counted{}, directed: Counted{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, want: Editing{Sent: Unsent{}}},
		{name: "when ParseState with recorded decisions and an open question then returns Asking from Editing with the open question after the answers", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{Entries: 3}, answered: Counted{Entries: 2}, reviewed: Counted{}, approval: Absent{}, want: Asking{From: FromEditing{Skip: Unskipped{}, Sent: Unsent{}}, Question: 2}},
		{name: "when ParseState with no decisions and an open question then returns Asking from Scoping", stopped: Counted{}, directed: Counted{}, decisions: Absent{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{Entries: 1}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, want: Asking{From: FromScoping{Agreeing: FirstScope{}}}},
		{name: "when ParseState with two questions more than answers then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Absent{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{Entries: 2}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger is broken: it holds 2 questions but 0 answers")},
		{name: "when ParseState with more answers than questions then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Absent{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{Entries: 1}, answered: Counted{Entries: 2}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger is broken: it holds 1 questions but 2 answers")},
		{name: "when ParseState with a ledger that cannot be read then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Unreadable{Err: errors.New("permission denied")}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("cannot read the ledger: permission denied")},
		{name: "when ParseState with a ledger holding no valid decisions then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger is broken: the decisions lack \"approach\"")},
		{name: "when ParseState with no read then returns an error", stopped: Counted{}, directed: Counted{}, decisions: nil, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger was not read: <nil>")},
		{name: "when ParseState with the work declared done but no decisions then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Absent{}, legacyDone: Declared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger is broken: it records the work done before the scope was agreed")},
		{name: "when ParseState with recorded decisions, the work declared done and an open question then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Declared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{Entries: 2}, answered: Counted{Entries: 1}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger is broken: it records the work done with 2 questions but 1 answers")},
		{name: "when ParseState with a done record that cannot be read then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Unknowable{Err: errors.New("permission denied")}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("cannot read the done record in the ledger: permission denied")},
		{name: "when ParseState with no read of the done record then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: nil, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the done record in the ledger was not read: <nil>")},
		{name: "when ParseState with questions that cannot be counted then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Absent{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Uncountable{Err: errors.New("permission denied")}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("cannot count the questions in the ledger: permission denied")},
		{name: "when ParseState with answers that cannot be counted then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Absent{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Uncountable{Err: errors.New("permission denied")}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("cannot count the answers in the ledger: permission denied")},
		{name: "when ParseState with no count of the answers then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Absent{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: nil, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the answers in the ledger were not counted: <nil>")},
		{name: "when ParseState with rounds declared done that cannot be counted then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Absent{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Uncountable{Err: errors.New("permission denied")}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("cannot count the rounds declared done in the ledger: permission denied")},
		{name: "when ParseState with reviews that cannot be counted then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Absent{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Uncountable{Err: errors.New("permission denied")}, approval: Absent{}, wantErr: errors.New("cannot count the reviews in the ledger: permission denied")},
		{name: "when ParseState with the first round declared done then returns AgentReview with the first review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, want: AgentReview{Awaiting: Unreviewed{}, Latest: FirstRound{}, Counting: Counting{Reviews: []Review{}}}},
		{name: "when ParseState with a review of no findings then returns HumanReview", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, want: HumanReview{Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with a review of no findings and a thread open then returns HumanReview with the thread open", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, thread: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{0: {1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}}}}, want: HumanReview{Skip: Unskipped{}, Threads: OpenThreads{Discussions: Discussions{OpenThread{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Entries: []Entry{Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with every thread of the review resolved and one to fix then returns Editing in the next round", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, thread: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{0: {1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, want: Editing{Round: 1, Sent: Unsent{}}},
		{name: "when ParseState with a thread to fix and the next round declared done then returns AgentReview of the next review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 2}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, thread: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{0: {1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, want: AgentReview{Review: 1, Awaiting: Unreviewed{}, Latest: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Convergence: Converging{}}, Counting: Counting{Reviews: []Review{{Findings: []Finding{}}}}}},
		{name: "when ParseState with a thread to fix in an earlier round and a review of no findings after it then returns HumanReview of the later review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 2}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}, Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}, Counted{}}, threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, thread: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{0: {1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with threads that cannot be counted then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, threads: map[ReviewIndex]Count{0: Uncountable{Err: errors.New("permission denied")}}, wantErr: errors.New("cannot count the threads of the review 0 in the ledger: permission denied")},
		{name: "when ParseState with a review of no findings after decisions skipping human review then returns HumanReview with the skip", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":true}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, want: HumanReview{Skip: Skipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with a review of no findings after the work declared done in the old layout then returns HumanReview", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Declared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, want: HumanReview{Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with a review of a must finding then returns Editing in the second round", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, stopped: Counted{}, directed: Counted{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, want: Editing{Round: 1, Sent: SentBack{Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}}}},
		{name: "when ParseState with a must finding disputed then returns Editing carrying the review with its dispute", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, stopped: Counted{}, directed: Counted{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, disputed: map[ReviewIndex]map[FindingID]LedgerRead{0: {1: Present{Content: []byte(`{"reason":"r"}`)}}}, want: Editing{Round: 1, Sent: SentBack{Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}, disputes: []disputed{{id: 1, dispute: Dispute{Reason: "r"}}}}}}},
		{name: "when ParseState with a dispute that cannot be read then returns an error naming the review", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, stopped: Counted{}, directed: Counted{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, disputed: map[ReviewIndex]map[FindingID]LedgerRead{0: {1: Unreadable{Err: errors.New("permission denied")}}}, wantErr: errors.New("the ledger is broken: the review 0: cannot read the dispute of the finding 1: permission denied")},
		{name: "when ParseState with a review of a must finding before a nit finding then returns Editing in the second round", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, stopped: Counted{}, directed: Counted{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}}, want: Editing{Round: 1, Sent: SentBack{Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}, Nit{Fix: "f"}}}, Saw: Unkept{}, Convergence: Converging{}}}}},
		{name: "when ParseState with a review of a nit finding before a must finding then returns Editing in the second round", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, stopped: Counted{}, directed: Counted{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"},{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, want: Editing{Round: 1, Sent: SentBack{Latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}, Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}}}},
		{name: "when ParseState with a review of a must finding and a question open then returns Asking from Editing in the second round", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{Entries: 1}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, want: Asking{From: FromEditing{Round: 1, Skip: Unskipped{}, Sent: SentBack{Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}}}}},
		{name: "when ParseState with a review of task and imo findings then returns AgentReview with the second review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"task","title":"t","cases":["c"]},{"severity":"imo","alternative":"a","tradeoff":"t"}]}`)}}, resolved: []Count{Counted{}}, want: AgentReview{Review: 1, Awaiting: Unsettled{Listed: []Listed{{ID: 1, Finding: Task{Title: "t", Cases: []Word{"c"}}, Standing: Unresolved{}}, {ID: 2, Finding: Imo{Alternative: "a", Tradeoff: "t"}, Standing: Unresolved{}}}}, Latest: ReviewRecord{Review: Review{Findings: []Finding{Task{Title: "t", Cases: []Word{"c"}}, Imo{Alternative: "a", Tradeoff: "t"}}}, Saw: Unkept{}, Convergence: Converging{}}, Counting: Counting{Reviews: []Review{{Findings: []Finding{Task{Title: "t", Cases: []Word{"c"}}, Imo{Alternative: "a", Tradeoff: "t"}}}}}}},
		{name: "when ParseState with a thread to fix in an earlier round then returns HumanReview of the change from the tree of that round to the tree of the later review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 2}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000001"}`)}}, resolved: []Count{Counted{}, Counted{}}, threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, thread: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{0: {1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, To: Kept{Tree: "0000000000000000000000000000000000000001"}}}},
		{name: "when ParseState with a must finding in an earlier round then returns HumanReview of the change passing over that review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 2}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000001"}`)}}, resolved: []Count{Counted{}, Counted{}}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Kept{Tree: "0000000000000000000000000000000000000001"}}}},
		{name: "when ParseState with a review superseded in AgentReview then returns HumanReview of the change passing over that review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000001"}`)}}, resolved: []Count{Counted{}, Counted{}}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Kept{Tree: "0000000000000000000000000000000000000001"}}}},
		{name: "when ParseState with an earlier review that reached HumanReview unapproved then returns HumanReview of the change passing over that review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 2}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000001"}`)}}, resolved: []Count{Counted{}, Counted{}}, earlier: map[ReviewIndex]LedgerRead{0: Absent{}}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Kept{Tree: "0000000000000000000000000000000000000001"}}}},
		{name: "when ParseState with a thread to fix after an approval voided then returns HumanReview of the change from the tree of the later round", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, declarations: Counted{Entries: 3}, reviewed: Counted{Entries: 3}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000001"}`)}, Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000002"}`)}}, resolved: []Count{Counted{}, Counted{}, Counted{}}, earlier: map[ReviewIndex]LedgerRead{0: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, 1: Absent{}}, approval: Absent{}, threads: map[ReviewIndex]Count{1: Counted{Entries: 1}}, thread: map[ReviewIndex]map[ThreadID]LedgerRead{1: {1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{1: {1: {Present{Content: []byte(`{"stance":"agree","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000002", nil
		}, want: HumanReview{Review: 2, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Kept{Tree: "0000000000000000000000000000000000000001"}, To: Kept{Tree: "0000000000000000000000000000000000000002"}}}},
		{name: "when ParseState with an earlier approval by a rule then returns HumanReview of the change passing over that approval", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 2}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, Present{Content: []byte(`{"findings":[],"tree":"0000000000000000000000000000000000000001"}`)}}, resolved: []Count{Counted{}, Counted{}}, earlier: map[ReviewIndex]LedgerRead{0: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","by":"rule"}`)}}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Kept{Tree: "0000000000000000000000000000000000000001"}}}},
		{name: "when ParseState with an earlier approval that cannot be read then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 2}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}, Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}, Counted{}}, earlier: map[ReviewIndex]LedgerRead{0: Unreadable{Err: errors.New("permission denied")}}, wantErr: errors.New("cannot read the approval in the ledger: permission denied")},
		{name: "when ParseState with a review of a task finding before a review of no findings then returns HumanReview", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 2}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"task","title":"t","cases":["c"]}]}`)}, Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}, Counted{}}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with the second round declared done in the old layout after a must finding then returns AgentReview with the second review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Declared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, want: AgentReview{Review: 1, Awaiting: Unreviewed{}, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}, Counting: Counting{Reviews: []Review{{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}}}}},
		{name: "when ParseState with more rounds declared done than reviews sending the work back then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Declared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, wantErr: errors.New("the ledger is broken: it records the work done in 2 rounds but 0 reviews sending it back")},
		{name: "when ParseState with more rounds declared done than an approval of another tree leaves then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 4}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, wantErr: errors.New("the ledger is broken: it records the work done in 4 rounds but 1 reviews sending it back")},
		{name: "when ParseState with a review sending the work back before it was declared done then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, wantErr: errors.New("the ledger is broken: it records the work done in 0 rounds but 1 reviews sending it back")},
		{name: "when ParseState with a review counted but absent then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Absent{}}, wantErr: errors.New("the ledger is broken: it holds no review 0")},
		{name: "when ParseState with a review that cannot be read then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, wantErr: errors.New("cannot read the review 0 in the ledger: permission denied")},
		{name: "when ParseState with no read of a review then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{nil}, wantErr: errors.New("the review 0 in the ledger was not read: <nil>")},
		{name: "when ParseState with a review that is not valid then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{}`)}}, wantErr: errors.New("the ledger is broken: the review 0: the review lacks \"findings\"")},
		{name: "when ParseState with every finding of the review settled then returns HumanReview", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []Count{Counted{Entries: 2}}, settled: [][]LedgerRead{{Present{Content: []byte(`{"id":2,"resolution":"declined"}`)}, Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, want: HumanReview{Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with one of two findings settled then returns AgentReview listing it settled", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []Count{Counted{Entries: 1}}, settled: [][]LedgerRead{{Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, want: AgentReview{Review: 1, Awaiting: Unsettled{Next: 1, Listed: []Listed{{ID: 1, Finding: Imo{Alternative: "a", Tradeoff: "t"}, Standing: Accepted{}}, {ID: 2, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}}, Latest: ReviewRecord{Review: Review{Findings: []Finding{Imo{Alternative: "a", Tradeoff: "t"}, Nit{Fix: "f"}}}, Saw: Unkept{}, closed: []Resolution{{ID: 1, Settlement: Accepted{}}}, Convergence: Converging{}}, Counting: Counting{Reviews: []Review{{Findings: []Finding{Imo{Alternative: "a", Tradeoff: "t"}, Nit{Fix: "f"}}}}}}},
		{name: "when ParseState with a finding settled twice then returns AgentReview listing the last settlement", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []Count{Counted{Entries: 2}}, settled: [][]LedgerRead{{Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}, Present{Content: []byte(`{"id":1,"resolution":"declined"}`)}}}, want: AgentReview{Review: 1, Awaiting: Unsettled{Next: 2, Listed: []Listed{{ID: 1, Finding: Imo{Alternative: "a", Tradeoff: "t"}, Standing: Declined{}}, {ID: 2, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}}, Latest: ReviewRecord{Review: Review{Findings: []Finding{Imo{Alternative: "a", Tradeoff: "t"}, Nit{Fix: "f"}}}, Saw: Unkept{}, closed: []Resolution{{ID: 1, Settlement: Accepted{}}, {ID: 1, Settlement: Declined{}}}, Convergence: Converging{}}, Counting: Counting{Reviews: []Review{{Findings: []Finding{Imo{Alternative: "a", Tradeoff: "t"}, Nit{Fix: "f"}}}}}}},
		{name: "when ParseState with resolutions that cannot be counted then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []Count{Uncountable{Err: errors.New("permission denied")}}, wantErr: errors.New("cannot count the resolutions of the review 0 in the ledger: permission denied")},
		{name: "when ParseState with a resolution counted but absent then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []Count{Counted{Entries: 1}}, settled: [][]LedgerRead{{Absent{}}}, wantErr: errors.New("the ledger is broken: it holds no resolution 0 of the review 0")},
		{name: "when ParseState with a resolution that cannot be read then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []Count{Counted{Entries: 1}}, settled: [][]LedgerRead{{Unreadable{Err: errors.New("permission denied")}}}, wantErr: errors.New("cannot read the resolution 0 of the review 0 in the ledger: permission denied")},
		{name: "when ParseState with no read of a resolution then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []Count{Counted{Entries: 1}}, settled: [][]LedgerRead{{nil}}, wantErr: errors.New("the resolution 0 of the review 0 in the ledger was not read: <nil>")},
		{name: "when ParseState with a resolution that is not valid then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []Count{Counted{Entries: 1}}, settled: [][]LedgerRead{{Present{Content: []byte(`{"id":1,"resolution":"rejected"}`)}}}, wantErr: errors.New("the ledger is broken: the resolution 0 of the review 0: the resolution \"rejected\" is neither accepted nor declined")},
		{name: "when ParseState with a resolution of an id past the findings then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: []Count{Counted{Entries: 1}}, settled: [][]LedgerRead{{Present{Content: []byte(`{"id":3,"resolution":"accepted"}`)}}}, wantErr: errors.New("the ledger is broken: the resolution 0 of the review 0 settles the finding 3, but the review holds 2 findings to settle")},
		{name: "when ParseState with an approval after a review of no findings then returns PR with the approval", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","by":"human"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, want: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByHuman{}}, Action: OpenPR{}}},
		{name: "when ParseState with an approval of a tree other than the branch head then returns Editing in the next round with the next question after the answers", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, stopped: Counted{}, directed: Counted{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{Entries: 2}, answered: Counted{Entries: 2}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: Editing{Next: 2, Round: 1, Sent: Unsent{}}},
		{name: "when ParseState with an approval that cannot be read then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Unreadable{Err: errors.New("permission denied")}, wantErr: errors.New("cannot read the approval in the ledger: permission denied")},
		{name: "when ParseState with an approval that is not valid then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{}`)}, wantErr: errors.New("the ledger is broken: the approval lacks \"tree\"")},
		{name: "when ParseState with no read of the approval then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: nil, wantErr: errors.New("the approval in the ledger was not read: <nil>")},
		{name: "when ParseState with an approval of a tree other than the branch head and the next round declared done then returns AgentReview with the next review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 2}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: AgentReview{Review: 1, Awaiting: Unreviewed{}, Latest: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Convergence: Converging{}}, Counting: Counting{Reviews: []Review{{Findings: []Finding{}}}}}},
		{name: "when ParseState with an approval of a tree other than the branch head and a question open then returns Asking from Editing in the next round", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{Entries: 1}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: Asking{From: FromEditing{Round: 1, Skip: Unskipped{}, Sent: Unsent{}}, Question: 0}},
		{name: "when ParseState with an approval voided and a review of no findings in the next round then returns HumanReview of that review from the approved tree", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 2}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}, Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}, Counted{}}, approval: Absent{}, earlier: map[ReviewIndex]LedgerRead{0: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","by":"human"}`)}}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, To: Unkept{}}}},
		{name: "when ParseState with an approval without its approver voided and a review of no findings in the next round then returns HumanReview of the change passing over that approval", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 2}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}, Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}, Counted{}}, approval: Absent{}, earlier: map[ReviewIndex]LedgerRead{0: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with an approval voided and the next round approved at the tree of the branch head then returns PR with the next approval", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 2}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}, Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}, Counted{}}, earlier: map[ReviewIndex]LedgerRead{0: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","by":"human"}`)}}, approval: Present{Content: []byte(`{"tree":"0000000000000000000000000000000000000001","by":"human"}`)}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: PR{Approval: Approval{Tree: "0000000000000000000000000000000000000001", By: ApprovedByHuman{}}, Action: OpenPR{}}},
		{name: "when ParseState with an approval and a branch head that cannot be read then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "", errors.New("exit status 128")
		}, wantErr: errors.New("cannot read the tree of the branch head: exit status 128")},
		{name: "when ParseState with an approval and a branch head that is not an object id then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "t", nil
		}, wantErr: errors.New("git gave no tree of the branch head: \"t\" is not a hex object id of 40 or 64 digits")},
		{name: "when ParseState with a review of no findings that saw a tree other than the branch head then returns Editing in the next round", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{Entries: 2}, answered: Counted{Entries: 2}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: Editing{Next: 2, Round: 1, Sent: Unsent{}}},
		{name: "when ParseState with a review of no findings that saw a tree other than the branch head and the next round declared done then returns AgentReview with the next review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 2}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: AgentReview{Review: 1, Awaiting: Unreviewed{}, Latest: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}}, Counting: Counting{Reviews: []Review{{Findings: []Finding{}}}}}},
		{name: "when ParseState with a review of no findings that saw a tree other than the branch head and a question open then returns Asking from Editing in the next round", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{Entries: 1}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: Asking{From: FromEditing{Round: 1, Skip: Unskipped{}, Sent: Unsent{}}, Question: 0}},
		{name: "when ParseState with a review of no findings that saw a tree other than the branch head and a thread open then returns HumanReview of the change to the tree of the review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, thread: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{0: {1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g"}`)}}}}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: HumanReview{Skip: Unskipped{}, Threads: OpenThreads{Discussions: Discussions{OpenThread{Comment: Comment{Answer: "a", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Entries: []Entry{Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}}, Change: Interdiff{From: Unkept{}, To: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}}},
		{name: "when ParseState with a review of no findings that saw a tree other than the branch head and its thread resolved with no agreeing reply then returns Editing in the next round", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, thread: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{0: {1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: Editing{Round: 1, Sent: Unsent{}}},
		{name: "when ParseState with a review of no findings that saw the tree of the branch head and its thread resolved with no agreeing reply then returns HumanReview", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, approval: Absent{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, thread: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{0: {1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, want: HumanReview{Skip: Unskipped{}, Threads: SettledThreads{Discussions: Discussions{ResolvedThread{Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}, Change: Interdiff{From: Unkept{}, To: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}}},
		{name: "when ParseState with a review of no findings that kept no tree and a branch head that cannot be read then returns HumanReview", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, headTree: func() (string, error) {
			return "", errors.New("exit status 128")
		}, want: HumanReview{Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with a review of no findings that saw a tree and a branch head that cannot be read then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, headTree: func() (string, error) {
			return "", errors.New("exit status 128")
		}, wantErr: errors.New("cannot read the tree of the branch head: exit status 128")},
		{name: "when ParseState with a review of no findings that saw a tree and a branch head that is not an object id then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, headTree: func() (string, error) {
			return "t", nil
		}, wantErr: errors.New("git gave no tree of the branch head: \"t\" is not a hex object id of 40 or 64 digits")},
		{name: "when ParseState with a review of no findings that saw the tree of the branch head and the next round declared done then returns AgentReview with the next review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 2}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, want: AgentReview{Review: 1, Awaiting: Unreviewed{}, Latest: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}}, Counting: Counting{Reviews: []Review{{Findings: []Finding{}}}}}},
		{name: "when ParseState with a review of no findings that saw the tree of the branch head and a question open then returns Asking from Editing in the next round", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{Entries: 1}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, want: Asking{From: FromEditing{Round: 1, Skip: Unskipped{}, Sent: Unsent{}}, Question: 0}},
		{name: "when ParseState with an approval at the tree of the branch head and a question open after it then returns Asking from Editing in the next round", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{Entries: 1}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, want: Asking{From: FromEditing{Round: 1, Skip: Unskipped{}, Sent: Unsent{}}, Question: 0}},
		{name: "when ParseState with an approval at the tree of the branch head and the next round declared done then returns AgentReview with the next review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 2}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, want: AgentReview{Review: 1, Awaiting: Unreviewed{}, Latest: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Convergence: Converging{}}, Counting: Counting{Reviews: []Review{{Findings: []Finding{}}}}}},
		{name: "when ParseState with only the legacy approval at the tree of the branch head then returns PR with it", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, headTree: func() (string, error) {
			return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
		}, want: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByUnknown{}}, Action: OpenPR{}}},
		{name: "when ParseState with an approval of the review and the legacy approval then returns PR with the approval of the review", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Present{Content: []byte(`{"tree":"0000000000000000000000000000000000000001","by":"human"}`)}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: PR{Approval: Approval{Tree: "0000000000000000000000000000000000000001", By: ApprovedByHuman{}}, Action: OpenPR{}}},
		{name: "when ParseState with the legacy approval voided and a review of no findings in the next round then returns HumanReview of that review from the approved tree", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Present{Content: []byte(`{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904","by":"human"}`)}, declarations: Counted{Entries: 2}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 2}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}, Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}, Counted{}}, approval: Absent{}, earlier: map[ReviewIndex]LedgerRead{0: Absent{}}, headTree: func() (string, error) {
			return "0000000000000000000000000000000000000001", nil
		}, want: HumanReview{Review: 1, Skip: Unskipped{}, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, To: Unkept{}}}},
		{name: "when ParseState with a must finding repeating a must finding of the review before then returns Editing in the next round", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, stopped: Counted{}, directed: Counted{}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 2}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 2}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}, Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","repeats":1}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, want: Editing{Round: 2, Sent: SentBack{Review: 1, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsUndisputed(1)}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}}}}},
		{name: "when ParseState with a must finding repeating in the first review then returns an error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, approval: Absent{}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","repeats":1}]}`)}}, wantErr: errors.New("the ledger is broken: the review 0: findings[0].repeats 1 names no must finding of the latest review")},
		{name: "when ParseState with a legacy approval that cannot be read then returns the error", stopped: Counted{}, directed: Counted{}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Unreadable{Err: errors.New("permission denied")}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, wantErr: errors.New("cannot read the approval in the ledger: permission denied")},
		{name: "when ParseState with a rescope and no decisions since then returns Scoping agreeing under the rescope", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Absent{}}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, want: Scoping{Agreeing: Rescoped{Direction: 0}}},
		{name: "when ParseState with a rescope and a question open since then returns Asking from Scoping agreeing under the rescope", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Absent{}}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{Entries: 1}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, want: Asking{From: FromScoping{Agreeing: Rescoped{Direction: 0}}}},
		{name: "when ParseState with the decisions of a rescope then returns Editing with the next direction", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Present{Content: []byte(`{"scope":"t","done_when":["e"],"approach":"b","commit_plan":["f"]}`)}}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, want: Editing{Direction: 1, Sent: Unsent{}}},
		{name: "when ParseState with the decisions of a rescope then returns HumanReview with the skip they agree in place of the earlier one", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Present{Content: []byte(`{"scope":"t","done_when":["e"],"approach":"b","commit_plan":["f"]}`)}}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"],"skip_human_review":true}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, want: HumanReview{Review: 0, Skip: Unskipped{}, Direction: 1, Threads: UnopenedThreads{Discussions: Discussions{}}, Change: Interdiff{From: Unkept{}, To: Unkept{}}}},
		{name: "when ParseState with a direction after the decisions of a rescope then returns Editing under those decisions", stopped: Counted{Entries: 2}, directed: Counted{Entries: 2}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}, Present{Content: []byte(`{"answer":"a"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Present{Content: []byte(`{"scope":"t","done_when":["e"],"approach":"b","commit_plan":["f"]}`)}}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, want: Editing{Direction: 2, Sent: Unsent{}}},
		{name: "when ParseState with two rescopes then returns Scoping agreeing under the latest", stopped: Counted{Entries: 2}, directed: Counted{Entries: 2}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}, Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Present{Content: []byte(`{"scope":"t","done_when":["e"],"approach":"b","commit_plan":["f"]}`)}, 1: Absent{}}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, want: Scoping{Agreeing: Rescoped{Direction: 1}}},
		{name: "when ParseState with a direction counted but absent then returns an error", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Absent{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, wantErr: errors.New("the ledger is broken: it holds no direction 0")},
		{name: "when ParseState with a direction that cannot be read then returns the error", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, wantErr: errors.New("cannot read the direction 0 in the ledger: permission denied")},
		{name: "when ParseState with a direction not read then returns an error", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{nil}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, wantErr: errors.New("the direction 0 in the ledger was not read: <nil>")},
		{name: "when ParseState with an abandon in Stuck then returns Abandoned", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, want: Abandoned{}},
		{name: "when ParseState with an abandon in HumanReview then returns Abandoned", stopped: Counted{}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, declarations: Counted{Entries: 1}, asked: Counted{}, answered: Counted{}, reviewed: Counted{Entries: 1}, recorded: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: []Count{Counted{}}, approval: Absent{}, want: Abandoned{}},
		{name: "when ParseState with a direction after an abandon then returns an error", stopped: Counted{Entries: 2}, directed: Counted{Entries: 2}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"abandon"}`)}, Present{Content: []byte(`{"answer":"a"}`)}}, stop: Present{Content: []byte{}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, wantErr: errors.New("the ledger is broken: it records 1 directions after the change was abandoned by the direction 0")},
		{name: "when ParseState with a direction of an unknown choice then returns an error", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"restart"}`)}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, wantErr: errors.New(`the ledger is broken: the direction 0: the "choice" of the answer is "restart", which is not one of "abandon", "rescope"`)},
		{name: "when ParseState with the decisions of a rescope that cannot be read then returns the error", stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Unreadable{Err: errors.New("permission denied")}}, decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, legacyDone: Undeclared{}, legacy: Absent{}, asked: Counted{}, answered: Counted{}, reviewed: Counted{}, approval: Absent{}, declarations: Counted{}, wantErr: errors.New("cannot read the ledger: permission denied")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseState(Facts{Decisions: func() LedgerRead {
				return tt.decisions
			}, LegacyDone: func() Declaration {
				return tt.legacyDone
			}, Declarations: func() Count {
				return tt.declarations
			}, Questions: func() Count {
				return tt.asked
			}, Answers: func() Count {
				return tt.answered
			}, Stops: func() Count {
				return tt.stopped
			}, Stop: func(NextDirection) LedgerRead {
				return tt.stop
			}, Directions: func() Count {
				return tt.directed
			}, Direction: func(index NextDirection) LedgerRead {
				return tt.directions[index]
			}, Rescope: func(index NextDirection) LedgerRead {
				return tt.rescoped[index]
			}, Reviews: func() Count {
				return tt.reviewed
			}, Review: func(index ReviewIndex) LedgerRead {
				return tt.recorded[index]
			}, Resolutions: func(index ReviewIndex) Count {
				return tt.resolved[index]
			}, Resolution: func(index ReviewIndex, at ResolutionIndex) LedgerRead {
				return tt.settled[index][at]
			}, Dispute: func(index ReviewIndex, id FindingID) LedgerRead {
				return cmp.Or(tt.disputed[index][id], LedgerRead(Absent{}))
			}, Threads: func(index ReviewIndex) Count {
				return cmp.Or(tt.threads[index], Count(Counted{}))
			}, Thread: func(index ReviewIndex, id ThreadID) LedgerRead {
				return tt.thread[index][id]
			}, Entries: func(index ReviewIndex, id ThreadID) Count {
				return Counted{Entries: len(tt.said[index][id])}
			}, Entry: func(index ReviewIndex, id ThreadID, at EntryIndex) LedgerRead {
				return tt.said[index][id][at]
			}, Approval: func(index ReviewIndex) LedgerRead {
				return cmp.Or(tt.earlier[index], map[ReviewIndex]LedgerRead{ReviewIndex(len(tt.recorded)) - 1: tt.approval}[index])
			}, LegacyApproval: func() LedgerRead {
				return tt.legacy
			}}, tt.headTree)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestDivergences(t *testing.T) {
	tests := []struct {
		name    string
		records ReviewRecords
		want    []Stuck
	}{
		{name: "when divergences with no review then returns none", records: ReviewRecords{}, want: []Stuck{}},
		{name: "when divergences with reviews that converge then returns none", records: ReviewRecords{SettledRecord{Record: ReviewRecord{Direction: 0, Convergence: Converging{}}}, SettledRecord{Record: ReviewRecord{Direction: 1, Convergence: Converging{}}}}, want: []Stuck{}},
		{name: "when divergences with reviews that did not converge then returns each stuck in its direction", records: ReviewRecords{SettledRecord{Record: ReviewRecord{Direction: 0, Convergence: Diverged{Policies: []string{"functions"}}}}, SettledRecord{Record: ReviewRecord{Direction: 1, Convergence: Converging{}}}, SettledRecord{Record: ReviewRecord{Direction: 1, Convergence: Diverged{Policies: []string{"tests", "dead-code"}}}}}, want: []Stuck{{Direction: 0, Cause: Diverged{Policies: []string{"functions"}}}, {Direction: 1, Cause: Diverged{Policies: []string{"tests", "dead-code"}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := divergences(tt.records)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestVerdicts(t *testing.T) {
	tests := []struct {
		name      string
		records   ReviewRecords
		discussed map[ReviewIndex]Verdict
		failed    error
		want      []Verdict
		wantErr   error
	}{
		{name: "when verdicts with no record then returns no verdict", records: ReviewRecords{}, want: []Verdict{}},
		{name: "when verdicts with a record sent back then returns it sent back over its discussion", records: ReviewRecords{SentBackRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}}}, discussed: map[ReviewIndex]Verdict{0: Fixing{Saw: Unkept{}}}, want: []Verdict{SentBack{Review: 0, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}}}},
		{name: "when verdicts with a record settled with a finding unresolved then returns it unsettled after its resolutions", records: ReviewRecords{SettledRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Imo{Alternative: "a", Tradeoff: "t"}, Nit{Fix: "f"}}}, Saw: Unkept{}, Convergence: Converging{}, closed: []Resolution{{ID: 1, Settlement: Accepted{}}}}}}, discussed: map[ReviewIndex]Verdict{0: Clean{Review: 0, Saw: Unkept{}, Threads: SettledThreads{Discussions: Discussions{}}}}, want: []Verdict{Unsettled{Review: 0, Next: 1, Listed: []Listed{{ID: 1, Finding: Imo{Alternative: "a", Tradeoff: "t"}, Standing: Accepted{}}, {ID: 2, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}}}},
		{name: "when verdicts with records of every finding settled then returns the verdict of each discussion", records: ReviewRecords{SettledRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Unkept{}, Convergence: Converging{}, closed: []Resolution{{ID: 1, Settlement: Declined{}}}}}, SettledRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}}}}, discussed: map[ReviewIndex]Verdict{0: Fixing{Saw: Unkept{}}, 1: Clean{Review: 1, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{}}}}, want: []Verdict{Fixing{Saw: Unkept{}}, Clean{Review: 1, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Threads: SettledThreads{Discussions: Discussions{}}}}},
		{name: "when verdicts with a discussion that fails then returns the error", records: ReviewRecords{SentBackRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}}}, failed: errors.New("cannot count the threads of the review 0 in the ledger: permission denied"), wantErr: errors.New("cannot count the threads of the review 0 in the ledger: permission denied")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := verdicts(tt.records, func(review ReviewIndex, _ Saw) (Verdict, error) {
				return tt.discussed[review], tt.failed
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
