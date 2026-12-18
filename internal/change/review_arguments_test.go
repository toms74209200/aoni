//go:build small

package change

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseReviewArgumentsProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseReviewArguments with --resolve, a positive id and accepted then returns ResolveFinding accepting the id", property: func(id uint16) bool {
			got, err := ParseReviewArguments([]string{"--resolve", strconv.Itoa(int(id) + 1), "accepted"})
			return err == nil && reflect.DeepEqual(got, ResolveFinding{Resolution: Resolution{ID: FindingID(id) + 1, Settlement: Accepted{}}})
		}},
		{name: "when ParseReviewArguments with --resolve, a positive id and declined then returns ResolveFinding declining the id", property: func(id uint16) bool {
			got, err := ParseReviewArguments([]string{"--resolve", strconv.Itoa(int(id) + 1), "declined"})
			return err == nil && reflect.DeepEqual(got, ResolveFinding{Resolution: Resolution{ID: FindingID(id) + 1, Settlement: Declined{}}})
		}},
		{name: "when ParseReviewArguments with an argument but no --resolve then returns an error naming the argument", property: func(argument string) bool {
			_, err := ParseReviewArguments([]string{"x" + argument})
			return strings.HasSuffix(fmt.Sprint(err), fmt.Sprintf("takes no argument %q", "x"+argument))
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

func TestParseReviewArguments(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    ReviewArguments
		wantErr string
	}{
		{name: "when ParseReviewArguments with no arguments then returns ReadFindings", args: []string{}, want: ReadFindings{}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --resolve 1 accepted then returns ResolveFinding accepting the first finding", args: []string{"--resolve", "1", "accepted"}, want: ResolveFinding{Resolution: Resolution{ID: 1, Settlement: Accepted{}}}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --resolve 2 declined then returns ResolveFinding declining the second finding", args: []string{"--resolve", "2", "declined"}, want: ResolveFinding{Resolution: Resolution{ID: 2, Settlement: Declined{}}}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --resolve, the largest int as id and accepted then returns ResolveFinding accepting the id", args: []string{"--resolve", strconv.Itoa(math.MaxInt), "accepted"}, want: ResolveFinding{Resolution: Resolution{ID: math.MaxInt, Settlement: Accepted{}}}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with an id that is not a number then returns an error naming it", args: []string{"--resolve", "one", "accepted"}, wantErr: `usage: aoni review --resolve <id> accepted|declined: "one" is not a whole number of 0 or more`},
		{name: "when ParseReviewArguments with --resolve and an id above the largest int then returns an error saying it is too large", args: []string{"--resolve", strconv.FormatUint(math.MaxInt+1, 10), "accepted"}, wantErr: "usage: aoni review --resolve <id> accepted|declined: " + strconv.FormatUint(math.MaxInt+1, 10) + " is too large to name a finding or a thread"},
		{name: "when ParseReviewArguments with a negative id then returns an error", args: []string{"--resolve", "-1", "accepted"}, wantErr: `usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: flag provided but not defined: -1`},
		{name: "when ParseReviewArguments with the id 0 then returns an error naming the id", args: []string{"--resolve", "0", "accepted"}, wantErr: `the id 0 names no finding: ids count the findings of the review from 1`},
		{name: "when ParseReviewArguments with an unknown resolution then returns an error naming it", args: []string{"--resolve", "1", "rejected"}, wantErr: `usage: aoni review --resolve <id> accepted|declined: the resolution "rejected" is neither accepted nor declined`},
		{name: "when ParseReviewArguments with no resolution then returns an error", args: []string{"--resolve", "1"}, wantErr: `usage: aoni review --resolve <id> accepted|declined: an id and a resolution are needed, and nothing more`},
		{name: "when ParseReviewArguments with no id then returns an error", args: []string{"--resolve", "accepted"}, wantErr: `usage: aoni review --resolve <id> accepted|declined: an id and a resolution are needed, and nothing more`},
		{name: "when ParseReviewArguments with an argument after the resolution then returns an error", args: []string{"--resolve", "1", "accepted", "now"}, wantErr: `usage: aoni review --resolve <id> accepted|declined: an id and a resolution are needed, and nothing more`},
		{name: "when ParseReviewArguments with --reply 1 then returns ReplyInThread of the first thread", args: []string{"--reply", "1"}, want: ReplyInThread{Thread: 1}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --reply 3 then returns ReplyInThread of the third thread", args: []string{"--reply", "3"}, want: ReplyInThread{Thread: 3}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --reply of the largest int then returns ReplyInThread of that thread", args: []string{"--reply", strconv.Itoa(math.MaxInt)}, want: ReplyInThread{Thread: math.MaxInt}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --reply 0 then returns an error naming the thread", args: []string{"--reply", "0"}, wantErr: `the thread 0 names no thread: threads count from 1`},
		{name: "when ParseReviewArguments with --reply of a thread above the largest int then returns an error saying it is too large", args: []string{"--reply", strconv.FormatUint(math.MaxInt+1, 10)}, wantErr: "usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: invalid value \"" + strconv.FormatUint(math.MaxInt+1, 10) + "\" for flag -reply: " + strconv.FormatUint(math.MaxInt+1, 10) + " is too large to name a finding or a thread"},
		{name: "when ParseReviewArguments with --reply of a thread that is not a number then returns an error", args: []string{"--reply", "one"}, wantErr: `usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: invalid value "one" for flag -reply: `},
		{name: "when ParseReviewArguments with --reply and an argument after the thread then returns an error", args: []string{"--reply", "1", "agree"}, wantErr: `usage: aoni review --reply <thread>: a thread is needed, and nothing more`},
		{name: "when ParseReviewArguments with --reply and --resolve then returns an error", args: []string{"--resolve", "--reply", "1"}, wantErr: `usage: aoni review --reply <thread>: a thread is needed, and nothing more`},
		{name: "when ParseReviewArguments with --dispute 1 then returns DisputeFinding of the first finding", args: []string{"--dispute", "1"}, want: DisputeFinding{ID: 1}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --dispute 3 then returns DisputeFinding of the third finding", args: []string{"--dispute", "3"}, want: DisputeFinding{ID: 3}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --dispute of the largest int then returns DisputeFinding of that finding", args: []string{"--dispute", strconv.Itoa(math.MaxInt)}, want: DisputeFinding{ID: math.MaxInt}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --dispute 0 then returns an error naming the id", args: []string{"--dispute", "0"}, wantErr: `the id 0 names no finding: ids count the findings of the review from 1`},
		{name: "when ParseReviewArguments with --dispute -1 then returns an error naming the id", args: []string{"--dispute", "-1"}, wantErr: `usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: invalid value "-1" for flag -dispute: `},
		{name: "when ParseReviewArguments with --dispute of an id above the largest int then returns an error saying it is too large", args: []string{"--dispute", strconv.FormatUint(math.MaxInt+1, 10)}, wantErr: "usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: invalid value \"" + strconv.FormatUint(math.MaxInt+1, 10) + "\" for flag -dispute: " + strconv.FormatUint(math.MaxInt+1, 10) + " is too large to name a finding or a thread"},
		{name: "when ParseReviewArguments with --dispute of an id that is not a number then returns an error", args: []string{"--dispute", "one"}, wantErr: `usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: invalid value "one" for flag -dispute: `},
		{name: "when ParseReviewArguments with --dispute of an id that is not whole then returns an error", args: []string{"--dispute", "1.5"}, wantErr: `usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: invalid value "1.5" for flag -dispute: `},
		{name: "when ParseReviewArguments with --dispute and no id then returns an error", args: []string{"--dispute"}, wantErr: `usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: flag needs an argument: -dispute`},
		{name: "when ParseReviewArguments with --dispute and an argument after the id then returns an error", args: []string{"--dispute", "1", "2"}, wantErr: `usage: aoni review --dispute <id>: an id is needed, and nothing more`},
		{name: "when ParseReviewArguments with --dispute and --resolve then returns an error", args: []string{"--resolve", "--dispute", "1"}, wantErr: `usage: aoni review --dispute <id>: an id is needed, and nothing more`},
		{name: "when ParseReviewArguments with --dispute and --reply then returns an error", args: []string{"--reply", "1", "--dispute", "1"}, wantErr: `usage: aoni review --dispute <id>: an id is needed, and nothing more`},
		{name: "when ParseReviewArguments with an unknown flag then returns an error", args: []string{"--settle", "1", "accepted"}, wantErr: `usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: flag provided but not defined: -settle`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReviewArguments(tt.args)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseReviewArgumentsUsage(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "when ParseReviewArguments with -h then returns UsageError", args: []string{"-h"}},
		{name: "when ParseReviewArguments with --help then returns UsageError", args: []string{"--help"}},
		{name: "when ParseReviewArguments with --help after --resolve then returns UsageError", args: []string{"--resolve", "--help", "1", "accepted"}},
		{name: "when ParseReviewArguments with an unknown flag then returns UsageError", args: []string{"--settle"}},
		{name: "when ParseReviewArguments with an argument but no --resolve then returns UsageError", args: []string{"2"}},
		{name: "when ParseReviewArguments with --resolve and an id that is not a number then returns UsageError", args: []string{"--resolve", "one", "accepted"}},
		{name: "when ParseReviewArguments with --resolve and an id that is not whole then returns UsageError", args: []string{"--resolve", "1.5", "accepted"}},
		{name: "when ParseReviewArguments with --resolve and a negative id then returns UsageError", args: []string{"--resolve", "-1", "accepted"}},
		{name: "when ParseReviewArguments with --resolve and a negative id after -- then returns UsageError", args: []string{"--resolve", "--", "-1", "accepted"}},
		{name: "when ParseReviewArguments with --resolve and an id above the largest int then returns UsageError", args: []string{"--resolve", "9223372036854775808", "accepted"}},
		{name: "when ParseReviewArguments with --resolve and an id above the largest uint then returns UsageError", args: []string{"--resolve", "18446744073709551616", "accepted"}},
		{name: "when ParseReviewArguments with --resolve and the largest uint as id then returns UsageError", args: []string{"--resolve", "18446744073709551615", "accepted"}},
		{name: "when ParseReviewArguments with --resolve and an unknown resolution then returns UsageError", args: []string{"--resolve", "1", "rejected"}},
		{name: "when ParseReviewArguments with --resolve, the id 0 and an unknown resolution then returns UsageError", args: []string{"--resolve", "0", "rejected"}},
		{name: "when ParseReviewArguments with --resolve and no resolution then returns UsageError", args: []string{"--resolve", "1"}},
		{name: "when ParseReviewArguments with --resolve and no id then returns UsageError", args: []string{"--resolve", "accepted"}},
		{name: "when ParseReviewArguments with --resolve and no arguments then returns UsageError", args: []string{"--resolve"}},
		{name: "when ParseReviewArguments with --resolve and an argument after the resolution then returns UsageError", args: []string{"--resolve", "1", "accepted", "extra"}},
		{name: "when ParseReviewArguments with --dispute and an id that is not a number then returns UsageError", args: []string{"--dispute", "one"}},
		{name: "when ParseReviewArguments with --dispute and an id that is not whole then returns UsageError", args: []string{"--dispute", "1.5"}},
		{name: "when ParseReviewArguments with --dispute and a negative id then returns UsageError", args: []string{"--dispute", "-1"}},
		{name: "when ParseReviewArguments with --dispute and an id above the largest int then returns UsageError", args: []string{"--dispute", "9223372036854775808"}},
		{name: "when ParseReviewArguments with --dispute and the largest uint as id then returns UsageError", args: []string{"--dispute", "18446744073709551615"}},
		{name: "when ParseReviewArguments with --dispute and an id above the largest uint then returns UsageError", args: []string{"--dispute", "18446744073709551616"}},
		{name: "when ParseReviewArguments with --dispute and no id then returns UsageError", args: []string{"--dispute"}},
		{name: "when ParseReviewArguments with --dispute and an argument after the id then returns UsageError", args: []string{"--dispute", "1", "2"}},
		{name: "when ParseReviewArguments with --reply and a negative thread then returns UsageError", args: []string{"--reply", "-1"}},
		{name: "when ParseReviewArguments with --reply and a thread above the largest int then returns UsageError", args: []string{"--reply", "9223372036854775808"}},
		{name: "when ParseReviewArguments with --reply and the largest uint as thread then returns UsageError", args: []string{"--reply", "18446744073709551615"}},
		{name: "when ParseReviewArguments with --reply and a thread above the largest uint then returns UsageError", args: []string{"--reply", "18446744073709551616"}},
		{name: "when ParseReviewArguments with --reply and a thread that is not a number then returns UsageError", args: []string{"--reply", "one"}},
		{name: "when ParseReviewArguments with --reply and an argument after the thread then returns UsageError", args: []string{"--reply", "1", "agree"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReviewArguments(tt.args)

			if _, usage := err.(UsageError); got != nil || !usage {
				t.Errorf("got %#v, %#v, want nil, UsageError", got, err)
			}
		})
	}
}

func TestParseReviewArgumentsNamingNothing(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "when ParseReviewArguments with --resolve 0 accepted then returns an error that is not UsageError naming the id", args: []string{"--resolve", "0", "accepted"}, wantErr: "the id 0 names no finding: ids count the findings of the review from 1"},
		{name: "when ParseReviewArguments with --dispute 0 then returns an error that is not UsageError naming the id", args: []string{"--dispute", "0"}, wantErr: "the id 0 names no finding: ids count the findings of the review from 1"},
		{name: "when ParseReviewArguments with --reply 0 then returns an error that is not UsageError naming the thread", args: []string{"--reply", "0"}, wantErr: "the thread 0 names no thread: threads count from 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReviewArguments(tt.args)

			if _, usage := err.(UsageError); got != nil || usage || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %#v, want nil, %v", got, err, tt.wantErr)
			}
		})
	}
}
