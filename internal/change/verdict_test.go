//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestResolveProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Resolve with Unsettled and an id among its findings then returns where the resolution is recorded", property: func(review uint16, next uint16, id uint8) bool {
			listed := make([]Listed, int(id)+1)
			gotReview, gotNext, err := Unsettled{Review: ReviewIndex(review), Next: ResolutionIndex(next), Listed: listed}.Resolve(Resolution{ID: FindingID(id) + 1, Settlement: Accepted{}})
			return err == nil && gotReview == ReviewIndex(review) && gotNext == ResolutionIndex(next)
		}},
		{name: "when Resolve with Unsettled and an id past its findings then returns an error naming both", property: func(findings uint8, past uint8) bool {
			id := FindingID(findings) + FindingID(past) + 1
			_, _, err := Unsettled{Listed: make([]Listed, int(findings))}.Resolve(Resolution{ID: id, Settlement: Declined{}})
			return fmt.Sprint(err) == fmt.Sprintf("the latest review holds %d findings, so the id %d names none of them", findings, id)
		}},
		{name: "when Resolve with Unreviewed then returns an error naming the id", property: func(id uint16) bool {
			_, _, err := Unreviewed{}.Resolve(Resolution{ID: FindingID(id) + 1, Settlement: Accepted{}})
			return fmt.Sprint(err) == fmt.Sprintf("no review of this round has recorded findings, so the id %d names no finding", int(id)+1)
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

func TestFindings(t *testing.T) {
	tests := []struct {
		name     string
		awaiting Awaiting
		want     []Listed
	}{
		{name: "when Findings with Unreviewed then returns no findings", awaiting: Unreviewed{}, want: []Listed{}},
		{name: "when Findings with Unsettled then returns its listed findings", awaiting: Unsettled{Listed: []Listed{{ID: 1, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}}, want: []Listed{{ID: 1, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.awaiting.Findings()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDisputeProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Dispute with Unsent then returns an error naming the id", property: func(id uint16) bool {
			_, err := Unsent{}.Dispute(FindingID(id))
			return fmt.Sprint(err) == fmt.Sprintf("no review sent this change back with a must finding, so the id %d names no must finding to dispute", id)
		}},
		{name: "when Dispute with SentBack and an undisputed must finding then returns the review that sent the change back", property: func(review uint16, policy string) bool {
			got, err := SentBack{Review: ReviewIndex(review), Latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: Word(policy)}, Must{Policy: Word(policy), Repeats: RepeatsNothing{}}}}}}.Dispute(2)
			return err == nil && got == ReviewIndex(review)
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

func TestDispute(t *testing.T) {
	tests := []struct {
		name    string
		sent    Sent
		id      FindingID
		want    ReviewIndex
		wantErr string
	}{
		{name: "when Dispute with SentBack and a must finding then returns the review", sent: SentBack{Review: 3, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}}}}}, id: 1, want: 3, wantErr: `<nil>`},
		{name: "when Dispute with SentBack and a nit finding then returns an error naming the id", sent: SentBack{Review: 3, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}, Nit{Fix: "f"}}}}}, id: 2, wantErr: `the id 2 names no must finding of the latest review; only a must finding is disputed, and aoni review --resolve settles the others in AgentReview`},
		{name: "when Dispute with SentBack and an id past its findings then returns an error naming the id", sent: SentBack{Review: 3, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}}}}}, id: 2, wantErr: `the id 2 names no must finding of the latest review`},
		{name: "when Dispute with SentBack and the id 0 then returns an error naming the id", sent: SentBack{Review: 3, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}}}}}, id: 0, wantErr: `the id 0 names no must finding of the latest review`},
		{name: "when Dispute with SentBack and a must finding disputed then returns an error naming its reason", sent: SentBack{Review: 3, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}}}, disputes: []disputed{{id: 1, dispute: Dispute{Reason: "r"}}}}}, id: 1, wantErr: `the must finding 1 is disputed already, because "r"; a must finding is disputed once`},
		{name: "when Dispute with SentBack and a must finding kept after a dispute then returns an error", sent: SentBack{Review: 3, Latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsDisputed(1)}}}, disputes: []disputed{{id: 1, dispute: KeptAfterDispute{}}}}}, id: 1, wantErr: `the must finding 1 was kept by the review after its dispute; a must finding kept after a dispute is fixed, not disputed again`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.sent.Dispute(tt.id)

			if got != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
