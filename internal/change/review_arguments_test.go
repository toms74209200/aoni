//go:build small

package change

import (
	"fmt"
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
		{name: "when ParseReviewArguments with an id that is not a number then returns an error naming it", args: []string{"--resolve", "one", "accepted"}, wantErr: `the id "one" is not a number: `},
		{name: "when ParseReviewArguments with a negative id then returns an error", args: []string{"--resolve", "-1", "accepted"}, wantErr: `usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: flag provided but not defined: -1`},
		{name: "when ParseReviewArguments with the id 0 then returns an error naming the id", args: []string{"--resolve", "0", "accepted"}, wantErr: `the id 0 names no finding: ids count the findings of the review from 1`},
		{name: "when ParseReviewArguments with an unknown resolution then returns an error naming it", args: []string{"--resolve", "1", "rejected"}, wantErr: `the resolution "rejected" is neither accepted nor declined`},
		{name: "when ParseReviewArguments with no resolution then returns an error", args: []string{"--resolve", "1"}, wantErr: `usage: aoni review --resolve <id> accepted|declined: an id and a resolution are needed, and nothing more`},
		{name: "when ParseReviewArguments with no id then returns an error", args: []string{"--resolve", "accepted"}, wantErr: `usage: aoni review --resolve <id> accepted|declined: an id and a resolution are needed, and nothing more`},
		{name: "when ParseReviewArguments with an argument after the resolution then returns an error", args: []string{"--resolve", "1", "accepted", "now"}, wantErr: `usage: aoni review --resolve <id> accepted|declined: an id and a resolution are needed, and nothing more`},
		{name: "when ParseReviewArguments with --reply 1 then returns ReplyInThread of the first thread", args: []string{"--reply", "1"}, want: ReplyInThread{Thread: 1}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --reply 3 then returns ReplyInThread of the third thread", args: []string{"--reply", "3"}, want: ReplyInThread{Thread: 3}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --reply 0 then returns an error naming the thread", args: []string{"--reply", "0"}, wantErr: `the thread 0 names no thread: threads count from 1`},
		{name: "when ParseReviewArguments with --reply of a thread that is not a number then returns an error", args: []string{"--reply", "one"}, wantErr: `usage: aoni review [--resolve <id> accepted|declined | --reply <thread> | --dispute <id>]: invalid value "one" for flag -reply: `},
		{name: "when ParseReviewArguments with --reply and an argument after the thread then returns an error", args: []string{"--reply", "1", "agree"}, wantErr: `usage: aoni review --reply <thread>: a thread is needed, and nothing more`},
		{name: "when ParseReviewArguments with --reply and --resolve then returns an error", args: []string{"--resolve", "--reply", "1"}, wantErr: `usage: aoni review --reply <thread>: a thread is needed, and nothing more`},
		{name: "when ParseReviewArguments with --dispute 1 then returns DisputeFinding of the first finding", args: []string{"--dispute", "1"}, want: DisputeFinding{ID: 1}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --dispute 3 then returns DisputeFinding of the third finding", args: []string{"--dispute", "3"}, want: DisputeFinding{ID: 3}, wantErr: `<nil>`},
		{name: "when ParseReviewArguments with --dispute 0 then returns an error naming the id", args: []string{"--dispute", "0"}, wantErr: `the id 0 names no finding: ids count the findings of the review from 1`},
		{name: "when ParseReviewArguments with --dispute -1 then returns an error naming the id", args: []string{"--dispute", "-1"}, wantErr: `the id -1 names no finding: ids count the findings of the review from 1`},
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

func TestParseReviewArgumentsHelp(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "when ParseReviewArguments with -h then returns HelpAsked", args: []string{"-h"}},
		{name: "when ParseReviewArguments with --help then returns HelpAsked", args: []string{"--help"}},
		{name: "when ParseReviewArguments with --help after --resolve then returns HelpAsked", args: []string{"--resolve", "--help", "1", "accepted"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReviewArguments(tt.args)

			if _, asked := err.(HelpAsked); got != nil || !asked {
				t.Errorf("got %#v, %#v, want nil, HelpAsked", got, err)
			}
		})
	}
}

func TestParseReviewArgumentsNotHelp(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "when ParseReviewArguments with an unknown flag then returns an error that is not HelpAsked", args: []string{"--settle"}},
		{name: "when ParseReviewArguments with --dispute and no id then returns an error that is not HelpAsked", args: []string{"--dispute"}},
		{name: "when ParseReviewArguments with an argument but no --resolve then returns an error that is not HelpAsked", args: []string{"2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseReviewArguments(tt.args)

			if _, asked := err.(HelpAsked); err == nil || asked {
				t.Errorf("got %#v, want an error that is not HelpAsked", err)
			}
		})
	}
}
