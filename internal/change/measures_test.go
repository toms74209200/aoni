//go:build small

package change

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"testing/quick"
	"time"
)

func TestParseMeasures(t *testing.T) {
	tests := []struct {
		name         string
		legacyDone   Declaration
		declarations Count
		reviewed     Count
		reviews      []LedgerRead
		failures     map[[2]int]Count
		stopped      Count
		directed     Count
		asked        Count
		threads      map[ReviewIndex]Count
		comments     map[[2]int]LedgerRead
		said         map[[2]int][]LedgerRead
		numstat      string
		numstatErr   error
		created      Known
		now          time.Time
		want         Measures
		wantErr      string
	}{
		{name: "when ParseMeasures with a change done in one round then returns its measures", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "100\t0\tadd-greeting.txt\n", created: Known{At: 1700000000}, now: time.Unix(1700000030, 0), want: Measures{Rounds: 1, ChangedLines: 100, LeadTime: LeadTime(30 * time.Second)}, wantErr: `<nil>`},
		{name: "when ParseMeasures with the work declared done in the legacy record then returns it as a round", legacyDone: Declared{}, declarations: Counted{}, reviewed: Counted{}, reviews: []LedgerRead{}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), want: Measures{Rounds: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with a must finding sending the work back then returns two rounds and the must finding", legacyDone: Undeclared{}, declarations: Counted{Entries: 2}, reviewed: Counted{Entries: 2}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"greeting.go","line":1}],"evidence":"e","fix":"f"},{"severity":"nit","fix":"f"}]}`)}, Present{Content: []byte(`{"findings":[{"severity":"must","policy":"functions","at":[{"file":"greeting.go","line":2}],"evidence":"e","fix":"f","repeats":1},{"severity":"must","policy":"tests","at":[{"file":"greeting.go","line":3}],"evidence":"e","fix":"f"}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}, {1, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), want: Measures{Rounds: 2, MustFindings: 3}, wantErr: `<nil>`},
		{name: "when ParseMeasures with failed runs over rounds and directions then returns their sum with the stops", legacyDone: Undeclared{}, declarations: Counted{Entries: 2}, reviewed: Counted{}, reviews: []LedgerRead{}, failures: map[[2]int]Count{{0, 0}: Counted{Entries: 2}, {0, 1}: Counted{Entries: 1}, {1, 0}: Counted{}, {1, 1}: Counted{Entries: 3}}, stopped: Counted{Entries: 1}, directed: Counted{Entries: 1}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), want: Measures{Rounds: 2, FailedRuns: 6, Stuck: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with a review that did not converge then returns it among the stops", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"diverged":{"policies":["p"]},"findings":[{"severity":"must","policy":"p","at":[{"commit":"c"}],"evidence":"e","fix":"f"}]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}, {0, 1}: Counted{}}, stopped: Counted{}, directed: Counted{Entries: 1}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), want: Measures{Rounds: 1, MustFindings: 1, Stuck: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with questions asked then returns them", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{}, reviews: []LedgerRead{}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{Entries: 2}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), want: Measures{Rounds: 1, Questions: 2}, wantErr: `<nil>`},
		{name: "when ParseMeasures with the branch created a day before then returns a lead time of a day", legacyDone: Undeclared{}, declarations: Counted{}, reviewed: Counted{}, reviews: []LedgerRead{}, failures: map[[2]int]Count{}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700086400, 0), want: Measures{LeadTime: LeadTime(24 * time.Hour)}, wantErr: `<nil>`},
		{name: "when ParseMeasures with a clock behind the creation of the branch then returns no lead time", legacyDone: Undeclared{}, declarations: Counted{}, reviewed: Counted{}, reviews: []LedgerRead{}, failures: map[[2]int]Count{}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1699999000, 0), want: Measures{}, wantErr: `<nil>`},
		{name: "when ParseMeasures with a thread resolved after a reply read as must then returns one must thread", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"must"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Measures{Rounds: 1, MustThreads: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with a thread to fix read as must and marked shift right then returns it in both", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"stance":"agree","grounds":"g","severity":"must","shift-right":true}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Measures{Rounds: 1, MustThreads: 1, ShiftRightThreads: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with a thread read as nit that the human resolved as must then returns one must thread", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"stance":"agree","grounds":"g","severity":"nit"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve","severity":"must"}`)}}}, want: Measures{Rounds: 1, MustThreads: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with a thread read as must that the human resolved as nit then returns no must thread", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"stance":"agree","grounds":"g","severity":"must"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve","severity":"nit"}`)}}}, want: Measures{Rounds: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with a thread marked shift right that the human resolved as not then returns no shift right thread", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","shift-right":true}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve","shift-right":false}`)}}}, want: Measures{Rounds: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with a thread resolved before any reply then returns neither measure", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Measures{Rounds: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with an open thread read as must and marked shift right then returns neither measure", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"must","shift-right":true}`)}}}, want: Measures{Rounds: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with threads resolved as imo, nit and task then returns no must thread", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 3}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, {0, 2}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, {0, 3}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"imo"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}, {0, 2}: {Present{Content: []byte(`{"stance":"ask","grounds":"g","severity":"nit"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}, {0, 3}: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Measures{Rounds: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with tasks filed and marked shift right then returns them as shift right threads", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 2}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, {0, 2}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"task","shift-right":true}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}, {0, 2}: {Present{Content: []byte(`{"stance":"agree","grounds":"g","severity":"task","shift-right":true}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Measures{Rounds: 1, ShiftRightThreads: 2}, wantErr: `<nil>`},
		{name: "when ParseMeasures with must threads in two reviews then returns their sum", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 2}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}, Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 1}, 1: Counted{Entries: 2}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, {1, 1}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}, {1, 2}: Present{Content: []byte(`{"answer":"a","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, said: map[[2]int][]LedgerRead{{0, 1}: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"must"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}, {1, 1}: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"must","shift-right":true}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}, {1, 2}: {Present{Content: []byte(`{"stance":"ask","grounds":"g","severity":"must"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}, want: Measures{Rounds: 1, MustThreads: 3, ShiftRightThreads: 1}, wantErr: `<nil>`},
		{name: "when ParseMeasures with threads that cannot be counted then returns the error", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Uncountable{Err: errors.New("permission denied")}}, want: Measures{}, wantErr: `cannot count the threads of the review 0 in the ledger: permission denied`},
		{name: "when ParseMeasures with a thread that is not a comment then returns the ledger broken", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, failures: map[[2]int]Count{{0, 0}: Counted{}}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "", created: Known{At: 1700000000}, now: time.Unix(1700000000, 0), threads: map[ReviewIndex]Count{0: Counted{Entries: 1}}, comments: map[[2]int]LedgerRead{{0, 1}: Present{Content: []byte(`{"answer":"a"}`)}}, want: Measures{}, wantErr: `the ledger is broken: the thread 1 of the review 0: the comment lacks "at"`},
		{name: "when ParseMeasures with declarations that cannot be counted then returns the error", legacyDone: Undeclared{}, declarations: Uncountable{Err: errors.New("permission denied")}, want: Measures{}, wantErr: `cannot count the rounds declared done in the ledger: permission denied`},
		{name: "when ParseMeasures with a legacy done record that cannot be read then returns the error", legacyDone: Unknowable{Err: errors.New("permission denied")}, declarations: Counted{}, want: Measures{}, wantErr: `cannot read the done record in the ledger: permission denied`},
		{name: "when ParseMeasures with a legacy done record that was not read then returns an error", legacyDone: nil, declarations: Counted{}, want: Measures{}, wantErr: `the done record in the ledger was not read: <nil>`},
		{name: "when ParseMeasures with reviews that cannot be counted then returns the error", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Uncountable{Err: errors.New("permission denied")}, want: Measures{}, wantErr: `cannot count the reviews in the ledger: permission denied`},
		{name: "when ParseMeasures with a review counted but absent then returns the ledger broken", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Absent{}}, want: Measures{}, wantErr: `the ledger is broken: it counts 1 reviews but holds no review 0`},
		{name: "when ParseMeasures with a review that cannot be read then returns the error", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, want: Measures{}, wantErr: `cannot read the review 0 in the ledger: permission denied`},
		{name: "when ParseMeasures with a review that was not read then returns an error", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{nil}, want: Measures{}, wantErr: `the review 0 in the ledger was not read: <nil>`},
		{name: "when ParseMeasures with a review that is not JSON then returns the ledger broken", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{`)}}, want: Measures{}, wantErr: `the ledger is broken: the review 0: the review is not one JSON object: unexpected end of JSON input`},
		{name: "when ParseMeasures with stops that cannot be counted then returns the error", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{}, stopped: Uncountable{Err: errors.New("permission denied")}, want: Measures{}, wantErr: `cannot count the stops in the ledger: permission denied`},
		{name: "when ParseMeasures with directions that cannot be counted then returns the error", legacyDone: Undeclared{}, declarations: Counted{Entries: 1}, reviewed: Counted{}, stopped: Counted{}, directed: Uncountable{Err: errors.New("permission denied")}, want: Measures{}, wantErr: `cannot count the directions in the ledger: permission denied`},
		{name: "when ParseMeasures with failed runs that cannot be counted then returns the error naming their round and direction", legacyDone: Undeclared{}, declarations: Counted{Entries: 2}, reviewed: Counted{}, failures: map[[2]int]Count{{0, 0}: Counted{}, {1, 0}: Uncountable{Err: errors.New("permission denied")}}, stopped: Counted{}, directed: Counted{}, want: Measures{}, wantErr: `cannot count the failed runs of the round 1 after the direction 0 in the ledger: permission denied`},
		{name: "when ParseMeasures with questions that cannot be counted then returns the error", legacyDone: Undeclared{}, declarations: Counted{}, reviewed: Counted{}, stopped: Counted{}, directed: Counted{}, asked: Uncountable{Err: errors.New("permission denied")}, want: Measures{}, wantErr: `cannot count the questions in the ledger: permission denied`},
		{name: "when ParseMeasures with the changed lines that git cannot give then returns the error", legacyDone: Undeclared{}, declarations: Counted{}, reviewed: Counted{}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstatErr: errors.New("exit status 128"), want: Measures{}, wantErr: `cannot read the lines changed since the branch was created: exit status 128`},
		{name: "when ParseMeasures with changed lines git gave in another shape then returns the error", legacyDone: Undeclared{}, declarations: Counted{}, reviewed: Counted{}, stopped: Counted{}, directed: Counted{}, asked: Counted{}, numstat: "greeting.go\n", want: Measures{}, wantErr: `git gave no lines changed since the branch was created: the line "greeting.go\n" of git diff --numstat has no path`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMeasures(Facts{LegacyDone: func() Declaration {
				return tt.legacyDone
			}, Declarations: func() Count {
				return tt.declarations
			}, Reviews: func() Count {
				return tt.reviewed
			}, Review: func(index ReviewIndex) LedgerRead {
				return tt.reviews[index]
			}, Failures: func(round Round, direction NextDirection) Count {
				return tt.failures[[2]int{int(round), int(direction)}]
			}, Stops: func() Count {
				return tt.stopped
			}, Directions: func() Count {
				return tt.directed
			}, Questions: func() Count {
				return tt.asked
			}, Threads: func(index ReviewIndex) Count {
				return cmp.Or(tt.threads[index], Count(Counted{}))
			}, Thread: func(index ReviewIndex, id ThreadID) LedgerRead {
				return tt.comments[[2]int{int(index), int(id)}]
			}, Entries: func(index ReviewIndex, id ThreadID) Count {
				return Counted{Entries: len(tt.said[[2]int{int(index), int(id)}])}
			}, Entry: func(index ReviewIndex, id ThreadID, at EntryIndex) LedgerRead {
				return tt.said[[2]int{int(index), int(id)}][at]
			}, Filed: func(ReviewIndex, ThreadID) LedgerRead {
				return Present{Content: []byte{}}
			}}, func() (string, error) {
				return tt.numstat, tt.numstatErr
			}, tt.created, tt.now)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestLeadTimeProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when MarshalJSON with a lead time then returns its whole minutes that UnmarshalJSON reads back", property: func(minutes uint16, seconds uint8) bool {
			content, err := json.Marshal(LeadTime(time.Duration(minutes)*time.Minute + time.Duration(seconds%60)*time.Second))
			var got LeadTime
			unmarshalErr := json.Unmarshal(content, &got)
			return err == nil && unmarshalErr == nil && got == LeadTime(time.Duration(minutes)*time.Minute)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
