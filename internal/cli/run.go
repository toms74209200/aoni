package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"iter"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func Run(args []string, head func() (change.Branches, error), commonDir func() (string, error), creation func(string) (change.Creation, error), topLevel func() (string, error), workingTree func() (string, error), headTree func() (string, error), approvedOnTrunk func(string, change.Known, change.Approval) (change.Decision, change.AttemptsRead, error), alreadyOnTrunk func(string, change.Known, change.PR) (change.Decision, error), mergePullRequest func(change.PullRequestNumber, change.MergeMethod) error, readProcess func(string) change.ProcessFiles, open func(string, string, change.Known) ledger.Ledger, changed func(change.Known, change.Tree) (string, error), changedLines func(change.Known) (string, error), subjects func(change.Known) (string, error), writtenByChange func(change.Known, change.Placement) (change.Locating, error), writtenSince func(change.Known, change.Kept, change.Locating) (change.Lateness, error), runCheck func(string, change.Command) (change.Exited, error), runCostCheck func(string, change.Command, change.Records) (change.Exited, error), recordHappening func(string, change.ChangeName, change.Happening, ...change.Happening) error, recordOnce func(string, change.ChangeName, change.Seen) (change.Telling, error), readTelemetry func(string, change.Whose) ([]change.Event, error), openUnnamed func() (io.ReadWriteCloser, error), readReceived func() iter.Seq2[change.Received, error], overNetwork func(time.Duration) (context.Context, context.CancelFunc), readSharings func(context.Context, change.RemoteHeads) ([]change.RemoteSharing, error), sendTelemetry func(context.Context, string, string, change.Instant, time.Time, func(change.Whose) ([]change.Event, error)) change.Delivering, receiveTelemetry func(context.Context, string, string) change.Taking, clearTelemetry func(context.Context, string, []string) change.Clearing, archiveTelemetry func(context.Context, string, time.Time, func() (io.ReadWriteCloser, error)) iter.Seq[change.Archiving], clearExceptions func(string, change.ExceptionsFile) error, readExceptions func(string, change.ExceptionsFile) change.LedgerRead, writeSetting func(string, change.Setting) change.SettingWriting, treeOf func(change.Hash) (string, error), keep func(string, string, change.Keeping) error, drop func(string, string) change.Dropping, now func() time.Time, sleep func(time.Duration), random func() float64, lookupEnv func(string) (string, bool), gitDir func() (string, error), readTranscript func(string) (change.Transcripts, error), openOffsets func(string) ledger.Offsets, statStdin func() (fs.FileInfo, error), stdin io.Reader, stdout io.Writer, stderr io.Writer) (int, error) {
	readHead := head
	head, commonDir, topLevel = sync.OnceValues(readHead), sync.OnceValues(commonDir), sync.OnceValues(topLevel)
	snapshot := func() func() (change.ProcessFiles, error) {
		return sync.OnceValues(func() (change.ProcessFiles, error) {
			root, err := topLevel()
			if err != nil {
				return change.ProcessFiles{}, fmt.Errorf("cannot find the root of the repository: %w", err)
			}
			return readProcess(root), nil
		})
	}
	process := snapshot()
	readPolicies := func() ([]change.PolicyFile, error) {
		files, err := process()
		if err != nil {
			return nil, err
		}
		return change.ParseReadable[change.PolicyFile](files.Policies)
	}
	readChecks := func() ([]change.Check, error) {
		read, err := process()
		if err != nil {
			return nil, err
		}
		files, err := change.ParseReadable[change.CheckFile](read.Checks)
		if err != nil {
			return nil, fmt.Errorf("cannot read the configuration of the checks: %w", err)
		}
		return change.ParseChecks(files)
	}
	readRules := func() ([]change.Rule, error) {
		read, err := process()
		if err != nil {
			return nil, err
		}
		files, err := change.ParseReadable[change.RuleFile](read.Rules)
		if err != nil {
			return nil, fmt.Errorf("cannot read the configuration of the rules: %w", err)
		}
		return change.ParseRules(files)
	}
	flags := flag.NewFlagSet("aoni", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	spelled := []string{}
	for _, name := range []string{"v", "version"} {
		flags.BoolFunc(name, "print the version", func(value string) error {
			if value != "true" {
				return fmt.Errorf("-%s takes no value", name)
			}
			spelled = append(spelled, "version")
			return nil
		})
	}
	err := flags.Parse(args)
	asked := append(spelled, flags.Args()...)
	if errors.Is(err, flag.ErrHelp) {
		asked, err = []string{"help"}, nil
	}
	if err != nil {
		return 2, err
	}
	printed := map[string]string{"help": helpText, "version": Version + "\n"}
	if text, printing := printed[strings.Join(asked, " ")]; printing {
		if _, err := io.WriteString(stdout, text); err != nil {
			return 2, fmt.Errorf("cannot write the %s: %w", asked[0], err)
		}
		return 0, nil
	}
	first := strings.Join(asked[:min(len(asked), 1)], "")
	type afterGuard func(found map[change.ChangeName][]change.Found) error
	untraced := func(map[change.ChangeName][]change.Found) error { return nil }
	spend := func() (afterGuard, int, error) {
		info, err := statStdin()
		if err != nil {
			return nil, 2, fmt.Errorf("cannot inspect stdin: %w", err)
		}
		input, err := change.ReadHookInput(info.Mode(), func() ([]byte, error) {
			return io.ReadAll(stdin)
		})
		if err != nil {
			return nil, 2, fmt.Errorf("cannot read the input of the hook: %w", err)
		}
		named := change.ParseStopInput(input)
		switch t := named.(type) {
		case change.NoTranscript:
			return untraced, 0, nil
		case change.NamedTranscript:
			dir, err := gitDir()
			if err != nil {
				return nil, 2, fmt.Errorf("cannot find the git directory of the working tree: %w", err)
			}
			branches, err := head()
			if err != nil {
				return nil, 2, fmt.Errorf("cannot read HEAD from git: %w", err)
			}
			record := func(change.Tokens) change.Recording { return change.Recorded{} }
			trace := func(change.Instant, []change.Use) afterGuard { return untraced }
			switch h := change.ParseHead(branches).(type) {
			case change.ChangeBranch:
				common, err := commonDir()
				if err != nil {
					return nil, 2, fmt.Errorf("cannot find the git directory: %w", err)
				}
				created, err := creation(h.Name)
				if err != nil {
					return nil, 2, fmt.Errorf("cannot read the creation of the branch from its reflog: %w", err)
				}
				switch c := created.(type) {
				case change.Known:
					changeLedger := open(common, h.Name, c)
					record = changeLedger.Spend
					trace = func(seen change.Instant, uses []change.Use) afterGuard {
						if len(uses) == 0 {
							return untraced
						}
						of := change.ChangeName{Branch: h.Name, ID: changeLedger.Name}
						return func(found map[change.ChangeName][]change.Found) error {
							_, err := recordOnce(common, of, change.TokenReading{Seen: seen, Uses: uses, Found: found[of]})
							return err
						}
					}
				case change.Lost:
				}
			case change.DefaultBranch, change.Detached:
			}
			kept := openOffsets(dir)
			holding := kept.Hold()
			switch held := holding.(type) {
			case change.Held:
				transcripts, err := readTranscript(t.Path)
				seen := change.Instant(now().UnixMilli())
				var tokens change.Tokens
				var uses []change.Use
				if err == nil {
					var offsets change.Offsets
					offsets, err = change.ParseOffsets(kept.Read())
					if err == nil {
						var moved change.Offsets
						tokens, uses, moved = offsets.Read(t, transcripts)
						if moveErr := kept.Move(moved); moveErr != nil {
							err = fmt.Errorf("cannot keep where the stop finished reading the transcript %q: %w", t.Path, moveErr)
						}
					}
				}
				if releaseErr := held.Release(); releaseErr != nil {
					err = errors.Join(err, fmt.Errorf("cannot release the offsets of the transcripts: %w", releaseErr))
				}
				if err != nil {
					return nil, 2, err
				}
				switch r := record(tokens).(type) {
				case change.Recorded:
				case change.Preempted:
					return nil, 2, fmt.Errorf("another stop recorded its tokens in the place of the tokens of the transcript %q", t.Path)
				case change.RecordFailed:
					return nil, 2, fmt.Errorf("cannot record the tokens of the transcript %q: %w", t.Path, r.Err)
				}
				return trace(seen, uses), 0, nil
			case change.Unheld:
				return nil, 2, fmt.Errorf("cannot hold the offsets of the transcripts: %w", held.Err)
			}
			return nil, 2, fmt.Errorf("the offsets of the transcripts were not held: %v", holding)
		}
		return nil, 2, fmt.Errorf("the input of the hook was not parsed: %v", named)
	}
	hooks := map[string]struct {
		spend  func() (afterGuard, int, error)
		guard  []string
		passed hookAnswer
	}{
		"hook edit": {spend: func() (afterGuard, int, error) { return untraced, 0, nil }, guard: []string{"guard", "edit"}, passed: letting{}},
		"hook task": {spend: spend, guard: []string{"guard", "task"}, passed: blocking{reason: "aoni guard task passed and the change is in AgentReview; run aoni next for what to do there"}},
	}
	if hook, hooked := hooks[strings.Join(asked, " ")]; hooked {
		var written strings.Builder
		trace, code, err := hook.spend()
		if err == nil {
			found := map[change.ChangeName][]change.Found{}
			code, err = Run(hook.guard, readHead, commonDir, creation, topLevel, workingTree, headTree, approvedOnTrunk, alreadyOnTrunk, mergePullRequest, readProcess, open, changed, changedLines, subjects, writtenByChange, writtenSince, runCheck, runCostCheck, recordHappening, func(dir string, of change.ChangeName, seen change.Seen) (change.Telling, error) {
				switch s := seen.(type) {
				case change.Found:
					found[of] = append(found[of], s)
				case change.AttemptsSeen, change.ChangeMerge, change.ProcessVersion, change.TokenReading:
				}
				return recordOnce(dir, of, seen)
			}, readTelemetry, openUnnamed, readReceived, overNetwork, readSharings, sendTelemetry, receiveTelemetry, clearTelemetry, archiveTelemetry, clearExceptions, readExceptions, writeSetting, treeOf, keep, drop, now, sleep, random, lookupEnv, gitDir, readTranscript, openOffsets, statStdin, strings.NewReader(""), io.Discard, &written)
			if unrecorded := trace(found); unrecorded != nil {
				fmt.Fprintf(&written, "cannot record the tokens of the stop in the telemetry, which changes nothing else: %s\n", unrecorded)
			}
		}
		report := written.String()
		var answer hookAnswer
		switch err.(type) {
		case nil:
			answer = hook.passed
		case sentBack:
			report += fmt.Sprintf("Error: %s\n", err)
			answer = blocking{reason: report}
		default:
			report += fmt.Sprintf("Error: %s\n", err)
			answer = showing{message: report}
		}
		output := struct {
			Code   int    `json:"code"`
			Report string `json:"report"`
			*blocked
			SystemMessage string `json:"systemMessage,omitempty"`
		}{Code: code, Report: report}
		switch a := answer.(type) {
		case letting:
		case blocking:
			output.blocked = &blocked{Decision: "block", Reason: a.reason, FollowupMessage: a.reason, AdditionalContext: a.reason}
		case showing:
			output.SystemMessage = a.message
		}
		if err := json.NewEncoder(stdout).Encode(output); err != nil {
			return 2, fmt.Errorf("cannot write the answer of the hook: %w", err)
		}
		return 0, nil
	}
	if first == "policies" {
		options := flag.NewFlagSet("aoni policies", flag.ContinueOnError)
		options.SetOutput(io.Discard)
		sessionStart := options.Bool("json", false, "answer the SessionStart hook of Claude Code")
		if err := options.Parse(asked[1:]); err != nil {
			return 2, fmt.Errorf("usage: aoni policies [--json]: %w", err)
		}
		write := map[bool]func(string) error{
			false: func(text string) error {
				_, err := io.WriteString(stdout, text)
				return err
			},
			true: func(text string) error {
				type context struct {
					HookEventName     string `json:"hookEventName"`
					AdditionalContext string `json:"additionalContext"`
				}
				return json.NewEncoder(stdout).Encode(struct {
					HookSpecificOutput context `json:"hookSpecificOutput"`
					AdditionalContext  string  `json:"additional_context"`
				}{HookSpecificOutput: context{HookEventName: "SessionStart", AdditionalContext: text}, AdditionalContext: text})
			},
		}[*sessionStart]
		if options.NArg() > 0 {
			return 2, fmt.Errorf("usage: aoni policies [--json]: aoni policies takes no argument %q", options.Arg(0))
		}
		files, err := readPolicies()
		if err != nil {
			return 2, fmt.Errorf("cannot read the policies: %w", err)
		}
		policies, err := change.ParsePolicies(files)
		if err != nil {
			return 2, err
		}
		if err := write(policies.Text()); err != nil {
			return 2, fmt.Errorf("cannot write the policies: %w", err)
		}
		return 0, nil
	}
	exchange := func(ctx context.Context, with func(string, string, change.Instant) error) (string, change.Exchange) {
		dir, err := commonDir()
		if err != nil {
			return "", change.ExchangeFailed{Err: fmt.Errorf("cannot find the git directory: %w", err)}
		}
		branches, err := head()
		if err != nil {
			return "", change.ExchangeFailed{Err: fmt.Errorf("cannot read the default branches of the remotes from git: %w", err)}
		}
		sharings, err := readSharings(ctx, branches.RemoteHeads)
		if err != nil {
			return "", change.ExchangeFailed{Err: fmt.Errorf("cannot read share-since of the remotes: %w", err)}
		}
		return dir, change.ParseExchange(sharings, func(remote string, since change.Instant) error {
			return with(dir, remote, since)
		})
	}
	send := func(ctx context.Context, dir string, remote string, since change.Instant) error {
		switch d := sendTelemetry(ctx, dir, remote, since, now(), func(whose change.Whose) ([]change.Event, error) {
			return readTelemetry(dir, whose)
		}).(type) {
		case change.DeliveryFailed:
			return d.Err
		case change.NothingNew, change.Delivered:
		}
		return nil
	}
	share := func(state change.State, code int) (int, error) {
		switch state.(type) {
		case change.PR, change.Merged, change.Abandoned:
		case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.HumanReview, change.Failing, change.Stuck:
			return code, nil
		}
		ctx, stop := overNetwork(10 * time.Second)
		defer stop()
		_, exchanged := exchange(ctx, func(dir string, remote string, since change.Instant) error {
			return send(ctx, dir, remote, since)
		})
		switch e := exchanged.(type) {
		case change.ExchangeFailed:
			if _, err := fmt.Fprintf(stderr, "cannot share the telemetry, which changes nothing else: %s\n", e.Err); err != nil {
				return 2, fmt.Errorf("cannot report that the telemetry was not shared: %w", err)
			}
		case change.NobodyShares, change.Exchanged:
		}
		return code, nil
	}
	nobodyShares := errors.New("no remote shares the telemetry: none has share-since under [telemetry] in .shampoo/settings.toml on its default branch, as this clone last fetched it")
	if strings.Join(asked, " ") == "telemetry sync" {
		ctx, stop := overNetwork(10 * time.Minute)
		defer stop()
		dir, exchanged := exchange(ctx, func(dir string, remote string, since change.Instant) error {
			err := send(ctx, dir, remote, since)
			switch t := receiveTelemetry(ctx, dir, remote).(type) {
			case change.TakingFailed:
				return errors.Join(err, t.Err)
			case change.SomeUntaken:
				for _, ref := range t.Refs {
					_, reportErr := fmt.Fprintf(stderr, "not received from the remote %q, as this clone holds something else there: %s\n", remote, ref)
					err = errors.Join(err, reportErr)
				}
			case change.AllTaken:
			}
			return err
		})
		switch e := exchanged.(type) {
		case change.NobodyShares:
			return 1, nobodyShares
		case change.ExchangeFailed:
			return 2, fmt.Errorf("cannot share the telemetry: %w", e.Err)
		case change.Exchanged:
			switch c := clearTelemetry(ctx, dir, e.Remotes).(type) {
			case change.ClearingFailed:
				return 2, fmt.Errorf("cannot delete from this clone what the archives hold: %w", c.Err)
			case change.Cleared:
				for _, ref := range c.Lacking {
					if _, err := fmt.Fprintf(stderr, "kept %s, which is gone from the remotes: the archive of its month lacks a line of it\n", ref); err != nil {
						return 2, fmt.Errorf("cannot report what is kept: %w", err)
					}
				}
			}
		}
		return 0, nil
	}
	if strings.Join(asked, " ") == "telemetry archive" {
		ctx, stop := overNetwork(10 * time.Minute)
		defer stop()
		_, exchanged := exchange(ctx, func(_ string, remote string, _ change.Instant) error {
			failed := []error{}
			for step := range archiveTelemetry(ctx, remote, now(), openUnnamed) {
				switch s := step.(type) {
				case change.ArchivingFailed:
					failed = append(failed, s.Err)
				case change.LeftOut:
					if _, err := fmt.Fprintf(stderr, "left as it is on the remote %q: %s: %s\n", remote, s.Ref, s.Why); err != nil {
						return errors.Join(append(failed, err)...)
					}
				case change.Replacing:
					refs := "1 ref"
					if len(s.Refs) > 1 {
						refs = fmt.Sprintf("%d refs", len(s.Refs))
					}
					if _, err := fmt.Fprintf(stderr, "deleting %s on the remote %q, whose records are in %s from then on\n", refs, remote, s.Archive.Name); err != nil {
						return errors.Join(append(failed, err)...)
					}
				}
			}
			return errors.Join(failed...)
		})
		switch e := exchanged.(type) {
		case change.NobodyShares:
			return 1, nobodyShares
		case change.ExchangeFailed:
			return 2, fmt.Errorf("cannot archive the telemetry: %w", e.Err)
		case change.Exchanged:
		}
		return 0, nil
	}
	if strings.Join(asked, " ") == "telemetry" {
		dir, err := commonDir()
		if err != nil {
			return 2, fmt.Errorf("cannot find the git directory: %w", err)
		}
		recorded, err := readTelemetry(dir, change.EveryChange{})
		if err != nil {
			return 2, fmt.Errorf("cannot read the telemetry: %w", err)
		}
		held := func(yield func(change.PlacedRecord, error) bool) {
			for record, err := range change.ParseHistory(recorded).Placed() {
				if !yield(record, err) {
					return
				}
			}
			for what, err := range readReceived() {
				if err != nil {
					yield(change.PlacedRecord{}, fmt.Errorf("cannot read the telemetry received: %w", err))
					return
				}
				switch r := what.(type) {
				case change.PlacedRecord:
					if !yield(r, nil) {
						return
					}
				case change.LeftOut:
					if _, err := fmt.Fprintf(stderr, "left out of %s: %s\n", r.Ref, r.Why); err != nil {
						yield(change.PlacedRecord{}, fmt.Errorf("cannot report what is left out: %w", err))
						return
					}
				}
			}
		}
		lines := bufio.NewWriter(stdout)
		for record, err := range change.Handout(held, 16<<20, openUnnamed) {
			if err != nil {
				return 2, err
			}
			if _, err := fmt.Fprintf(lines, "%s\n", record); err != nil {
				return 2, fmt.Errorf("cannot write the telemetry: %w", err)
			}
		}
		if err := lines.Flush(); err != nil {
			return 2, fmt.Errorf("cannot write the telemetry: %w", err)
		}
		return 0, nil
	}
	if strings.Join(asked, " ") == "init" {
		root, err := topLevel()
		if err != nil {
			return 2, fmt.Errorf("cannot find the root of the repository to write .shampoo/ at: %w", err)
		}
		input, err := io.ReadAll(stdin)
		if err != nil {
			return 2, fmt.Errorf("cannot read the input of init: %w", err)
		}
		setup, err := change.ParseSetup(input)
		if err != nil {
			return 2, err
		}
		read, err := readPolicies()
		if err != nil {
			return 2, fmt.Errorf("cannot read the policies: %w", err)
		}
		found, err := change.ParsePolicies(read)
		if err != nil {
			return 2, err
		}
		files := setup.Settings()
		report := struct {
			Written []string `json:"written"`
			Kept    []string `json:"kept"`
		}{Written: []string{}, Kept: []string{}}
		written := change.Policies{}
		for _, file := range files {
			switch w := writeSetting(root, file).(type) {
			case change.SettingWritten:
				report.Written = append(report.Written, w.Path)
				if recommended, isPolicy := file.(change.RecommendedPolicy); isPolicy {
					written = append(written, recommended.Policy())
				}
			case change.SettingKept:
				report.Kept = append(report.Kept, w.Path)
			case change.SettingUnwritten:
				return 2, fmt.Errorf("cannot write %s: %w", w.Path, w.Err)
			}
		}
		if err := json.NewEncoder(stdout).Encode(report); err != nil {
			return 2, fmt.Errorf("cannot write the report of init: %w", err)
		}
		if _, err := fmt.Fprint(stderr, append(found, written...).ReviewNotice()); err != nil {
			return 2, fmt.Errorf("cannot write the notice of no policy marked for review: %w", err)
		}
		return 0, nil
	}
	squashed := func(created change.Known, then func() (int, error)) (int, error) {
		log, err := subjects(created)
		if err != nil {
			return 2, fmt.Errorf("cannot read the commits of the branch since its creation: %w", err)
		}
		listed, err := change.ParseSubjects(log)
		if err != nil {
			return 2, fmt.Errorf("git gave no commits of the branch: %w", err)
		}
		switch s := change.ParseSquash(listed).(type) {
		case change.Unsquashed:
			return 1, fmt.Errorf("the commit %s %q on the branch is left to squash; the change moves into PR once git rebase --autosquash squashes it", s.Subject.Commit, s.Subject.Line)
		case change.Squashed:
		}
		return then()
	}
	kept := func(changeLedger ledger.Ledger, branch string, keeping change.Keeping, what string, then func() (int, error)) (int, error) {
		keepErr := keep(branch, changeLedger.Name, keeping)
		code, err := then()
		if keepErr != nil {
			return 2, errors.Join(err, fmt.Errorf("%s is recorded in the ledger, but git cannot point a ref of aoni's own at its tree, so git gc may drop that tree: %w", what, keepErr))
		}
		return code, err
	}
	settled := func() (change.SettingsFile, error) {
		files, err := process()
		if err != nil {
			return nil, err
		}
		switch f := files.Settings.(type) {
		case change.NoFile:
			return change.ParseSettingsFile(nil), nil
		case change.FileUnread:
			return nil, fmt.Errorf("cannot read .shampoo/settings.toml: %w", f.Err)
		case change.FileContent:
			return change.ParseSettingsFile(f), nil
		}
		return nil, fmt.Errorf(".shampoo/settings.toml was not read: %v", files.Settings)
	}
	costed := func(checks func() ([]change.Check, error)) func() (change.CostCheck, error) {
		return func() (change.CostCheck, error) {
			settings, err := settled()
			if err != nil {
				return nil, err
			}
			return change.ParseCostCheck(settings, checks)
		}
	}
	costedAmong := func(checks []change.Check) func() (change.CostCheck, error) {
		return costed(func() ([]change.Check, error) { return checks, nil })
	}
	chargedRules := func(changeLedger ledger.Ledger, transition ruleTransition, direction change.NextDirection, judged []change.Judged, rules []change.Rule) (change.RuleStop, func() (int, error), int, error) {
		judging := change.ParseJudgedRules(judged)
		switch j := judging.(type) {
		case change.Unruled:
			return change.WithinRules{}, func() (int, error) { return 0, nil }, 0, nil
		case change.Ruled:
			var watch change.FailureWatch
			switch faults := j.Run.Faults(); faults.(type) {
			case change.Faultless:
				watch = change.Unwatched{}
			case change.Faulted:
				settings, err := settled()
				if err != nil {
					return nil, nil, 2, err
				}
				parsed, err := change.ParseFailureWatch(settings)
				if err != nil {
					return nil, nil, 2, err
				}
				watch = parsed
			default:
				return nil, nil, 2, fmt.Errorf("the workflow failures of the rules were not told: %v", faults)
			}
			earlier, err := change.ParseRuleRuns(changeLedger.RuleRuns.Count(direction), func(index change.RuleRunIndex) change.LedgerRead {
				return changeLedger.RuleRuns.Read(direction, index)
			})
			if err != nil {
				return nil, nil, 2, err
			}
			current := change.TransitionRun{Transition: transition.transition, Rules: j.Run}
			charge := change.ParseRuleCharge(earlier, current, rules, transition.at, watch, transition.exceeded)
			return charge.Stop, func() (int, error) {
				switch r := changeLedger.RuleRuns.Record(direction, change.RuleRunIndex(len(earlier)), current).(type) {
				case change.Recorded:
				case change.Preempted:
					return 1, fmt.Errorf("another run of aoni guard recorded the rule run %d of this change first", len(earlier))
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record the violations and the workflow failures of the rules: %w", r.Err)
				default:
					return 2, fmt.Errorf("the rules of the run were not recorded: %v", r)
				}
				for _, burnt := range charge.Burnt {
					if _, err := fmt.Fprintln(stderr, burnt); err != nil {
						return 2, fmt.Errorf("cannot report the budget of a rule: %w", err)
					}
				}
				return 0, nil
			}, 0, nil
		}
		return nil, nil, 2, fmt.Errorf("the rules were not judged: %v", judging)
	}
	timed := func(changeLedger ledger.Ledger, direction change.NextDirection, elapsed []change.Elapsed, command string) (change.TimeStop, func() (int, error), int, error) {
		timing := change.ParseTiming(elapsed)
		switch t := timing.(type) {
		case change.Untimed:
			return change.InTime{}, func() (int, error) { return 0, nil }, 0, nil
		case change.Timed:
			settings, err := settled()
			if err != nil {
				return nil, nil, 2, err
			}
			keeping, err := change.ParseTimekeeping(settings)
			if err != nil {
				return nil, nil, 2, err
			}
			earlier, err := change.ParseOverruns(changeLedger.Timings(direction), func(index change.TimingIndex) change.LedgerRead {
				return changeLedger.Timing(direction, index)
			})
			if err != nil {
				return nil, nil, 2, err
			}
			current := t.Overruns(keeping.Sizes)
			charge := change.ParseTimeCharge(earlier, current, keeping)
			return charge.Stop, func() (int, error) {
				switch r := changeLedger.Time(direction, change.TimingIndex(len(earlier)), current).(type) {
				case change.Recorded:
				case change.Preempted:
					return 1, fmt.Errorf("another %s recorded a timed run of this change first", command)
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record whether the checks ran over the time of their size: %w", r.Err)
				default:
					return 2, fmt.Errorf("the timed run was not recorded: %v", r)
				}
				for _, burnt := range charge.Burnt {
					if _, err := fmt.Fprintf(stderr, "the check %q ran over the time of its size in %d of its latest %d runs, which reaches the budget of its time budget, { violations = %d, runs = %d }\n", burnt.Check, burnt.Overruns, burnt.Counted, burnt.Limit.Violations, burnt.Limit.Runs); err != nil {
						return 2, fmt.Errorf("cannot report the budget of a time budget: %w", err)
					}
				}
				return 0, nil
			}, 0, nil
		}
		return nil, nil, 2, fmt.Errorf("the checks were not timed: %v", timing)
	}
	checked := func(changeLedger ledger.Ledger, branch string, root string, transition ruleTransition, direction change.NextDirection, rules []change.Rule, command string, steps []change.Step) (change.Excepting, change.Ceiling, func() (int, error), int, error) {
		for _, step := range steps {
			for _, excepted := range step.Exceptions {
				if err := clearExceptions(root, excepted.Exceptions); err != nil {
					return change.Excepting{}, nil, nil, 2, fmt.Errorf("cannot remove %q, the exceptions file of the rule %q, before its check runs: %w", excepted.Exceptions.File, excepted.Rule, err)
				}
			}
		}
		charged := func(excepting change.Excepting, elapsed []change.Elapsed) (change.Ceiling, func() (int, error), int, error) {
			timeStop, timeRecord, code, err := timed(changeLedger, direction, elapsed, command)
			if err != nil {
				return nil, nil, code, err
			}
			transition.exceeded = excepting.Exceeded
			ruleStop, ruleRecord, code, err := chargedRules(changeLedger, transition, direction, excepting.Judged, rules)
			if err != nil {
				return nil, nil, code, err
			}
			return change.ParseCeiling(timeStop, ruleStop), func() (int, error) {
				for _, record := range []func() (int, error){timeRecord, ruleRecord} {
					if code, err := record(); err != nil {
						return code, err
					}
				}
				return 0, nil
			}, 0, nil
		}
		judged, elapsed, written := []change.Judged{}, []change.Elapsed{}, []change.Written{}
		var excepting change.Excepting
		var ceiling change.Ceiling = change.UnderCeilings{}
		record := func() (int, error) { return 0, nil }
		for _, step := range steps {
			switch ceiling.(type) {
			case change.OverCeilings:
				return excepting, ceiling, record, 0, nil
			case change.UnderCeilings:
			}
			switch r := change.ParseReadiness(step.Check, excepting.Judged).(type) {
			case change.SkippedCheck:
				judged = append(judged, r)
				excepting.Judged = append(excepting.Judged, r)
				continue
			case change.Ready:
			}
			exited, err := runCheck(root, step.Check.Command)
			if err != nil {
				return change.Excepting{}, nil, nil, 2, fmt.Errorf("cannot run the check %q: %w", step.Check.Name, err)
			}
			dir, err := commonDir()
			run, untold := change.ParseCheckRun(step.Check.Name, transition.transition, exited)
			err = errors.Join(err, untold)
			if err == nil {
				err = recordHappening(dir, change.ChangeName{Branch: branch, ID: changeLedger.Name}, run)
			}
			if err != nil {
				if _, err := fmt.Fprintf(stderr, "cannot record the run of the check %q in the telemetry, which changes nothing else: %s\n", step.Check.Name, err); err != nil {
					return change.Excepting{}, nil, nil, 2, fmt.Errorf("cannot report the run of a check left out of the telemetry: %w", err)
				}
			}
			elapsed = append(elapsed, change.Elapsed{Check: step.Check, Took: exited.Took})
			for _, judge := range step.Judges {
				switch j := judge.(type) {
				case change.ByDefault:
					judged = append(judged, change.DefaultJudged{Check: step.Check.Name, Exited: exited})
				case change.ByExit:
					judged = append(judged, change.ExitJudged{Check: step.Check.Name, Judge: j, Exited: exited})
				case change.ByCommand:
					verdict, err := runCheck(root, j.Command)
					if err != nil {
						return change.Excepting{}, nil, nil, 2, fmt.Errorf("cannot run the judge of the rule %q: %w", j.Rule, err)
					}
					judged = append(judged, change.CommandJudged{Check: step.Check.Name, Judge: j, Verdict: verdict})
				}
			}
			for _, excepted := range step.Exceptions {
				written = append(written, change.Written{Check: step.Check.Name, Exceptions: excepted, Read: readExceptions(root, excepted.Exceptions)})
			}
			excepting, err = change.ParseExceptions(written, judged)
			if err != nil {
				return change.Excepting{}, nil, nil, 2, err
			}
			charge, chargeRecord, code, err := charged(excepting, elapsed)
			if err != nil {
				return change.Excepting{}, nil, nil, code, err
			}
			ceiling, record = charge, chargeRecord
		}
		return excepting, ceiling, record, 0, nil
	}
	stopped := func(changeLedger ledger.Ledger, direction change.NextDirection, code int, cause error, c change.OverCeilings, recordRuns func() (int, error), command string) (int, error) {
		over := change.OverBudget{}
		for _, spent := range c.Checks {
			over.Checks = append(over.Checks, spent.Check)
			cause = errors.Join(cause, fmt.Errorf("the check %q ran over the time of its size in %d of its latest %d runs, which reaches the stop of its time budget, { violations = %d, runs = %d }", spent.Check, spent.Overruns, spent.Counted, spent.Limit.Violations, spent.Limit.Runs))
		}
		for _, reached := range c.Rules {
			if !slices.Contains(over.Rules, reached.RuleName()) {
				over.Rules = append(over.Rules, reached.RuleName())
			}
			cause = errors.Join(cause, errors.New(reached.String()))
		}
		cause = errors.Join(cause, errors.New("the change is in Stuck, for a human to direct through aoni answer"))
		if code, err := recordRuns(); err != nil {
			return code, errors.Join(cause, err)
		}
		recording := changeLedger.StopOverBudget(direction, over)
		switch r := recording.(type) {
		case change.Recorded:
			return code, cause
		case change.Preempted:
			return 1, errors.Join(cause, fmt.Errorf("another %s stopped this change first", command))
		case change.RecordFailed:
			return 2, errors.Join(cause, fmt.Errorf("cannot record the stop: %w", r.Err))
		}
		return 2, errors.Join(cause, fmt.Errorf("the stop was not recorded: %v", recording))
	}
	remarked := func(changeLedger ledger.Ledger, s change.HumanReview, remark change.Remark) (change.Recording, error) {
		switch r := remark.(type) {
		case change.Abandoning:
			return changeLedger.Direct(s.Direction, change.Direction{Answer: r.Answer, Choice: change.Abandon{}}), nil
		case change.Commenting:
			return changeLedger.Comment(s.Review, s.Threads.NextThread(), r.Comment), nil
		case change.Following:
			next, err := s.Threads.NextEntry(r.Thread)
			if err != nil {
				return nil, err
			}
			return changeLedger.Add(s.Review, r.Thread, next, r.Turn), nil
		}
		return change.RecordFailed{Err: fmt.Errorf("the answer says nothing HumanReview takes: %v", remark)}, nil
	}
	next := func(out io.Writer) func(change.State, ledger.Ledger, change.Facts, change.Known, string) (int, error) {
		return func(state change.State, changeLedger ledger.Ledger, facts change.Facts, created change.Known, branch string) (int, error) {
			report := any(struct {
				State change.State `json:"state"`
			}{state})
			decided := func() (change.Decided, error) {
				return change.ParseDecided(facts, changeLedger.AskedQuestion, changeLedger.GivenAnswer)
			}
			switch s := state.(type) {
			case change.AgentReview:
				switch a := s.Awaiting.(type) {
				case change.Unsettled:
					report = struct {
						State    change.State    `json:"state"`
						Findings []change.Listed `json:"findings"`
					}{state, a.Findings()}
				case change.Unreviewed:
					reviewing, err := change.ParseReviewing(s, branch, created, readPolicies, settled, treeOf, headTree)
					if err != nil {
						return 2, err
					}
					report = reviewing
				}
			case change.HumanReview:
				ends, err := change.ParseEnds(created, treeOf, headTree)
				if err != nil {
					return 2, err
				}
				noted, err := change.ParseNoted(facts, changeLedger.AskedQuestion, changeLedger.GivenAnswer)
				if err != nil {
					return 2, err
				}
				report = struct {
					State     change.State          `json:"state"`
					Threads   []change.ListedThread `json:"threads"`
					Tasks     []change.ListedTask   `json:"tasks"`
					Change    change.Span           `json:"change"`
					Findings  []change.Listed       `json:"findings"`
					Decisions change.Decided        `json:"decisions"`
				}{state, s.Threads.Listing(), s.Threads.Tasks(), s.Change.Span(ends), noted.Findings, noted.Decided}
				switch threads := s.Threads.(type) {
				case change.UnopenedThreads:
					file, err := settled()
					if err != nil {
						return 2, err
					}
					guide, err := change.ParseGuide(file)
					if err != nil {
						return 2, err
					}
					views, err := change.ParseViews(file)
					if err != nil {
						return 2, err
					}
					span := s.Change.Span(ends)
					showing, err := views.Showing(func() (string, error) {
						return changed(created, span.To)
					}, func() (string, error) {
						return changedLines(created)
					})
					if err != nil {
						return 2, err
					}
					report = change.Guiding{Threads: threads, Change: span, Noted: noted, Guide: guide, Showing: showing}
				case change.OpenThreads, change.UnfiledThreads, change.SettledThreads:
				}
			case change.PR:
				report = struct {
					State    change.State  `json:"state"`
					Approval change.Tree   `json:"approval"`
					Action   change.Action `json:"action"`
				}{state, s.Approval.Tree, s.Action}
				switch a := s.Action.(type) {
				case change.OpenPR:
					decisions, err := decided()
					if err != nil {
						return 2, err
					}
					report = struct {
						State     change.State   `json:"state"`
						Approval  change.Tree    `json:"approval"`
						Action    change.Action  `json:"action"`
						Decisions change.Opening `json:"decisions"`
						Prompt    string         `json:"prompt"`
					}{state, s.Approval.Tree, s.Action, change.Opening{Decisions: decisions.Decisions, Answers: decisions.Answers, Approval: change.RecordedApproval{By: s.Approval.By}}, change.OpeningPrompt}
				case change.AwaitingReviewers:
					report = struct {
						State     change.State  `json:"state"`
						Approval  change.Tree   `json:"approval"`
						Action    change.Action `json:"action"`
						Reviewers []string      `json:"reviewers"`
					}{state, s.Approval.Tree, s.Action, append([]string{a.First}, a.Rest...)}
				case change.Wait, change.FixPR, change.MergedPR, change.ToReview, change.HandToHuman, change.ReviewWorkflow, change.GuideHuman:
				}
			case change.Failing:
				decisions, err := decided()
				if err != nil {
					return 2, err
				}
				switch f := s.Fault.(type) {
				case change.ChecksFailed:
					report = struct {
						State     change.State             `json:"state"`
						Action    change.Action            `json:"action"`
						Failures  []change.Failure         `json:"failures"`
						Reviews   []change.RequestedChange `json:"reviews"`
						Decisions change.Decided           `json:"decisions"`
					}{state, change.FixPR{}, append([]change.Failure{f.First}, f.Rest...), []change.RequestedChange{}, decisions}
				case change.Rejected:
					report = struct {
						State     change.State             `json:"state"`
						Action    change.Action            `json:"action"`
						Failures  []change.Failure         `json:"failures"`
						Reviews   []change.RequestedChange `json:"reviews"`
						Decisions change.Decided           `json:"decisions"`
					}{state, change.FixPR{}, f.Failures, append([]change.RequestedChange{f.Changes.First}, f.Changes.Rest...), decisions}
				case change.Conflicted:
					report = struct {
						State    change.State     `json:"state"`
						Action   change.Action    `json:"action"`
						Failures []change.Failure `json:"failures"`
						Conflict struct {
							Base string `json:"base"`
						} `json:"conflict"`
						Reviews   []change.RequestedChange `json:"reviews"`
						Decisions change.Decided           `json:"decisions"`
					}{state, change.FixPR{}, f.Failures, struct {
						Base string `json:"base"`
					}{f.Base}, f.Reviews, decisions}
				}
			case change.Merged:
				telemetry, history, err := change.ParseTelemetry(changeLedger.Statistics(), changeLedger.Statistic, branch, created)
				if err != nil {
					return 2, err
				}
				report = struct {
					State  change.State  `json:"state"`
					Action change.Action `json:"action"`
				}{state, change.MergedPR{}}
				recorded := func(recording change.Recording, what string, then func() (any, int, error)) (any, int, error) {
					switch r := recording.(type) {
					case change.Recorded:
						return then()
					case change.Preempted:
						return nil, 1, fmt.Errorf("another aoni next recorded a statistic in the place of %s first; run aoni next again", what)
					case change.RecordFailed:
						return nil, 2, fmt.Errorf("cannot record %s: %w", what, r.Err)
					}
					return nil, 2, fmt.Errorf("%s was not recorded: %v", what, recording)
				}
				signal := func(measured change.Measured, history []change.Statistic) (any, int, error) {
					effect := change.ParseEffect(measured.Earlier, measured.Measures).Comparisons()
					outliers := change.ParseLimits(measured.Earlier).Outliers(branch, measured.Measures)
					root, err := topLevel()
					if err != nil {
						return nil, 2, fmt.Errorf("cannot find the root of the repository: %w", err)
					}
					cost, err := costed(readChecks)()
					if err != nil {
						return nil, 2, err
					}
					verdict, err := change.ParseCostVerdict(cost, branch, func(command change.Command) (change.Exited, error) {
						return runCostCheck(root, command, measured.Records)
					})
					if err != nil {
						return nil, 2, err
					}
					reviewed := func(outliers []change.Outlier, costly change.CostVerdict) (any, int, error) {
						return recorded(changeLedger.ReviewWorkflow(change.StatisticIndex(len(history)), change.WorkflowReview{Of: change.NamedChange{Change: branch}}), "the workflow review", func() (any, int, error) {
							return struct {
								State       change.State              `json:"state"`
								Action      change.Action             `json:"action"`
								Outliers    []change.Outlier          `json:"outliers,omitempty"`
								Costly      change.CostVerdict        `json:"costly,omitzero"`
								MustThreads []change.ListedMustThread `json:"must-threads,omitempty"`
								Effect      []change.Comparison       `json:"effect,omitempty"`
							}{state, change.ReviewWorkflow{}, outliers, costly, measured.MustThreads(branch), effect}, 0, nil
						})
					}
					switch s := change.ParseSignal(outliers, verdict).(type) {
					case change.Quiet:
						return struct {
							State  change.State        `json:"state"`
							Action change.Action       `json:"action"`
							Effect []change.Comparison `json:"effect,omitempty"`
						}{state, change.MergedPR{}, effect}, 0, nil
					case change.Outlying:
						return reviewed(append([]change.Outlier{s.Outlier}, s.More...), s.Costly)
					case change.CostlyOnly:
						return reviewed(nil, s.Costly)
					}
					return nil, 2, fmt.Errorf("the change neither kept quiet nor signaled: %v", outliers)
				}
				handedOver := func(history []change.Statistic, then func() (any, int, error)) (any, int, error) {
					handOver, err := change.ParseHandOver(history, settled)
					if err != nil {
						return nil, 2, err
					}
					switch h := handOver.(type) {
					case change.BudgetLeft:
						return then()
					case change.HandedOver:
						return struct {
							State   change.State          `json:"state"`
							Action  change.Action         `json:"action"`
							Reviews []change.FailedReview `json:"reviews"`
						}{state, change.HandToHuman{}, h.Reviews}, 0, nil
					}
					return nil, 2, fmt.Errorf("the budget of failed workflow reviews is neither left nor spent: %v", handOver)
				}
				switch t := telemetry.(type) {
				case change.Measured:
					signalled, code, err := handedOver(history, func() (any, int, error) {
						return signal(t, history)
					})
					if err != nil {
						return code, err
					}
					report = signalled
				case change.Unmeasured:
					spent, err := changeLedger.Spent()
					if err != nil {
						return 2, fmt.Errorf("cannot read the tokens in the ledger: %w", err)
					}
					tokens, err := change.ParseSpent(spent)
					if err != nil {
						return 2, err
					}
					measures, listed, err := change.ParseMeasures(facts, func() (string, error) {
						return changedLines(created)
					}, tokens, s.Waits, created, now())
					if err != nil {
						return 2, err
					}
					merged := change.MergedChange{Change: branch, Creation: created.Entry, Measures: measures, Listed: listed, Approval: &change.RecordedApproval{By: s.By}}
					line, err := json.Marshal(merged)
					if err != nil {
						return 2, fmt.Errorf("cannot write the measures of the change as JSON: %w", err)
					}
					record := change.Records(append(line, '\n'))
					records := append(slices.Clip(t.Records), record...)
					signalled, code, err := recorded(changeLedger.Measure(change.StatisticIndex(len(history)), record), "the measures of the change", func() (any, int, error) {
						withMerged := append(slices.Clip(history), merged)
						return handedOver(withMerged, func() (any, int, error) {
							return signal(change.Measured{Measures: measures, Listed: listed, Earlier: history, Records: records}, withMerged)
						})
					})
					if err != nil {
						return code, err
					}
					report = signalled
				case change.Reviewed:
					handed, code, err := handedOver(history, func() (any, int, error) {
						return report, 0, nil
					})
					if err != nil {
						return code, err
					}
					report = handed
				}
				switch d := drop(branch, changeLedger.Name).(type) {
				case change.DropFailed:
					return 2, fmt.Errorf("the change is merged, but git cannot delete the refs that keep its trees; a later aoni next deletes what is left: %w", d.Err)
				case change.Dropped:
				}
			case change.Abandoned:
				switch d := drop(branch, changeLedger.Name).(type) {
				case change.DropFailed:
					return 2, fmt.Errorf("the change is abandoned, but git cannot delete the refs that keep its trees; a later aoni next deletes what is left: %w", d.Err)
				case change.Dropped:
				}
			case change.Stuck:
				switch c := s.Cause.(type) {
				case change.FailedRuns, change.OverBudget:
					report = struct {
						State  change.State  `json:"state"`
						Action change.Action `json:"action"`
						Branch string        `json:"branch"`
					}{state, change.HandToHuman{}, branch}
				case change.Diverged:
					report = struct {
						State    change.State  `json:"state"`
						Action   change.Action `json:"action"`
						Branch   string        `json:"branch"`
						Policies []string      `json:"policies"`
					}{state, change.HandToHuman{}, branch, c.Policies}
				}
			case change.Editing:
				decisions, err := decided()
				if err != nil {
					return 2, err
				}
				report = struct {
					State     change.State   `json:"state"`
					Decisions change.Decided `json:"decisions"`
				}{state, decisions}
				switch sent := s.Sent.(type) {
				case change.SentBack:
					report = struct {
						State     change.State    `json:"state"`
						Findings  []change.Listed `json:"findings"`
						Decisions change.Decided  `json:"decisions"`
					}{state, sent.Latest.Listing(), decisions}
				case change.Unsent:
				}
			case change.Scoping, change.Asking:
			}
			if err := json.NewEncoder(out).Encode(report); err != nil {
				return 2, fmt.Errorf("cannot write the state: %w", err)
			}
			return 0, nil
		}
	}
	commands := map[string]func(change.State, ledger.Ledger, change.Facts, change.Known, string) (int, error){
		"next": next(stdout),
		"agree": func(state change.State, changeLedger ledger.Ledger, _ change.Facts, _ change.Known, _ string) (int, error) {
			agree := func(record func(change.Decisions) change.Recording) (int, error) {
				input, err := io.ReadAll(stdin)
				if err != nil {
					return 2, fmt.Errorf("cannot read the decisions: %w", err)
				}
				decisions, err := change.ParseDecisions(input, change.ReasonsRequired{})
				if err != nil {
					return 1, err
				}
				recording := record(decisions)
				switch r := recording.(type) {
				case change.Recorded:
					return 0, nil
				case change.Preempted:
					return 1, errors.New("another aoni agree recorded the scope of this change first; its decisions stay in the ledger")
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record the decisions: %w", r.Err)
				}
				return 2, fmt.Errorf("the decisions were not recorded: %v", recording)
			}
			switch s := state.(type) {
			case change.Scoping:
				switch a := s.Agreeing.(type) {
				case change.FirstScope:
					return agree(changeLedger.Record)
				case change.Rescoped:
					return agree(func(decisions change.Decisions) change.Recording {
						return changeLedger.Rescope(a.Direction, decisions)
					})
				}
				return 2, fmt.Errorf("the scope of this change is agreed in no way: %v", s.Agreeing)
			case change.Editing:
				return 1, errors.New("the scope of this change is already agreed; aoni agree leaves Scoping only")
			case change.Asking:
				return 1, fmt.Errorf("a question asked in %s is open; aoni agree waits for aoni answer", s.From)
			case change.AgentReview:
				return 1, errors.New("the work of this change is declared done and it is in AgentReview; aoni agree leaves Scoping only")
			case change.HumanReview:
				return 1, errors.New("the review of this change found no findings and it is in HumanReview; aoni agree leaves Scoping only")
			case change.PR, change.Failing:
				return 1, errors.New("the change is approved and in PR; aoni agree leaves Scoping only")
			case change.Merged:
				return 1, errors.New("the pull request of this change is merged; aoni agree leaves Scoping only")
			case change.Stuck:
				return 1, fmt.Errorf("%s and it is in Stuck; aoni agree leaves Scoping only", s.Cause)
			case change.Abandoned:
				return 1, errors.New("the change is abandoned and in Abandoned; aoni agree leaves Scoping only")
			}
			return 2, fmt.Errorf("the change is in no state: %v", state)
		},
		"ask": func(state change.State, changeLedger ledger.Ledger, _ change.Facts, _ change.Known, _ string) (int, error) {
			ask := func(next change.NextQuestion) (int, error) {
				input, err := io.ReadAll(stdin)
				if err != nil {
					return 2, fmt.Errorf("cannot read the question: %w", err)
				}
				question, err := change.ParseQuestion(input)
				if err != nil {
					return 1, err
				}
				recording := changeLedger.Ask(next, question)
				switch r := recording.(type) {
				case change.Recorded:
					return 0, nil
				case change.Preempted:
					return 1, errors.New("another aoni ask recorded a question for this change first; its question stays open")
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record the question: %w", r.Err)
				}
				return 2, fmt.Errorf("the question was not recorded: %v", recording)
			}
			switch s := state.(type) {
			case change.Scoping:
				return ask(s.Next)
			case change.Editing:
				return ask(s.Next)
			case change.Asking:
				return 1, fmt.Errorf("a question asked in %s is already open; aoni ask waits for aoni answer", s.From)
			case change.AgentReview:
				return 1, errors.New("the work of this change is declared done and it is in AgentReview; aoni ask leaves Scoping and Editing only")
			case change.HumanReview:
				return 1, errors.New("the review of this change found no findings and it is in HumanReview; aoni ask leaves Scoping and Editing only")
			case change.PR, change.Failing:
				return 1, errors.New("the change is approved and in PR; aoni ask leaves Scoping and Editing only")
			case change.Merged:
				return 1, errors.New("the pull request of this change is merged; aoni ask leaves Scoping and Editing only")
			case change.Stuck:
				return 1, fmt.Errorf("%s and it is in Stuck; aoni ask leaves Scoping and Editing only", s.Cause)
			case change.Abandoned:
				return 1, errors.New("the change is abandoned and in Abandoned; aoni ask leaves Scoping and Editing only")
			}
			return 2, fmt.Errorf("the change is in no state: %v", state)
		},
		"answer": func(state change.State, changeLedger ledger.Ledger, _ change.Facts, created change.Known, branch string) (int, error) {
			answer := func(record func([]byte) (change.Recording, error)) (int, error) {
				input, err := io.ReadAll(stdin)
				if err != nil {
					return 2, fmt.Errorf("cannot read the answer: %w", err)
				}
				recording, err := record(input)
				if err != nil {
					return 1, err
				}
				switch r := recording.(type) {
				case change.Recorded:
					return 0, nil
				case change.Preempted:
					return 1, errors.New("another aoni answer recorded its answer first; that answer stays in the ledger")
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record the answer: %w", r.Err)
				}
				return 2, fmt.Errorf("the answer was not recorded: %v", recording)
			}
			switch s := state.(type) {
			case change.Asking:
				return answer(func(input []byte) (change.Recording, error) {
					parsed, err := change.ParseAnswer(input)
					if err != nil {
						return nil, err
					}
					return changeLedger.Answer(s.Question, parsed), nil
				})
			case change.Stuck:
				return answer(func(input []byte) (change.Recording, error) {
					parsed, err := change.ParseDirection(input)
					if err != nil {
						return nil, err
					}
					return changeLedger.Direct(s.Direction, parsed), nil
				})
			case change.Scoping, change.Editing:
				return 1, errors.New("no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
			case change.AgentReview:
				return 1, errors.New("the work of this change is declared done and it is in AgentReview; no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
			case change.HumanReview:
				return answer(func(input []byte) (change.Recording, error) {
					remark, err := change.ParseRemark(input)
					if err != nil {
						return nil, err
					}
					return remarked(changeLedger, s, remark)
				})
			case change.PR, change.Failing:
				return 1, errors.New("the change is approved and in PR; no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
			case change.Merged:
				_, history, err := change.ParseTelemetry(changeLedger.Statistics(), changeLedger.Statistic, branch, created)
				if err != nil {
					return 2, err
				}
				handOver, err := change.ParseHandOver(history, settled)
				if err != nil {
					return 2, err
				}
				switch handOver.(type) {
				case change.BudgetLeft:
					return 1, errors.New("the pull request of this change is merged and the budget of failed workflow reviews is not spent; no direction is open; aoni answer leaves Asking, Stuck, HumanReview and a spent budget in Merged only")
				case change.HandedOver:
					return answer(func(input []byte) (change.Recording, error) {
						parsed, err := change.ParseAnswer(input)
						if err != nil {
							return nil, err
						}
						return changeLedger.DirectProcess(change.StatisticIndex(len(history)), change.HumanDirection{Direction: parsed}), nil
					})
				}
				return 2, fmt.Errorf("the budget of failed workflow reviews is neither left nor spent: %v", handOver)
			case change.Abandoned:
				return 1, errors.New("the change is abandoned and in Abandoned; no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
			}
			return 2, fmt.Errorf("the change is in no state: %v", state)
		},
		"approve": func(state change.State, changeLedger ledger.Ledger, _ change.Facts, created change.Known, branch string) (int, error) {
			switch s := state.(type) {
			case change.HumanReview:
				switch s.Threads.(type) {
				case change.OpenThreads:
					return 1, errors.New("a thread of this round of HumanReview is open; aoni approve waits until aoni answer resolves every thread")
				case change.UnfiledThreads:
					return 1, errors.New("a task to file of this round of HumanReview is not filed; aoni approve waits until aoni review --resolve <thread> accepted files every task that aoni next lists")
				case change.SettledThreads, change.UnopenedThreads:
				}
				id, err := headTree()
				if err != nil {
					return 2, fmt.Errorf("cannot read the tree of the branch head: %w", err)
				}
				tree, err := change.ParseTree(id)
				if err != nil {
					return 2, fmt.Errorf("git gave no tree of the branch head: %w", err)
				}
				return squashed(created, func() (int, error) {
					recording := changeLedger.Approve(s.Review, change.Approval{Tree: tree, By: change.ApprovedByHuman{}})
					switch r := recording.(type) {
					case change.Recorded:
						return kept(changeLedger, branch, change.KeepingApproval{Review: s.Review}, "the approval", func() (int, error) {
							return 0, nil
						})
					case change.Preempted:
						return 1, errors.New("another aoni approve recorded the approval of this change first; it is in PR")
					case change.RecordFailed:
						return 2, fmt.Errorf("cannot record the approval: %w", r.Err)
					}
					return 2, fmt.Errorf("the approval was not recorded: %v", recording)
				})
			case change.Scoping:
				return 1, errors.New("the scope of this change is not agreed; aoni approve leaves HumanReview only")
			case change.Editing:
				return 1, errors.New("the work of this change is not declared done; aoni approve leaves HumanReview only")
			case change.Asking:
				return 1, fmt.Errorf("a question asked in %s is open; aoni approve waits for aoni answer", s.From)
			case change.AgentReview:
				return 1, errors.New("the work of this change is declared done and it is in AgentReview; aoni approve leaves HumanReview only")
			case change.PR, change.Failing:
				return 1, errors.New("the change is already approved and in PR; aoni approve leaves HumanReview only")
			case change.Merged:
				return 1, errors.New("the pull request of this change is merged; aoni approve leaves HumanReview only")
			case change.Stuck:
				return 1, fmt.Errorf("%s and it is in Stuck; aoni approve leaves HumanReview only", s.Cause)
			case change.Abandoned:
				return 1, errors.New("the change is abandoned and in Abandoned; aoni approve leaves HumanReview only")
			}
			return 2, fmt.Errorf("the change is in no state: %v", state)
		},
		"guard task": func(state change.State, changeLedger ledger.Ledger, _ change.Facts, created change.Known, branch string) (int, error) {
			switch s := state.(type) {
			case change.Editing:
				root, err := topLevel()
				if err != nil {
					return 2, fmt.Errorf("cannot find the root of the repository: %w", err)
				}
				checks, err := readChecks()
				if err != nil {
					return 2, err
				}
				rules, err := readRules()
				if err != nil {
					return 2, err
				}
				id, err := workingTree()
				if err != nil {
					return 2, fmt.Errorf("cannot compute the hash of the working tree: %w", err)
				}
				tree, err := change.ParseTree(id)
				if err != nil {
					return 2, fmt.Errorf("git gave no hash of the working tree: %w", err)
				}
				diff, err := changed(created, tree)
				if err != nil {
					return 2, fmt.Errorf("cannot read what changed since the branch was created: %w", err)
				}
				steps, err := change.ParsePlan(checks, rules, change.OnTask, diff, costedAmong(checks))
				if err != nil {
					return 2, err
				}
				excepting, ceiling, recordRuns, code, err := checked(changeLedger, branch, root, ruleTransition{transition: change.OnTask, at: func(rule change.Checked) change.RuleCounting { return rule.AtTask }}, s.Direction, rules, "aoni guard task", steps)
				if err != nil {
					return code, err
				}
				outcome := change.ParseRuns(excepting.Judged)
				failed := func(code int, cause error, wrap func(...error) error) (int, error) {
					settings, err := settled()
					if err != nil {
						return 2, errors.Join(cause, err)
					}
					budget, err := change.ParseBudget(settings, change.HarnessRepairAttempts, 3)
					if err != nil {
						return 2, errors.Join(cause, err)
					}
					charge, err := change.ParseCharge(changeLedger.Failures(s.Round, s.Direction), budget)
					if err != nil {
						return 2, errors.Join(cause, err)
					}
					if code, err := recordRuns(); err != nil {
						return code, errors.Join(cause, err)
					}
					recorded := func(recording change.Recording, wrap func(...error) error, cause error) (int, error) {
						switch r := recording.(type) {
						case change.Recorded:
							return code, wrap(cause)
						case change.Preempted:
							return 1, wrap(cause, errors.New("another aoni guard task recorded a failed run of this change first"))
						case change.RecordFailed:
							return 2, errors.Join(cause, fmt.Errorf("cannot record the failed run: %w", r.Err))
						}
						return 2, errors.Join(cause, fmt.Errorf("the failed run was not recorded: %v", recording))
					}
					switch c := charge.(type) {
					case change.Charged:
						return recorded(changeLedger.Fail(s.Round, s.Direction, c.Failure), wrap, cause)
					case change.Spent:
						return recorded(changeLedger.Stop(s.Direction), errors.Join, errors.Join(cause, fmt.Errorf("the failed runs of aoni guard task ran over their budget of %d; the change is in Stuck, for a human to direct through aoni answer", budget)))
					}
					return 2, errors.Join(cause, fmt.Errorf("the failed run was not charged: %v", charge))
				}
				settled := func() (int, error) {
					switch o := outcome.(type) {
					case change.Failed:
						return failed(1, o.Err, func(errs ...error) error { return sentBack{errors.Join(errs...)} })
					case change.Misbehaved:
						return failed(2, o.Err, errors.Join)
					case change.Passed:
					}
					if code, err := recordRuns(); err != nil {
						return code, err
					}
					recording := changeLedger.Declare(s.Round)
					switch r := recording.(type) {
					case change.Recorded:
						return 0, nil
					case change.Preempted:
						return 1, errors.New("another aoni guard task declared the work of this change done first; it is in AgentReview")
					case change.RecordFailed:
						return 2, fmt.Errorf("cannot record the work done: %w", r.Err)
					}
					return 2, fmt.Errorf("the work done was not recorded: %v", recording)
				}
				switch c := ceiling.(type) {
				case change.UnderCeilings:
					return settled()
				case change.OverCeilings:
					code, cause := 1, error(nil)
					switch o := outcome.(type) {
					case change.Failed:
						cause = o.Err
					case change.Misbehaved:
						code, cause = 2, o.Err
					case change.Passed:
					}
					return stopped(changeLedger, s.Direction, code, cause, c, recordRuns, "aoni guard task")
				}
				return 2, fmt.Errorf("the limits of the run were not charged: %v", ceiling)
			case change.Scoping:
				return 1, errors.New("the scope of this change is not agreed; aoni guard task leaves Editing only")
			case change.Asking:
				return 1, fmt.Errorf("a question asked in %s is open; aoni guard task waits for aoni answer", s.From)
			case change.AgentReview:
				return 1, errors.New("the work of this change is already declared done and it is in AgentReview; aoni guard task leaves Editing only")
			case change.HumanReview:
				return 1, errors.New("the review of this change found no findings and it is in HumanReview; aoni guard task leaves Editing only")
			case change.PR, change.Failing:
				return 1, errors.New("the change is approved and in PR; aoni guard task leaves Editing only")
			case change.Merged:
				return 1, errors.New("the pull request of this change is merged; aoni guard task leaves Editing only")
			case change.Stuck:
				return 1, fmt.Errorf("%s and it is in Stuck; aoni guard task waits for the direction of a human through aoni answer", s.Cause)
			case change.Abandoned:
				return 1, errors.New("the change is abandoned and in Abandoned; aoni guard task leaves Editing only")
			}
			return 2, fmt.Errorf("the change is in no state: %v", state)
		},
		"guard edit": func(state change.State, changeLedger ledger.Ledger, _ change.Facts, _ change.Known, branch string) (int, error) {
			switch s := state.(type) {
			case change.Editing:
				edit, err := changeLedger.Unchecked()
				if err != nil {
					return 2, err
				}
				switch e := edit.(type) {
				case change.Unedited:
					return 0, nil
				case change.Refailed:
					return 1, sentBack{errors.New(e.Report)}
				case change.Remisbehaved:
					return 2, errors.New(e.Report)
				case change.Edited:
					root, err := topLevel()
					if err != nil {
						return 2, fmt.Errorf("cannot find the root of the repository: %w", err)
					}
					checks, err := readChecks()
					if err != nil {
						return 2, err
					}
					rules, err := readRules()
					if err != nil {
						return 2, err
					}
					steps, err := change.ParsePlan(checks, rules, change.OnEdit, e.Changed, costedAmong(checks))
					if err != nil {
						return 2, err
					}
					excepting, ceiling, recordCharges, code, err := checked(changeLedger, branch, root, ruleTransition{transition: change.OnEdit, at: func(rule change.Checked) change.RuleCounting { return rule.AtEdit }}, s.Direction, rules, "aoni guard edit", steps)
					if err != nil {
						return code, err
					}
					verdict, err := change.ParseEditVerdict(e, change.ParseRuns(excepting.Judged), ceiling)
					if err != nil {
						return 2, err
					}
					recordRuns := func() (int, error) {
						switch e := verdict.Entry.(type) {
						case change.EditPass:
							if err := changeLedger.PassEdit(e); err != nil {
								return 2, fmt.Errorf("cannot record the edit check that passed: %w", err)
							}
						case change.EditFailure:
							if err := changeLedger.FailEdit(e); err != nil {
								return 2, fmt.Errorf("cannot record the failed edit check: %w", err)
							}
						case change.EditMisbehavior:
							if err := changeLedger.MisbehaveEdit(e); err != nil {
								return 2, fmt.Errorf("cannot record the misbehaving edit check: %w", err)
							}
						}
						return recordCharges()
					}
					switch c := ceiling.(type) {
					case change.UnderCeilings:
						if code, err := recordRuns(); err != nil {
							return code, errors.Join(verdict.Cause, err)
						}
						switch verdict.Entry.(type) {
						case change.EditFailure:
							return verdict.Code, sentBack{verdict.Cause}
						case change.EditPass, change.EditMisbehavior:
						}
						return verdict.Code, verdict.Cause
					case change.OverCeilings:
						return stopped(changeLedger, s.Direction, verdict.Code, verdict.Cause, c, recordRuns, "aoni guard edit")
					}
					return 2, fmt.Errorf("the limits of the edit checks were not charged: %v", ceiling)
				}
				return 2, fmt.Errorf("the edit was not read: %v", edit)
			case change.Scoping, change.Asking, change.AgentReview, change.HumanReview, change.PR, change.Failing, change.Merged, change.Stuck, change.Abandoned:
				return 0, nil
			}
			return 2, fmt.Errorf("the change is in no state: %v", state)
		},
	}
	parsesItsArguments := map[string]func(change.ReviewArguments) func(change.State, ledger.Ledger, change.Facts, change.Known, string) (int, error){
		"review": func(arguments change.ReviewArguments) func(change.State, ledger.Ledger, change.Facts, change.Known, string) (int, error) {
			return func(state change.State, changeLedger ledger.Ledger, facts change.Facts, created change.Known, branch string) (int, error) {
				decide := func(facts change.Facts, record func(func() (int, error)) (int, error)) (int, error) {
					done := func() (int, error) {
						return 0, nil
					}
					reviewed, err := change.ParseState(facts, headTree)
					if err != nil {
						return 2, err
					}
					switch h := reviewed.(type) {
					case change.HumanReview:
						root, err := topLevel()
						if err != nil {
							return 2, fmt.Errorf("cannot find the root of the repository: %w", err)
						}
						rules, err := readRules()
						if err != nil {
							return 2, err
						}
						id, err := headTree()
						if err != nil {
							return 2, fmt.Errorf("cannot read the tree of the branch head: %w", err)
						}
						tree, err := change.ParseTree(id)
						if err != nil {
							return 2, fmt.Errorf("git gave no tree of the branch head: %w", err)
						}
						diff, err := changed(created, tree)
						if err != nil {
							return 2, fmt.Errorf("cannot read what changed since the branch was created: %w", err)
						}
						checks, err := readChecks()
						if err != nil {
							return 2, err
						}
						steps, err := change.ParseReviewPlan(checks, rules)
						if err != nil {
							return 2, err
						}
						checked, judged := map[string]change.Attempt{}, map[string]change.Attempt{}
						for _, step := range steps {
							checked[step.Check.Name] = change.ParseAttempt(runCheck(root, step.Check.Command))
							for _, judge := range step.Judges {
								switch j := judge.(type) {
								case change.ByCommand:
									judged[j.Rule] = change.ParseAttempt(runCheck(root, j.Command))
								case change.ByExit, change.ByDefault:
								}
							}
						}
						rulings := change.ParseRulings(checks, rules, checked, judged)
						for _, r := range rulings {
							switch ruling := r.(type) {
							case change.Unrun:
								if _, err := fmt.Fprintf(stderr, "the rule %q needs human review of its files, as its check did not run: %v\n", ruling.Rule.Name, ruling.Err); err != nil {
									return 2, fmt.Errorf("cannot write why the rule %q needs human review: %w", ruling.Rule.Name, err)
								}
							case change.ByPaths, change.ByCheck:
							}
						}
						switch requirement := change.ParseRequirement(rulings, diff, h.Skip).(type) {
						case change.Always:
							return record(done)
						case change.Waived:
							return squashed(created, func() (int, error) {
								return record(func() (int, error) {
									recording := changeLedger.Approve(h.Review, change.Approval{Tree: tree, By: change.ApprovedByRule(requirement)})
									switch r := recording.(type) {
									case change.Recorded:
										return kept(changeLedger, branch, change.KeepingApproval{Review: h.Review}, "the approval", done)
									case change.Preempted:
										return 1, errors.New("another aoni approve or aoni review recorded the approval of this change first; it is in PR")
									case change.RecordFailed:
										return 2, fmt.Errorf("cannot record the approval: %w", r.Err)
									}
									return 2, fmt.Errorf("the approval was not recorded: %v", recording)
								})
							})
						}
						return 2, errors.New("the change has no requirement of human review")
					case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.PR, change.Failing, change.Merged, change.Stuck, change.Abandoned:
						return record(done)
					}
					return 2, fmt.Errorf("the change is in no state: %v", reviewed)
				}
				switch a := arguments.(type) {
				case change.ResolveFinding:
					switch s := state.(type) {
					case change.AgentReview:
						review, next, err := s.Awaiting.Resolve(a.Resolution)
						if err != nil {
							return 1, err
						}
						content, err := json.Marshal(a.Resolution)
						if err != nil {
							return 2, fmt.Errorf("cannot encode the resolution: %w", err)
						}
						resolved := facts
						resolved.Resolutions = func(index change.ReviewIndex) change.Count {
							if index == review {
								return change.Counted{Entries: int(next) + 1}
							}
							return facts.Resolutions(index)
						}
						resolved.Resolution = func(index change.ReviewIndex, at change.ResolutionIndex) change.LedgerRead {
							if index == review && at == next {
								return change.Present{Content: content}
							}
							return facts.Resolution(index, at)
						}
						return decide(resolved, func(then func() (int, error)) (int, error) {
							recording := changeLedger.Resolve(review, next, a.Resolution)
							switch r := recording.(type) {
							case change.Recorded:
								dir, unrecorded := commonDir()
								if unrecorded == nil {
									unrecorded = recordHappening(dir, change.ChangeName{Branch: branch, ID: changeLedger.Name}, change.SettledFinding{At: change.Instant(now().UnixMilli()), Review: review, Resolution: a.Resolution})
								}
								var unreported error
								if unrecorded != nil {
									_, unreported = fmt.Fprintf(stderr, "cannot record the settlement of the finding %d in the telemetry, which changes nothing else: %s\n", a.Resolution.ID, unrecorded)
								}
								code, err := then()
								if unreported != nil {
									return 2, errors.Join(err, fmt.Errorf("cannot report the settlement left out of the telemetry: %w", unreported))
								}
								return code, err
							case change.Preempted:
								return 1, errors.New("another aoni review --resolve recorded a resolution of this review first; run aoni next to see the findings as they stand")
							case change.RecordFailed:
								return 2, fmt.Errorf("cannot record the resolution: %w", r.Err)
							}
							return 2, fmt.Errorf("the resolution was not recorded: %v", recording)
						})
					case change.Scoping:
						return 1, errors.New("the scope of this change is not agreed; aoni review --resolve settles findings in AgentReview only")
					case change.Editing:
						return 1, errors.New("the change is in Editing, as its work is not declared done or a must finding sent it back; a must finding is settled by the next review, and aoni review --resolve settles task, imo and nit findings in AgentReview only")
					case change.Asking:
						return 1, fmt.Errorf("a question asked in %s is open; aoni review --resolve waits for aoni answer", s.From)
					case change.HumanReview:
						thread, err := s.Threads.File(a.Resolution)
						if err != nil {
							return 1, err
						}
						recording := changeLedger.File(s.Review, thread)
						switch r := recording.(type) {
						case change.Recorded:
							return 0, nil
						case change.Preempted:
							return 1, fmt.Errorf("another aoni review --resolve filed the task of the thread %d first", thread)
						case change.RecordFailed:
							return 2, fmt.Errorf("cannot record the task of the thread %d filed: %w", thread, r.Err)
						}
						return 2, fmt.Errorf("the task of the thread %d was not recorded filed: %v", thread, recording)
					case change.PR, change.Failing:
						return 1, errors.New("the change is approved and in PR; aoni review --resolve settles findings in AgentReview only")
					case change.Merged:
						return 1, errors.New("the pull request of this change is merged; aoni review --resolve settles findings in AgentReview only")
					case change.Stuck:
						return 1, fmt.Errorf("%s and it is in Stuck; aoni review --resolve settles findings in AgentReview only", s.Cause)
					case change.Abandoned:
						return 1, errors.New("the change is abandoned and in Abandoned; aoni review --resolve settles findings in AgentReview only")
					}
					return 2, fmt.Errorf("the change is in no state: %v", state)
				case change.ReplyInThread:
					switch s := state.(type) {
					case change.HumanReview:
						input, err := io.ReadAll(stdin)
						if err != nil {
							return 2, fmt.Errorf("cannot read the reply: %w", err)
						}
						reply, err := change.ParseReply(input)
						if err != nil {
							return 1, err
						}
						next, err := s.Threads.NextEntry(a.Thread)
						if err != nil {
							return 1, err
						}
						recording := changeLedger.Add(s.Review, a.Thread, next, reply)
						switch r := recording.(type) {
						case change.Recorded:
							return 0, nil
						case change.Preempted:
							return 1, fmt.Errorf("another aoni answer or aoni review --reply recorded an entry of the thread %d first; run aoni next to see the thread as it stands", a.Thread)
						case change.RecordFailed:
							return 2, fmt.Errorf("cannot record the reply: %w", r.Err)
						}
						return 2, fmt.Errorf("the reply was not recorded: %v", recording)
					case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.PR, change.Failing, change.Merged, change.Stuck, change.Abandoned:
						return 1, errors.New("the change is not in HumanReview; aoni review --reply replies in the threads of HumanReview only")
					}
					return 2, fmt.Errorf("the change is in no state: %v", state)
				case change.DisputeFinding:
					switch s := state.(type) {
					case change.Editing:
						review, err := s.Sent.Dispute(a.ID)
						if err != nil {
							return 1, err
						}
						input, err := io.ReadAll(stdin)
						if err != nil {
							return 2, fmt.Errorf("cannot read the dispute: %w", err)
						}
						dispute, err := change.ParseDispute(input)
						if err != nil {
							return 1, err
						}
						settings, err := settled()
						if err != nil {
							return 2, err
						}
						limit, err := change.ParseCommentLimit(settings)
						if err != nil {
							return 2, err
						}
						if err := limit.Judge(dispute.Words()).Err(); err != nil {
							return 1, err
						}
						recording := changeLedger.Dispute(review, a.ID, dispute)
						switch r := recording.(type) {
						case change.Recorded:
							dir, unrecorded := commonDir()
							if unrecorded == nil {
								unrecorded = recordHappening(dir, change.ChangeName{Branch: branch, ID: changeLedger.Name}, change.DisputedFinding{At: change.Instant(now().UnixMilli()), Review: review, ID: a.ID})
							}
							if unrecorded != nil {
								if _, err := fmt.Fprintf(stderr, "cannot record the dispute of the finding %d in the telemetry, which changes nothing else: %s\n", a.ID, unrecorded); err != nil {
									return 2, fmt.Errorf("cannot report the dispute left out of the telemetry: %w", err)
								}
							}
							return 0, nil
						case change.Preempted:
							return 1, fmt.Errorf("another aoni review --dispute recorded a dispute of the must finding %d first; a must finding is disputed once", a.ID)
						case change.RecordFailed:
							return 2, fmt.Errorf("cannot record the dispute: %w", r.Err)
						}
						return 2, fmt.Errorf("the dispute was not recorded: %v", recording)
					case change.Scoping:
						return 1, errors.New("the scope of this change is not agreed; aoni review --dispute disputes a must finding in Editing only")
					case change.AgentReview:
						return 1, errors.New("the work of this change is declared done and in AgentReview, where the next review would not see a dispute; aoni review --dispute disputes a must finding in Editing only, before the work is declared done")
					case change.Asking:
						return 1, fmt.Errorf("a question asked in %s is open; aoni review --dispute waits for aoni answer", s.From)
					case change.HumanReview:
						return 1, errors.New("the review of this change found no must finding and it is in HumanReview; aoni review --dispute disputes a must finding in Editing only")
					case change.PR, change.Failing:
						return 1, errors.New("the change is approved and in PR; aoni review --dispute disputes a must finding in Editing only")
					case change.Merged:
						return 1, errors.New("the pull request of this change is merged; aoni review --dispute disputes a must finding in Editing only")
					case change.Stuck:
						return 1, fmt.Errorf("%s and it is in Stuck; aoni review --dispute disputes a must finding in Editing only", s.Cause)
					case change.Abandoned:
						return 1, errors.New("the change is abandoned and in Abandoned; aoni review --dispute disputes a must finding in Editing only")
					}
					return 2, fmt.Errorf("the change is in no state: %v", state)
				case change.ReadFindings:
				}
				switch s := state.(type) {
				case change.AgentReview:
					input, err := io.ReadAll(stdin)
					if err != nil {
						return 2, fmt.Errorf("cannot read the review: %w", err)
					}
					gathering, err := change.ParseReview(input, s.Latest)
					if err != nil {
						return 1, err
					}
					violations := change.Violations{}
					switch w := gathering.Words().(type) {
					case change.Wordless:
					case change.Worded:
						settings, err := settled()
						if err != nil {
							return 2, err
						}
						limit, err := change.ParseCommentLimit(settings)
						if err != nil {
							return 2, err
						}
						violations = append(violations, limit.Judge(w)...)
					}
					switch g := gathering.Grades().(type) {
					case change.Ungraded:
					case change.Graded:
						settings, err := settled()
						if err != nil {
							return 2, err
						}
						inUse, err := change.ParseInUse(settings)
						if err != nil {
							return 2, err
						}
						violations = append(violations, inUse.Judge(g)...)
					}
					reading := sync.OnceValue(func() change.PolicyReading {
						return change.ParsePolicyReading(readPolicies)
					})
					switch n := gathering.Policies().(type) {
					case change.Unnamed:
					case change.Named:
						switch p := reading().(type) {
						case change.PoliciesRead:
							violations = append(violations, p.Policies.Judge(n)...)
						case change.PoliciesUnread:
							return 2, p.Err
						}
					}
					places := gathering.Places()
					written, err := writtenByChange(created, places)
					if err != nil {
						return 2, err
					}
					violations = append(violations, written.Outside...)
					switch p := places.(type) {
					case change.Unplaced:
					case change.Placed:
						settings, err := settled()
						if err != nil {
							return 2, err
						}
						late, err := change.ParseLateMusts(settings)
						if err != nil {
							return 2, err
						}
						switch late.(type) {
						case change.RefuseLate:
							switch seen := s.Latest.Seen().(type) {
							case change.Kept:
								lateness, err := writtenSince(created, seen, written)
								if err != nil {
									return 2, err
								}
								violations = append(violations, lateness.Judge(p)...)
							case change.Unkept:
							}
						case change.AllowLate:
						}
					}
					recordReview := func(review change.Review, convergence change.Convergence, then func(content []byte, record func(func() (int, error)) (int, error)) (int, error)) (int, error) {
						record := change.ReviewRecord{Review: review, Saw: written.Saw, Direction: s.Counting.Direction, Convergence: convergence}
						content, err := json.Marshal(record)
						if err != nil {
							return 2, fmt.Errorf("cannot encode the review: %w", err)
						}
						return then(content, func(after func() (int, error)) (int, error) {
							recording := changeLedger.Review(s.Review, record)
							switch r := recording.(type) {
							case change.Recorded:
								at := change.Instant(now().UnixMilli())
								var unrecorded, unreported error
								switch p := reading().(type) {
								case change.PoliciesRead:
								case change.PoliciesUnread:
									unrecorded = fmt.Errorf("cannot record the policies of the review in the telemetry, which changes nothing else: %w", p.Err)
								}
								dir, err := commonDir()
								outline, untold := change.ParseReviewOutline(review, reading())
								err = errors.Join(err, untold)
								if err == nil {
									err = recordHappening(dir, change.ChangeName{Branch: branch, ID: changeLedger.Name}, change.RecordedReview{At: at, Review: s.Review, Outline: outline})
								}
								if err != nil {
									unrecorded = errors.Join(unrecorded, fmt.Errorf("cannot record the review in the telemetry, which changes nothing else: %w", err))
								}
								if unrecorded != nil {
									_, unreported = fmt.Fprintln(stderr, unrecorded)
								}
								code, err := kept(changeLedger, branch, change.KeepingReview{Review: s.Review}, "the review", after)
								if unreported != nil {
									return 2, errors.Join(err, fmt.Errorf("cannot report what the telemetry was left without: %w", unreported))
								}
								return code, err
							case change.Preempted:
								return 1, errors.New("another aoni review recorded a review of this change first; its findings stay in the ledger")
							case change.RecordFailed:
								return 2, fmt.Errorf("cannot record the review: %w", r.Err)
							}
							return 2, fmt.Errorf("the review was not recorded: %v", recording)
						})
					}
					reviewed := func(content []byte, record func(func() (int, error)) (int, error)) (int, error) {
						recorded := facts
						recorded.Reviews = func() change.Count {
							return change.Counted{Entries: int(s.Review) + 1}
						}
						recorded.Review = func(index change.ReviewIndex) change.LedgerRead {
							if index == s.Review {
								return change.Present{Content: content}
							}
							return facts.Review(index)
						}
						recorded.Resolutions = func(index change.ReviewIndex) change.Count {
							if index == s.Review {
								return change.Counted{}
							}
							return facts.Resolutions(index)
						}
						return decide(recorded, record)
					}
					musts := gathering.Musts
					switch m := musts.(type) {
					case change.NoMust:
						review, err := gathering.Judged(violations)
						if err != nil {
							return 1, err
						}
						return recordReview(review, change.Converging{}, reviewed)
					case change.MustFindings:
						settings, err := settled()
						if err != nil {
							return 2, err
						}
						budget, err := change.ParseReviewBudget(settings)
						if err != nil {
							return 2, err
						}
						review, err := gathering.Judged(violations)
						if err != nil {
							return 1, err
						}
						convergence := change.Converge(s.Counting.Reviews, m, budget)
						switch c := convergence.(type) {
						case change.Converging:
							return recordReview(review, c, reviewed)
						case change.Diverged:
							return recordReview(review, c, func(_ []byte, record func(func() (int, error)) (int, error)) (int, error) {
								return record(func() (int, error) {
									if _, err := fmt.Fprintf(stderr, "the must findings of the reviews did not converge within their budget of %d reviews and %d charged reviews; the change is in Stuck, for a human to direct through aoni answer\n", budget.Reviews, budget.Charges); err != nil {
										return 2, fmt.Errorf("cannot write that the change is in Stuck: %w", err)
									}
									return 0, nil
								})
							})
						}
						return 2, fmt.Errorf("the review was not judged against the budget of reviews: %v", convergence)
					}
					return 2, fmt.Errorf("the must findings of the review were not counted: %v", musts)
				case change.Scoping:
					return 1, errors.New("the scope of this change is not agreed; aoni review leaves AgentReview only")
				case change.Editing:
					return 1, errors.New("the work of this change is not declared done; aoni review leaves AgentReview only")
				case change.Asking:
					return 1, fmt.Errorf("a question asked in %s is open; aoni review waits for aoni answer", s.From)
				case change.HumanReview:
					return 1, errors.New("the review of this change found no findings and it is in HumanReview; aoni review leaves AgentReview only")
				case change.PR, change.Failing:
					return 1, errors.New("the change is approved and in PR; aoni review leaves AgentReview only")
				case change.Merged:
					return 1, errors.New("the pull request of this change is merged; aoni review leaves AgentReview only")
				case change.Stuck:
					return 1, fmt.Errorf("%s and it is in Stuck; aoni review leaves AgentReview only", s.Cause)
				case change.Abandoned:
					return 1, errors.New("the change is abandoned and in Abandoned; aoni review leaves AgentReview only")
				}
				return 2, fmt.Errorf("the change is in no state: %v", state)
			}
		},
	}
	settlesItsPullRequest := map[string]bool{"next": true}
	actsInEditingOnly := map[string]bool{"guard edit": true}
	recordVersion := func(dir string, of change.ChangeName) error {
		unrecorded := func(err error) error {
			return fmt.Errorf("cannot record the version of the process in the telemetry, which changes nothing else: %w", err)
		}
		seen := change.Instant(now().UnixMilli())
		files, err := process()
		if err != nil {
			return unrecorded(err)
		}
		version, err := change.ParseProcessVersion(Version, files, seen)
		if err != nil {
			return unrecorded(err)
		}
		telling, err := recordOnce(dir, of, version)
		if err != nil {
			return unrecorded(err)
		}
		switch telling.(type) {
		case change.AlreadyTold:
		case change.News:
			if unread := files.Unread(); unread != nil {
				return fmt.Errorf("the version of the process in the telemetry tells no digest of what aoni cannot read: %w", unread)
			}
		}
		return nil
	}
	settle := func(name string, command func(change.State, ledger.Ledger, change.Facts, change.Known, string) (int, error)) (change.State, int, error) {
		branches, err := head()
		if err != nil {
			return nil, 2, fmt.Errorf("cannot read HEAD from git: %w", err)
		}
		var where string
		switch h := change.ParseHead(branches).(type) {
		case change.ChangeBranch:
			dir, err := commonDir()
			if err != nil {
				return nil, 2, fmt.Errorf("cannot find the git directory: %w", err)
			}
			created, err := creation(h.Name)
			if err != nil {
				return nil, 2, fmt.Errorf("cannot read the creation of the branch from its reflog: %w", err)
			}
			switch c := created.(type) {
			case change.Known:
				changeLedger := open(dir, h.Name, c)
				holding := changeLedger.Hold()
				switch held := holding.(type) {
				case change.Held:
					of := change.ChangeName{Branch: h.Name, ID: changeLedger.Name}
					var unrecorded error
					untraced := recordVersion(dir, of)
					state, code, err := func() (change.State, int, error) {
						facts := change.Facts{Decisions: changeLedger.Read, LegacyDone: changeLedger.LegacyDone, Declarations: changeLedger.Rounds, Questions: changeLedger.Asked, Answers: changeLedger.Answered, Stops: changeLedger.Stopped, Stop: changeLedger.Stops, Directions: changeLedger.Directed, Direction: changeLedger.Direction, Rescope: changeLedger.Rescoped, Failures: changeLedger.Failures, Reviews: changeLedger.Reviewed, Review: changeLedger.Findings, Resolutions: changeLedger.Resolved, Resolution: changeLedger.Settled, Dispute: changeLedger.Disputed, Threads: changeLedger.Threads, Thread: changeLedger.Thread, Entries: changeLedger.Entries, Entry: changeLedger.Entry, Filed: changeLedger.Filed, Approval: changeLedger.Approval, LegacyApproval: changeLedger.LegacyApproval}
						headAtFirst := sync.OnceValues(headTree)
						standing, err := change.ParseState(facts, headAtFirst)
						if err != nil {
							return nil, 2, err
						}
						decision, runs := change.Decision(change.Settled{State: standing}), change.AttemptsRead{}
						switch s := standing.(type) {
						case change.PR:
							switch {
							case actsInEditingOnly[name]:
								decision = change.Untold{PR: s}
							case settlesItsPullRequest[name]:
								decision, runs, err = approvedOnTrunk(h.Name, c, s.Approval)
							default:
								decision, err = alreadyOnTrunk(h.Name, c, s)
							}
						case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.HumanReview, change.Failing, change.Merged, change.Stuck, change.Abandoned:
						}
						seen := now()
						for _, untold := range runs.Untold {
							untraced = errors.Join(untraced, fmt.Errorf("cannot record a run of CI in the telemetry, which changes nothing else: %w", untold))
						}
						if len(runs.Complete) > 0 {
							if _, err := recordOnce(dir, of, change.AttemptsSeen{At: change.Instant(seen.UnixMilli()), Attempts: runs.Complete}); err != nil {
								workflows := map[change.WorkflowName]struct{}{}
								for _, attempt := range runs.Complete {
									workflows[attempt.Workflow] = struct{}{}
								}
								untraced = errors.Join(untraced, fmt.Errorf("cannot record the runs of the workflows %q in the telemetry, which changes nothing else: %w", slices.Sorted(maps.Keys(workflows)), err))
							}
						}
						switch err.(type) {
						case nil:
						case change.NoRepository:
							return nil, 1, err
						default:
							return nil, 2, err
						}
						sightings, foundErr := change.ParseFound(decision, c, seen)
						unrecorded = errors.Join(unrecorded, foundErr)
						for _, found := range sightings {
							_, err := recordOnce(dir, of, found)
							unrecorded = errors.Join(unrecorded, err)
						}
						state, entries, merges, err := decision.Settle(h.Name, func() (change.Settings, error) {
							file, err := settled()
							if err != nil {
								return change.Settings{}, err
							}
							return change.ParseSettings(file)
						}, now, mergePullRequest)
						if err != nil {
							return nil, 2, err
						}
						for _, entry := range entries {
							unrecorded = errors.Join(unrecorded, recordHappening(dir, of, entry))
						}
						for _, merge := range merges {
							numstat, err := changedLines(c)
							lines, untold := change.ParseChangedLines(numstat)
							err = errors.Join(err, untold)
							if err == nil {
								_, err = recordOnce(dir, of, change.ChangeMerge{PullRequestMerge: merge, Lines: lines})
							}
							if err != nil {
								untraced = errors.Join(untraced, fmt.Errorf("cannot record the merge of the pull request %d in the telemetry, which changes nothing else: %w", merge.Number, err))
							}
						}
						traced := changeLedger
						traced.Comment = func(review change.ReviewIndex, thread change.ThreadID, comment change.Comment) change.Recording {
							recording := changeLedger.Comment(review, thread, comment)
							switch recording.(type) {
							case change.Recorded:
								if err := recordHappening(dir, of, change.ThreadTrace{At: change.Instant(now().UnixMilli()), Review: review, Thread: thread, Entry: change.CommentOutline{}}); err != nil {
									untraced = errors.Join(untraced, fmt.Errorf("cannot record the comment that opens the thread %d in the telemetry, which changes nothing else: %w", thread, err))
								}
							case change.Preempted, change.RecordFailed:
							}
							return recording
						}
						traced.Add = func(review change.ReviewIndex, thread change.ThreadID, entry change.EntryIndex, turn change.Turn) change.Recording {
							recording := changeLedger.Add(review, thread, entry, turn)
							switch recording.(type) {
							case change.Recorded:
								at := change.Instant(now().UnixMilli())
								outline := change.ParseTurnOutline(entry, turn, func() change.PolicyReading {
									reading := change.ParsePolicyReading(readPolicies)
									switch r := reading.(type) {
									case change.PoliciesRead:
									case change.PoliciesUnread:
										untraced = errors.Join(untraced, fmt.Errorf("cannot record which of the policies an entry of the thread %d names in the telemetry, which changes nothing else: %w", thread, r.Err))
									}
									return reading
								})
								if err := recordHappening(dir, of, change.ThreadTrace{At: at, Review: review, Thread: thread, Entry: outline}); err != nil {
									untraced = errors.Join(untraced, fmt.Errorf("cannot record the %s in the thread %d in the telemetry, which changes nothing else: %w", outline.Kind, thread, err))
								}
							case change.Preempted, change.RecordFailed:
							}
							return recording
						}
						code, err := command(state, traced, facts, c, h.Name)
						moves, moveErr := change.ParseMoves(standing, func() (change.State, error) {
							return change.ParseState(facts, headAtFirst)
						}, now())
						unrecorded = errors.Join(unrecorded, moveErr)
						for _, move := range moves {
							unrecorded = errors.Join(unrecorded, recordHappening(dir, of, move))
						}
						return state, code, err
					}()
					if untraced != nil {
						if _, reportErr := fmt.Fprintln(stderr, untraced); reportErr != nil {
							code, err = 2, errors.Join(err, fmt.Errorf("cannot report what the telemetry was left without: %w", reportErr))
						}
					}
					if unrecorded != nil {
						if _, reportErr := fmt.Fprintf(stderr, "cannot record the state of the change in the telemetry, which changes nothing else: %s\n", unrecorded); reportErr != nil {
							code, err = 2, errors.Join(err, fmt.Errorf("cannot report the state left out of the telemetry: %w", reportErr))
						}
					}
					if releaseErr := held.Release(); releaseErr != nil {
						return nil, 2, errors.Join(err, fmt.Errorf("cannot release the ledger: %w", releaseErr))
					}
					return state, code, err
				case change.Unheld:
					return nil, 2, fmt.Errorf("cannot hold the ledger: %w", held.Err)
				}
				return nil, 2, fmt.Errorf("the ledger was not held: %v", holding)
			case change.Lost:
				return nil, 1, fmt.Errorf("the reflog of the branch %q does not hold its creation, so this change cannot be told from an earlier branch of its name: the reflog is disabled (core.logAllRefUpdates) or has expired", h.Name)
			}
			return nil, 2, fmt.Errorf("the creation of the branch %q was not read: %v", h.Name, created)
		case change.DefaultBranch:
			where = fmt.Sprintf("the default branch %q", h.Name)
		case change.Detached:
			where = "a detached HEAD"
		}
		if actsInEditingOnly[name] {
			return nil, 0, nil
		}
		return nil, 1, fmt.Errorf("%s holds no change; switch to the branch of a change", where)
	}
	name := strings.Join(asked, " ")
	command, known := commands[name]
	if review, parses := parsesItsArguments[first]; parses {
		arguments, err := change.ParseReviewArguments(asked[1:])
		switch err.(type) {
		case nil:
		case change.UsageError:
			return 2, err
		default:
			return 1, err
		}
		name, command, known = first, review(arguments), true
	}
	if first == "next" {
		arguments, err := change.ParseNextArguments(asked[1:])
		if err != nil {
			return 2, err
		}
		switch a := arguments.(type) {
		case change.CheckOnce:
			state, code, err := settle(first, commands[first])
			if err != nil {
				return code, err
			}
			return share(state, code)
		case change.CheckUntilSettled:
			value, set := lookupEnv("AONI_WAIT_SCALE")
			scale, err := change.ParseWaitScale(value, set)
			if err != nil {
				return 2, err
			}
			schedule := change.Schedule{Scale: scale, Limit: a.Limit, Start: now()}
			for round := 1; ; round++ {
				var checked bytes.Buffer
				state, code, err := settle(first, next(&checked))
				if err != nil {
					return code, err
				}
				switch s := change.Awaits(state).Step(schedule, round, random(), now()).(type) {
				case change.Stop:
					if _, err := checked.WriteTo(stdout); err != nil {
						return 2, fmt.Errorf("cannot write the state: %w", err)
					}
					return share(state, code)
				case change.Sleep:
					if _, err := fmt.Fprintln(stderr, s); err != nil {
						return 2, fmt.Errorf("cannot write what aoni waits for: %w", err)
					}
					sleep(s.For)
					head, process = sync.OnceValues(readHead), snapshot()
				}
			}
		}
	}
	if !known {
		return 2, errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|policies|telemetry|telemetry sync|telemetry archive|init|version|help")
	}
	_, code, err := settle(name, command)
	return code, err
}
