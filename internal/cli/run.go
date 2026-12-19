package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/ledger"
)

func Run(args []string, head func() (change.Branches, error), commonDir func() (string, error), creation func(string) (change.Creation, error), topLevel func() (string, error), workingTree func() (string, error), headTree func() (string, error), headCommit func() (string, error), push func(string) (change.Pushing, error), pullRequests func(string) ([]byte, error), runs func(string) ([]byte, error), merge func(change.PullRequestNumber, change.MergeMethod) error, readSettings func(string) ([]byte, error), open func(string, string, change.Known) ledger.Ledger, readChecks func(string) ([]change.CheckFile, error), readRules func(string) ([]change.RuleFile, error), changed func(change.Known, change.Tree) (string, error), changedSince func(change.Tree, change.Tree) (string, error), changedLines func(change.Known) (string, error), subjects func(change.Known) (string, error), diff func(change.Hash, change.Tree) (string, error), interdiff func(change.Tree, change.Tree) (string, error), runCheck func(string, change.Command) (change.Exited, error), clearExceptions func(string, change.ExceptionsFile) error, readExceptions func(string, change.ExceptionsFile) change.LedgerRead, readWorkflows func(string) ([]change.WorkflowFile, error), readPolicies func(string) ([]change.PolicyFile, error), writeSetting func(string, change.Setting) change.SettingWriting, treeOf func(change.Hash) (string, error), keep func(string, string, change.Keeping) error, drop func(string, string) change.Dropping, keptRefs func(string, string) (change.KeptRefs, error), startScreen func(string, change.Command, change.Commits, []change.PacedComment) ([]byte, error), screenComments func(string, change.Command, change.Port) ([]byte, error), addComment func(string, change.Command, change.Port, change.ScreenComment) error, stopScreen func(change.Pid) error, lineCounts func(change.Commits) (string, error), now func() time.Time, gitDir func() (string, error), readTranscript func(string) (change.Transcripts, error), openOffsets func(string) ledger.Offsets, statStdin func() (fs.FileInfo, error), stdin io.Reader, stdout io.Writer, stderr io.Writer) (int, error) {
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
	spend := func() (int, error) {
		info, err := statStdin()
		if err != nil {
			return 2, fmt.Errorf("cannot inspect stdin: %w", err)
		}
		input, err := change.ReadHookInput(info.Mode(), func() ([]byte, error) {
			return io.ReadAll(stdin)
		})
		if err != nil {
			return 2, fmt.Errorf("cannot read the input of the hook: %w", err)
		}
		named := change.ParseStopInput(input)
		switch t := named.(type) {
		case change.NoTranscript:
			return 0, nil
		case change.NamedTranscript:
			dir, err := gitDir()
			if err != nil {
				return 2, fmt.Errorf("cannot find the git directory of the working tree: %w", err)
			}
			branches, err := head()
			if err != nil {
				return 2, fmt.Errorf("cannot read HEAD from git: %w", err)
			}
			record := func(change.Tokens) change.Recording { return change.Recorded{} }
			switch h := change.ParseHead(branches).(type) {
			case change.ChangeBranch:
				common, err := commonDir()
				if err != nil {
					return 2, fmt.Errorf("cannot find the git directory: %w", err)
				}
				created, err := creation(h.Name)
				if err != nil {
					return 2, fmt.Errorf("cannot read the creation of the branch from its reflog: %w", err)
				}
				switch c := created.(type) {
				case change.Known:
					record = open(common, h.Name, c).Spend
				case change.Lost:
				}
			case change.DefaultBranch, change.Detached:
			}
			kept := openOffsets(dir)
			holding := kept.Hold()
			switch held := holding.(type) {
			case change.Held:
				transcripts, err := readTranscript(t.Path)
				var tokens change.Tokens
				if err == nil {
					var offsets change.Offsets
					offsets, err = change.ParseOffsets(kept.Read())
					if err == nil {
						var moved change.Offsets
						tokens, moved = offsets.Read(transcripts)
						if moveErr := kept.Move(moved); moveErr != nil {
							err = fmt.Errorf("cannot keep where the stop finished reading the transcript %q: %w", t.Path, moveErr)
						}
					}
				}
				if releaseErr := held.Release(); releaseErr != nil {
					err = errors.Join(err, fmt.Errorf("cannot release the offsets of the transcripts: %w", releaseErr))
				}
				if err != nil {
					return 2, err
				}
				switch r := record(tokens).(type) {
				case change.Recorded:
				case change.Preempted:
					return 2, fmt.Errorf("another stop recorded its tokens in the place of the tokens of the transcript %q", t.Path)
				case change.RecordFailed:
					return 2, fmt.Errorf("cannot record the tokens of the transcript %q: %w", t.Path, r.Err)
				}
				return 0, nil
			case change.Unheld:
				return 2, fmt.Errorf("cannot hold the offsets of the transcripts: %w", held.Err)
			}
			return 2, fmt.Errorf("the offsets of the transcripts were not held: %v", holding)
		}
		return 2, fmt.Errorf("the input of the hook was not parsed: %v", named)
	}
	hooks := map[string]struct {
		spend  func() (int, error)
		guard  []string
		passed hookAnswer
	}{
		"hook edit": {spend: func() (int, error) { return 0, nil }, guard: []string{"guard", "edit"}, passed: letting{}},
		"hook task": {spend: spend, guard: []string{"guard", "task"}, passed: blocking{reason: "aoni guard task passed and the change is in AgentReview; run aoni next for what to do there"}},
	}
	if hook, hooked := hooks[strings.Join(asked, " ")]; hooked {
		var written strings.Builder
		code, err := hook.spend()
		if err == nil {
			code, err = Run(hook.guard, head, commonDir, creation, topLevel, workingTree, headTree, headCommit, push, pullRequests, runs, merge, readSettings, open, readChecks, readRules, changed, changedSince, changedLines, subjects, diff, interdiff, runCheck, clearExceptions, readExceptions, readWorkflows, readPolicies, writeSetting, treeOf, keep, drop, keptRefs, startScreen, screenComments, addComment, stopScreen, lineCounts, now, gitDir, readTranscript, openOffsets, statStdin, strings.NewReader(""), io.Discard, &written)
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
		root, err := topLevel()
		if err != nil {
			return 2, fmt.Errorf("cannot find the root of the repository: %w", err)
		}
		files, err := readPolicies(root)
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
		read, err := readPolicies(root)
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
	settled := sync.OnceValues(func() (change.SettingsFile, error) {
		root, err := topLevel()
		if err != nil {
			return nil, fmt.Errorf("cannot find the root of the repository: %w", err)
		}
		content, err := readSettings(root)
		if err != nil {
			return nil, fmt.Errorf("cannot read .shampoo/settings.toml: %w", err)
		}
		return change.ParseSettingsFile(content), nil
	})
	configured := func(root string) ([]change.Check, []change.Rule, error) {
		files, err := readChecks(root)
		if err != nil {
			return nil, nil, fmt.Errorf("cannot read the configuration of the checks: %w", err)
		}
		checks, err := change.ParseChecks(files)
		if err != nil {
			return nil, nil, err
		}
		ruleFiles, err := readRules(root)
		if err != nil {
			return nil, nil, fmt.Errorf("cannot read the configuration of the rules: %w", err)
		}
		rules, err := change.ParseRules(ruleFiles)
		if err != nil {
			return nil, nil, err
		}
		return checks, rules, nil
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
	checked := func(changeLedger ledger.Ledger, root string, transition ruleTransition, direction change.NextDirection, rules []change.Rule, command string, steps []change.Step) (change.Excepting, change.Ceiling, func() (int, error), int, error) {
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
			exited, err := runCheck(root, step.Check.Command)
			if err != nil {
				return change.Excepting{}, nil, nil, 2, fmt.Errorf("cannot run the check %q: %w", step.Check.Name, err)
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
	commands := map[string]func(change.State, ledger.Ledger, change.Facts, change.Known, string) (int, error){
		"next": func(state change.State, changeLedger ledger.Ledger, facts change.Facts, created change.Known, branch string) (int, error) {
			last, err := change.ParseLeftScreen(state, facts.Reviews(), changeLedger.Screens, changeLedger.ScreenOpened)
			if err != nil {
				return 2, err
			}
			lines, err := change.LeftScreen(last, func(screen change.RecordedScreen) change.Recording {
				return changeLedger.Screen(screen.Review, screen.Index, change.ScreenStop{})
			}, func(screen change.Opened) error {
				root, err := topLevel()
				if err != nil {
					return fmt.Errorf("cannot find the root of the repository: %w", err)
				}
				settings, err := settled()
				if err != nil {
					return err
				}
				screening := change.ParseScreening(settings)
				switch sc := screening.(type) {
				case change.ScreenSet:
					return change.StopScreen(func(port change.Port) error {
						_, err := screenComments(root, sc.Command, port)
						return err
					}, stopScreen)(screen)
				case change.ScreenMisset:
					return sc.Err
				case change.NoScreen:
					return errors.New("no review screen is set in [screen] of .shampoo/settings.toml to ask it")
				}
				return fmt.Errorf("the review screen is set in no known way: %v", screening)
			})
			if err != nil {
				return 2, err
			}
			for _, line := range lines {
				if _, err := fmt.Fprintln(stderr, line); err != nil {
					return 2, fmt.Errorf("cannot say what became of the review screen: %w", err)
				}
			}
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
					reviewing, err := change.ParseReviewing(s, branch, created, topLevel, readPolicies, settled, treeOf, headTree)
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
				settings, err := settled()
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
				switch change.ParseScreening(settings).(type) {
				case change.ScreenSet, change.ScreenMisset:
					report = struct {
						State     change.State          `json:"state"`
						Action    change.Action         `json:"action"`
						Threads   []change.ListedThread `json:"threads"`
						Tasks     []change.ListedTask   `json:"tasks"`
						Change    change.Span           `json:"change"`
						Findings  []change.Listed       `json:"findings"`
						Decisions change.Decided        `json:"decisions"`
					}{state, change.ToScreen{}, s.Threads.Listing(), s.Threads.Tasks(), s.Change.Span(ends), noted.Findings, noted.Decided}
				case change.NoScreen:
				}
			case change.PR:
				report = struct {
					State    change.State  `json:"state"`
					Approval change.Tree   `json:"approval"`
					Action   change.Action `json:"action"`
				}{state, s.Approval.Tree, s.Action}
				switch s.Action.(type) {
				case change.OpenPR:
					decided, err := change.ParseDecided(facts, changeLedger.AskedQuestion, changeLedger.GivenAnswer)
					if err != nil {
						return 2, err
					}
					report = struct {
						State    change.State  `json:"state"`
						Approval change.Tree   `json:"approval"`
						Action   change.Action `json:"action"`
						Summary  string        `json:"summary"`
					}{state, s.Approval.Tree, s.Action, change.Summary(decided, s.Approval)}
				case change.Wait, change.FixPR, change.Continue, change.MergedPR, change.ToReview, change.HandToHuman, change.ReviewWorkflow, change.ToScreen:
				}
			case change.Failing:
				decisions, err := decided()
				if err != nil {
					return 2, err
				}
				switch f := s.Fault.(type) {
				case change.ChecksFailed:
					report = struct {
						State     change.State     `json:"state"`
						Action    change.Action    `json:"action"`
						Failures  []change.Failure `json:"failures"`
						Decisions change.Decided   `json:"decisions"`
					}{state, change.FixPR{}, append([]change.Failure{f.First}, f.Rest...), decisions}
				case change.Conflicted:
					report = struct {
						State    change.State     `json:"state"`
						Action   change.Action    `json:"action"`
						Failures []change.Failure `json:"failures"`
						Conflict struct {
							Base string `json:"base"`
						} `json:"conflict"`
						Decisions change.Decided `json:"decisions"`
					}{state, change.FixPR{}, f.Failures, struct {
						Base string `json:"base"`
					}{f.Base}, decisions}
				}
			case change.Overtaken:
				decisions, err := decided()
				if err != nil {
					return 2, err
				}
				report = struct {
					State     change.State   `json:"state"`
					Action    change.Action  `json:"action"`
					Decisions change.Decided `json:"decisions"`
				}{state, change.Continue{}, decisions}
			case change.Merged:
				telemetry, err := change.ParseTelemetry(changeLedger.Statistics(), changeLedger.Statistic, branch, created)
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
				signal := func(measured change.Measured) (any, int, error) {
					effect := change.ParseEffect(measured.Earlier, measured.Measures).Comparisons()
					outliers := change.ParseLimits(measured.Earlier).Outliers(branch, measured.Measures)
					if len(outliers) == 0 {
						return struct {
							State  change.State        `json:"state"`
							Action change.Action       `json:"action"`
							Effect []change.Comparison `json:"effect,omitempty"`
						}{state, change.MergedPR{}, effect}, 0, nil
					}
					return recorded(changeLedger.ReviewWorkflow(measured.Next), "the workflow review", func() (any, int, error) {
						return struct {
							State       change.State              `json:"state"`
							Action      change.Action             `json:"action"`
							Outliers    []change.Outlier          `json:"outliers"`
							MustThreads []change.ListedMustThread `json:"must-threads,omitempty"`
							Effect      []change.Comparison       `json:"effect,omitempty"`
						}{state, change.ReviewWorkflow{}, outliers, measured.MustThreads(branch), effect}, 0, nil
					})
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
					signalled, code, err := handedOver(t.History, func() (any, int, error) {
						return signal(t)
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
					}, tokens, created, now())
					if err != nil {
						return 2, err
					}
					merged := change.MergedChange{Change: branch, Creation: created.Entry, Measures: measures, Listed: listed, Approval: &change.RecordedApproval{By: s.By}}
					signalled, code, err := recorded(changeLedger.Measure(t.Next, merged), "the measures of the change", func() (any, int, error) {
						history := append(slices.Clip(t.Earlier), merged)
						return handedOver(history, func() (any, int, error) {
							return signal(change.Measured{Next: t.Next + 1, Measures: measures, Listed: listed, Earlier: t.Earlier, History: history})
						})
					})
					if err != nil {
						return code, err
					}
					report = signalled
				case change.Reviewed:
					handed, code, err := handedOver(t.History, func() (any, int, error) {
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
			if err := json.NewEncoder(stdout).Encode(report); err != nil {
				return 2, fmt.Errorf("cannot write the state: %w", err)
			}
			return 0, nil
		},
		"agree": func(state change.State, changeLedger ledger.Ledger, _ change.Facts, _ change.Known, _ string) (int, error) {
			agree := func(record func(change.Decisions) change.Recording) (int, error) {
				input, err := io.ReadAll(stdin)
				if err != nil {
					return 2, fmt.Errorf("cannot read the decisions: %w", err)
				}
				decisions, err := change.ParseDecisions(input)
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
			case change.PR, change.Failing, change.Overtaken:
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
			case change.PR, change.Failing, change.Overtaken:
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
			case change.PR, change.Failing, change.Overtaken:
				return 1, errors.New("the change is approved and in PR; no question is open; aoni answer leaves Asking, Stuck and HumanReview only")
			case change.Merged:
				telemetry, err := change.ParseTelemetry(changeLedger.Statistics(), changeLedger.Statistic, branch, created)
				if err != nil {
					return 2, err
				}
				var history []change.Statistic
				switch t := telemetry.(type) {
				case change.Unmeasured:
					history = t.Earlier
				case change.Measured:
					history = t.History
				case change.Reviewed:
					history = t.History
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
				case change.SettledThreads:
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
			case change.PR, change.Failing, change.Overtaken:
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
		"guard task": func(state change.State, changeLedger ledger.Ledger, _ change.Facts, created change.Known, _ string) (int, error) {
			switch s := state.(type) {
			case change.Editing:
				root, err := topLevel()
				if err != nil {
					return 2, fmt.Errorf("cannot find the root of the repository: %w", err)
				}
				checks, rules, err := configured(root)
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
				steps, err := change.ParsePlan(checks, rules, change.OnTask, diff)
				if err != nil {
					return 2, err
				}
				excepting, ceiling, recordRuns, code, err := checked(changeLedger, root, ruleTransition{transition: change.OnTask, at: func(rule change.Checked) change.RuleCounting { return rule.AtTask }}, s.Direction, rules, "aoni guard task", steps)
				if err != nil {
					return code, err
				}
				outcome := change.ParseRuns(excepting.Judged)
				failed := func(code int, cause error, wrap func(...error) error) (int, error) {
					settings, err := settled()
					if err != nil {
						return 2, errors.Join(cause, err)
					}
					budget, err := change.ParseBudget(settings)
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
			case change.PR, change.Failing, change.Overtaken:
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
		"guard edit": func(state change.State, changeLedger ledger.Ledger, _ change.Facts, _ change.Known, _ string) (int, error) {
			switch s := state.(type) {
			case change.Editing:
				id, err := workingTree()
				if err != nil {
					return 2, fmt.Errorf("cannot compute the hash of the working tree: %w", err)
				}
				tree, err := change.ParseTree(id)
				if err != nil {
					return 2, fmt.Errorf("git gave no hash of the working tree: %w", err)
				}
				edit, err := change.ParseEdit(tree, changeLedger.EditPassed(), changeLedger.EditFailed(), changeLedger.EditMisbehaved(), headTree, changedSince)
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
					checks, rules, err := configured(root)
					if err != nil {
						return 2, err
					}
					steps, err := change.ParsePlan(checks, rules, change.OnEdit, e.Changed)
					if err != nil {
						return 2, err
					}
					excepting, ceiling, recordCharges, code, err := checked(changeLedger, root, ruleTransition{transition: change.OnEdit, at: func(rule change.Checked) change.RuleCounting { return rule.AtEdit }}, s.Direction, rules, "aoni guard edit", steps)
					if err != nil {
						return code, err
					}
					verdict, err := change.ParseEditVerdict(tree, change.ParseRuns(excepting.Judged), ceiling)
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
			case change.Scoping, change.Asking, change.AgentReview, change.HumanReview, change.PR, change.Failing, change.Overtaken, change.Merged, change.Stuck, change.Abandoned:
				return 0, nil
			}
			return 2, fmt.Errorf("the change is in no state: %v", state)
		},
		"screen": func(state change.State, changeLedger ledger.Ledger, facts change.Facts, created change.Known, branch string) (int, error) {
			switch s := state.(type) {
			case change.HumanReview:
				root, err := topLevel()
				if err != nil {
					return 2, fmt.Errorf("cannot find the root of the repository: %w", err)
				}
				settings, err := settled()
				if err != nil {
					return 2, err
				}
				screening := change.ParseScreening(settings)
				switch sc := screening.(type) {
				case change.NoScreen:
					return 1, errors.New("no review screen is set in [screen] of .shampoo/settings.toml; the human comments in the conversation, through aoni answer")
				case change.ScreenMisset:
					return 2, sc.Err
				case change.ScreenSet:
					round, err := change.ParseRoundScreen(changeLedger.Screens(s.Review))
					if err != nil {
						return 2, err
					}
					printed := func(url string, code int, err error) (int, error) {
						if writeErr := json.NewEncoder(stdout).Encode(struct {
							URL string `json:"url"`
						}{url}); writeErr != nil {
							return 2, errors.Join(err, fmt.Errorf("cannot write the url of the review screen: %w", writeErr))
						}
						return code, err
					}
					start := func(index change.ScreenIndex, threads []change.ListedThread, replacing change.Replacing) (change.Opened, int, error) {
						commits, err := change.ParseCommits(s.Change, created, headCommit, func() (change.KeptRefs, error) {
							return keptRefs(branch, changeLedger.Name)
						})
						if err != nil {
							return change.Opened{}, 2, err
						}
						noted, err := change.ParseNoted(facts, changeLedger.AskedQuestion, changeLedger.GivenAnswer)
						if err != nil {
							return change.Opened{}, 2, err
						}
						bodies, err := change.NoteBodies(noted)
						if err != nil {
							return change.Opened{}, 2, err
						}
						numstat, err := lineCounts(commits)
						if err != nil {
							return change.Opened{}, 2, fmt.Errorf("cannot read from git the lines the change adds and removes in each file: %w", err)
						}
						place, err := change.ParseNotesPlace(numstat)
						if err != nil {
							return change.Opened{}, 2, err
						}
						notes := change.NoteComments(place, bodies)
						comments, err := change.PreloadComments(threads)
						if err != nil {
							return change.Opened{}, 2, err
						}
						started, err := startScreen(root, sc.Command, commits, change.Paced(now(), append(notes, comments...)))
						if err != nil {
							return change.Opened{}, 2, fmt.Errorf("the review screen %q cannot start: %w", sc.Command, err)
						}
						opened, err := change.ParseOpened(started)
						if err != nil {
							return change.Opened{}, 2, fmt.Errorf("the review screen %q started, but what it printed is not in the shape of difit: %w", sc.Command, err)
						}
						listing, err := screenComments(root, sc.Command, opened.Port)
						if err != nil {
							return change.Opened{}, 2, fmt.Errorf("the review screen %q at %s cannot give its comments: %w", sc.Command, opened.URL, err)
						}
						record, err := change.ParseScreenStart(opened, listing, notes, threads)
						if err != nil {
							return change.Opened{}, 2, fmt.Errorf("the review screen %q at %s: %w", sc.Command, opened.URL, err)
						}
						recording := changeLedger.Screen(s.Review, index, record)
						switch w := recording.(type) {
						case change.Recorded:
							lines, err := change.Replaced(replacing, func(screen change.RecordedScreen) change.Recording {
								return changeLedger.Screen(screen.Review, screen.Index, change.ScreenStop{})
							}, func(port change.Port) error {
								_, err := screenComments(root, sc.Command, port)
								return err
							}, stopScreen, opened)
							if err != nil {
								return change.Opened{}, 2, err
							}
							for _, line := range lines {
								if _, err := fmt.Fprintln(stderr, line); err != nil {
									return change.Opened{}, 2, fmt.Errorf("cannot say what became of the earlier review screen: %w", err)
								}
							}
							for _, line := range change.NotesAside(place, bodies) {
								if _, err := fmt.Fprintln(stderr, line); err != nil {
									return change.Opened{}, 2, fmt.Errorf("cannot give the notes that are not in the review screen: %w", err)
								}
							}
							return opened, 0, nil
						case change.Preempted:
							return change.Opened{}, 1, fmt.Errorf("the review screen at %s is open, but another aoni screen recorded a screen in its place first; run aoni screen again", opened.URL)
						case change.RecordFailed:
							return change.Opened{}, 2, fmt.Errorf("the review screen at %s is open, but it cannot be recorded: %w", opened.URL, w.Err)
						}
						return change.Opened{}, 2, fmt.Errorf("the review screen at %s is open, but it was not recorded: %v", opened.URL, recording)
					}
					switch r := round.(type) {
					case change.ScreenUnstarted:
						replacing, err := change.ParseEarlierRound(s.Review, changeLedger.Screens, changeLedger.ScreenOpened)
						if err != nil {
							return 2, err
						}
						opened, code, err := start(r.Index, s.Threads.Listing(), replacing)
						if err != nil {
							return code, err
						}
						return printed(opened.URL, 0, nil)
					case change.ScreenStarted:
						copied, err := change.ParseScreenCopy(r.Index, changeLedger.ScreenOpened(s.Review, r.Index), changeLedger.Threads(s.Review), func(thread change.ThreadID) change.LedgerRead {
							return changeLedger.Thread(s.Review, thread)
						}, func(thread change.ThreadID) change.Count {
							return changeLedger.Entries(s.Review, thread)
						}, func(thread change.ThreadID, at change.EntryIndex) change.LedgerRead {
							return changeLedger.Entry(s.Review, thread, at)
						})
						if err != nil {
							return 2, err
						}
						listing, err := screenComments(root, sc.Command, copied.Opened.Port)
						if err != nil {
							opened, code, startErr := start(r.Index+1, s.Threads.Listing(), change.ReplacingNone{})
							if startErr != nil {
								return code, startErr
							}
							if _, writeErr := fmt.Fprintf(stderr, "the review screen %q at %s has stopped (%v), so aoni started it again at %s with the threads of the ledger; what the human wrote there since the last sync is lost, to be written again\n", sc.Command, copied.Opened.URL, err, opened.URL); writeErr != nil {
								return 2, fmt.Errorf("cannot say that the review screen was started again: %w", writeErr)
							}
							return printed(opened.URL, 0, nil)
						}
						shown, err := change.ParseScreenListing(listing)
						if err != nil {
							return 2, fmt.Errorf("the review screen %q at %s: %w", sc.Command, copied.Opened.URL, err)
						}
						copies := change.ParseCopies(shown, copied, s.Threads.Listing())
						refused := []error{}
						copiedAs := func(record func(change.HumanReview) (change.Recording, error), what string, then func(change.HumanReview) (int, error)) (int, error) {
							current, err := change.ParseState(facts, headTree)
							if err != nil {
								return 2, err
							}
							switch human := current.(type) {
							case change.HumanReview:
								recording, err := record(human)
								if err != nil {
									refused = append(refused, fmt.Errorf("%s is not recorded: %w", what, err))
									return 0, nil
								}
								switch w := recording.(type) {
								case change.Recorded:
									return then(human)
								case change.Preempted:
									return 1, fmt.Errorf("another aoni recorded in the threads first, so %s is not recorded; run aoni screen again", what)
								case change.RecordFailed:
									return 2, fmt.Errorf("cannot record %s: %w", what, w.Err)
								}
								return 2, fmt.Errorf("%s was not recorded: %v", what, recording)
							case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.PR, change.Failing, change.Overtaken, change.Merged, change.Stuck, change.Abandoned:
							}
							return 2, fmt.Errorf("the change left HumanReview before %s was recorded", what)
						}
						said := func(thread change.ThreadID, message change.ScreenSaid) (int, error) {
							switch m := message.(type) {
							case change.ScreenAnswer:
								return copiedAs(func(human change.HumanReview) (change.Recording, error) {
									next, err := human.Threads.NextEntry(thread)
									if err != nil {
										return nil, err
									}
									return changeLedger.CopyAnswer(s.Review, thread, next, change.CopiedAnswer{Answer: m.Answer.Answer, Classification: m.Answer.Classification, Copied: change.MessageCopied{Screen: r.Index, Message: m.Message}}), nil
								}, fmt.Sprintf("the message %s %q of the review screen", m.Message, m.Body), func(change.HumanReview) (int, error) {
									return 0, nil
								})
							case change.ScreenRefusal:
								refused = append(refused, fmt.Errorf("the message %s %q of the review screen is not recorded: %s", m.Message, m.Body, m.Reason))
								return 0, nil
							}
							return 2, fmt.Errorf("the message of the review screen is of no kind: %v", message)
						}
						for _, copying := range copies {
							code, err := 0, error(nil)
							switch c := copying.(type) {
							case change.ScreenOpening:
								code, err = copiedAs(func(human change.HumanReview) (change.Recording, error) {
									return changeLedger.CopyComment(s.Review, human.Threads.NextThread(), change.CopiedComment{Comment: c.Comment, Copied: change.ThreadCopied{Screen: r.Index, Thread: c.Thread, Message: c.Message}}), nil
								}, fmt.Sprintf("the message %s %q of the review screen", c.Message, c.Comment.Answer), func(human change.HumanReview) (int, error) {
									thread := human.Threads.NextThread()
									for _, answer := range c.Answers {
										if code, err := said(thread, answer); err != nil {
											return code, err
										}
									}
									return 0, nil
								})
							case change.ScreenAnswering:
								code, err = said(c.Thread, c.Said)
							case change.ScreenRemoval:
								code, err = copiedAs(func(human change.HumanReview) (change.Recording, error) {
									return remarked(changeLedger, human, change.Following(c))
								}, fmt.Sprintf("the removal of the thread %d in the review screen", c.Thread), func(change.HumanReview) (int, error) {
									return 0, nil
								})
							case change.ScreenRefusal:
								refused = append(refused, fmt.Errorf("the message %s %q of the review screen is not recorded: %s", c.Message, c.Body, c.Reason))
							}
							if err != nil {
								return code, err
							}
						}
						current, err := change.ParseState(facts, headTree)
						if err != nil {
							return 2, err
						}
						url := copied.Opened.URL
						switch human := current.(type) {
						case change.HumanReview:
							recopied, err := change.ParseScreenCopy(r.Index, changeLedger.ScreenOpened(s.Review, r.Index), changeLedger.Threads(s.Review), func(thread change.ThreadID) change.LedgerRead {
								return changeLedger.Thread(s.Review, thread)
							}, func(thread change.ThreadID) change.Count {
								return changeLedger.Entries(s.Review, thread)
							}, func(thread change.ThreadID, at change.EntryIndex) change.LedgerRead {
								return changeLedger.Entry(s.Review, thread, at)
							})
							if err != nil {
								return 2, err
							}
							open := human.Threads.Listing()
							replies, err := change.ParseReplies(recopied, open, func(mark change.ScreenMark) change.LedgerRead {
								return changeLedger.ScreenMarked(s.Review, r.Index, mark)
							})
							if err != nil {
								return 2, err
							}
							switch p := change.ParsePlacing(shown, recopied, open, replies).(type) {
							case change.RepliesPlaced:
								show := change.ShownOnce(func(mark change.ScreenMark) change.Recording {
									return changeLedger.Screen(s.Review, r.Index, mark)
								}, func(comment change.ScreenComment) error {
									return addComment(root, sc.Command, copied.Opened.Port, comment)
								})
								for _, reply := range p.Replies {
									if err := show(reply); err != nil {
										return 2, fmt.Errorf("the review screen %q at %s cannot show %q in the thread %d: %w", sc.Command, copied.Opened.URL, reply.Comment.Body, reply.Mark.MarkedThread(), err)
									}
								}
							case change.ScreenRestart:
								opened, code, err := start(r.Index+1, open, change.ReplacingRestarted{Earlier: change.RecordedScreen{Review: s.Review, Index: r.Index, Opened: copied.Opened}})
								if err != nil {
									return code, err
								}
								named := []string{}
								for _, thread := range p.Threads {
									named = append(named, fmt.Sprintf("thread %d", thread))
								}
								if _, writeErr := fmt.Fprintf(stderr, "the review screen %q at %s cannot show %s in its own place, so aoni started it again at %s with the threads of the ledger, where the human goes on\n", sc.Command, copied.Opened.URL, strings.Join(named, ", "), opened.URL); writeErr != nil {
									return 2, fmt.Errorf("cannot say that the review screen was started again: %w", writeErr)
								}
								url = opened.URL
								for i, refusal := range refused {
									refused[i] = fmt.Errorf("%w; it is not in the new review screen at %s, so the human writes it again there if it is still meant", refusal, opened.URL)
								}
							}
						case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.PR, change.Failing, change.Overtaken, change.Merged, change.Stuck, change.Abandoned:
						}
						if rejected := errors.Join(refused...); rejected != nil {
							return printed(url, 1, rejected)
						}
						return printed(url, 0, nil)
					}
					return 2, fmt.Errorf("the review screens of the round are in no standing: %v", round)
				}
				return 2, fmt.Errorf("the review screen is set in no way: %v", screening)
			case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.PR, change.Failing, change.Overtaken, change.Merged, change.Stuck, change.Abandoned:
				return 1, errors.New("the change is not in HumanReview; aoni screen opens the review screen of HumanReview only")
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
						ruleFiles, err := readRules(root)
						if err != nil {
							return 2, fmt.Errorf("cannot read the configuration of the rules: %w", err)
						}
						rules, err := change.ParseRules(ruleFiles)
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
						files, err := readChecks(root)
						if err != nil {
							return 2, fmt.Errorf("cannot read the configuration of the checks: %w", err)
						}
						checks, err := change.ParseChecks(files)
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
					case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.PR, change.Failing, change.Overtaken, change.Merged, change.Stuck, change.Abandoned:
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
								return then()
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
					case change.PR, change.Failing, change.Overtaken:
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
					case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.PR, change.Failing, change.Overtaken, change.Merged, change.Stuck, change.Abandoned:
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
					case change.PR, change.Failing, change.Overtaken:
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
					switch n := gathering.Policies().(type) {
					case change.Unnamed:
					case change.Named:
						root, err := topLevel()
						if err != nil {
							return 2, fmt.Errorf("cannot find the root of the repository: %w", err)
						}
						files, err := readPolicies(root)
						if err != nil {
							return 2, fmt.Errorf("cannot read the policies: %w", err)
						}
						policies, err := change.ParsePolicies(files)
						if err != nil {
							return 2, err
						}
						violations = append(violations, policies.Judge(n)...)
					}
					id, err := headTree()
					if err != nil {
						return 2, fmt.Errorf("cannot read the tree of the branch head: %w", err)
					}
					tree, err := change.ParseTree(id)
					if err != nil {
						return 2, fmt.Errorf("git gave no tree of the branch head: %w", err)
					}
					switch p := gathering.Places().(type) {
					case change.Unplaced:
					case change.Placed:
						patch, err := diff(created.Start, tree)
						if err != nil {
							return 2, fmt.Errorf("cannot diff the change: %w", err)
						}
						log, err := subjects(created)
						if err != nil {
							return 2, fmt.Errorf("cannot list the commits of the change: %w", err)
						}
						extent, err := change.ParseExtent(patch, log)
						if err != nil {
							return 2, err
						}
						violations = append(violations, extent.Judge(p)...)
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
								since, err := interdiff(seen.Tree, tree)
								if err != nil {
									return 2, fmt.Errorf("cannot diff the change since the latest review: %w", err)
								}
								before, err := diff(created.Start, seen.Tree)
								if err != nil {
									return 2, fmt.Errorf("cannot diff the change up to the latest review: %w", err)
								}
								lateness, err := change.ParseLateness(since, before)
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
						record := change.ReviewRecord{Review: review, Saw: change.Kept{Tree: tree}, Direction: s.Counting.Direction, Convergence: convergence}
						content, err := json.Marshal(record)
						if err != nil {
							return 2, fmt.Errorf("cannot encode the review: %w", err)
						}
						return then(content, func(after func() (int, error)) (int, error) {
							recording := changeLedger.Review(s.Review, record)
							switch r := recording.(type) {
							case change.Recorded:
								return kept(changeLedger, branch, change.KeepingReview{Review: s.Review}, "the review", after)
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
				case change.PR, change.Failing, change.Overtaken:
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
	if !known {
		return 2, errors.New("usage: aoni next|agree|ask|answer|guard task|guard edit|hook task|hook edit|review|approve|screen|policies|init|version|help")
	}
	branches, err := head()
	if err != nil {
		return 2, fmt.Errorf("cannot read HEAD from git: %w", err)
	}
	var where string
	switch h := change.ParseHead(branches).(type) {
	case change.ChangeBranch:
		dir, err := commonDir()
		if err != nil {
			return 2, fmt.Errorf("cannot find the git directory: %w", err)
		}
		created, err := creation(h.Name)
		if err != nil {
			return 2, fmt.Errorf("cannot read the creation of the branch from its reflog: %w", err)
		}
		switch c := created.(type) {
		case change.Known:
			changeLedger := open(dir, h.Name, c)
			holding := changeLedger.Hold()
			switch held := holding.(type) {
			case change.Held:
				facts := change.Facts{Decisions: changeLedger.Read, LegacyDone: changeLedger.LegacyDone, Declarations: changeLedger.Rounds, Questions: changeLedger.Asked, Answers: changeLedger.Answered, Stops: changeLedger.Stopped, Stop: changeLedger.Stops, Directions: changeLedger.Directed, Direction: changeLedger.Direction, Rescope: changeLedger.Rescoped, Failures: changeLedger.Failures, Reviews: changeLedger.Reviewed, Review: changeLedger.Findings, Resolutions: changeLedger.Resolved, Resolution: changeLedger.Settled, Dispute: changeLedger.Disputed, Threads: changeLedger.Threads, Thread: changeLedger.Thread, Entries: changeLedger.Entries, Entry: changeLedger.Entry, Filed: changeLedger.Filed, Approval: changeLedger.Approval, LegacyApproval: changeLedger.LegacyApproval}
				state, err := change.ParseState(facts, headTree)
				switch s := state.(type) {
				case change.PR:
					if actsInEditingOnly[name] {
						break
					}
					pushing, pushErr := push(h.Name)
					if pushErr != nil {
						err = fmt.Errorf("cannot read from git the repository the branch %q is pushed to: %w", h.Name, pushErr)
						break
					}
					switch p := pushing.(type) {
					case change.NoRepository:
						noRepository := fmt.Errorf("the push URL %q of the remote %q names no repository: its path gives no owner or no name", p.URL, p.Remote)
						if releaseErr := held.Release(); releaseErr != nil {
							return 2, errors.Join(noRepository, fmt.Errorf("cannot release the ledger: %w", releaseErr))
						}
						return 1, noRepository
					case change.Pushable:
						list, readErr := pullRequests(h.Name)
						if readErr != nil {
							err = fmt.Errorf("cannot read the pull request of the branch %q from gh: %w", h.Name, readErr)
							break
						}
						decision, parseErr := change.ParseMerge(s.Approval, c, p.Push, headCommit, func() ([]change.WorkflowFile, error) {
							root, err := topLevel()
							if err != nil {
								return nil, fmt.Errorf("cannot find the root of the repository: %w", err)
							}
							return readWorkflows(root)
						}, func() ([]byte, error) {
							return runs(h.Name)
						}, list)
						if parseErr != nil {
							err = parseErr
							break
						}
						settings := func() (change.Settings, error) {
							file, err := settled()
							if err != nil {
								return change.Settings{}, err
							}
							return change.ParseSettings(file)
						}
						switch d := decision.(type) {
						case change.Settled:
							state = d.State
						case change.Waiting:
							state = change.PR{Approval: d.Approval, Action: change.Wait{}}
							if !settlesItsPullRequest[name] {
								break
							}
							parsed, settingsErr := settings()
							if settingsErr != nil {
								err = settingsErr
								break
							}
							err = d.Within(h.Name, now(), parsed.MaxWait)
						case change.MergeNow:
							if !settlesItsPullRequest[name] {
								break
							}
							parsed, settingsErr := settings()
							if settingsErr != nil {
								err = settingsErr
								break
							}
							if mergeErr := merge(d.Number, parsed.Merge); mergeErr != nil {
								err = fmt.Errorf("cannot merge the pull request %d: %w", d.Number, mergeErr)
								break
							}
							state = change.Merged{By: s.Approval.By}
						}
					}
				case change.Scoping, change.Editing, change.Asking, change.AgentReview, change.HumanReview, change.Failing, change.Overtaken, change.Merged, change.Stuck, change.Abandoned:
				}
				if err != nil {
					if releaseErr := held.Release(); releaseErr != nil {
						return 2, errors.Join(err, fmt.Errorf("cannot release the ledger: %w", releaseErr))
					}
					return 2, err
				}
				code, err := command(state, changeLedger, facts, c, h.Name)
				if releaseErr := held.Release(); releaseErr != nil {
					return 2, errors.Join(err, fmt.Errorf("cannot release the ledger: %w", releaseErr))
				}
				return code, err
			case change.Unheld:
				return 2, fmt.Errorf("cannot hold the ledger: %w", held.Err)
			}
			return 2, fmt.Errorf("the ledger was not held: %v", holding)
		case change.Lost:
			return 1, fmt.Errorf("the reflog of the branch %q does not hold its creation, so this change cannot be told from an earlier branch of its name: the reflog is disabled (core.logAllRefUpdates) or has expired", h.Name)
		}
		return 2, fmt.Errorf("the creation of the branch %q was not read: %v", h.Name, created)
	case change.DefaultBranch:
		where = fmt.Sprintf("the default branch %q", h.Name)
	case change.Detached:
		where = "a detached HEAD"
	}
	if actsInEditingOnly[name] {
		return 0, nil
	}
	return 1, fmt.Errorf("%s holds no change; switch to the branch of a change", where)
}
