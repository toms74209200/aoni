---
name: aoni-telemetry
description: >-
  Answer questions from `aoni telemetry` about how work is going: where policies
  have holes, where work waits, where tokens go, which checks earn their cost, and
  whether a process change (a policy, rule, check, settings, or aoni itself) helped.
  Provides a `jq` query for each question, how to read its output, and what the
  records do not show. Use when asked one of these questions, asked for numbers on
  changes, reviews, checks, CI, or tokens in a repository with `.shampoo/`, or asked
  what to improve in the process. Not for working on a change; use `aoni-start` for
  that.
---

# Reading the telemetry

`aoni telemetry` prints what aoni measured in this clone, and in other clones where the project shares it, one JSON object per line. Do not judge the numbers; aoni does not either. Report the numbers and what they leave open. End with a proposal for the human to decide on.

| The human asks | Section |
|---|---|
| What do reviews miss? Which policy is unclear, unused or missing? | 1. Where the policies have holes |
| Why do changes or reviews take so long? What are we waiting for? | 2. Where work waits |
| What uses the tokens? Are the tasks too large? | 3. Where tokens go |
| Is this check worth running? What do the checks catch? | 4. Which checks earn their cost |
| Did the new policy, rule, check, setting or version of aoni help? | 5. Whether a change to the process helped |

For a broader question, such as what to improve, work through sections 1 to 4.

## Rules

- **Count first.** Run the query in "What there is" before any other.
- **Report every number with its count:** "4 of 31 reviews", "a median of 3 hours over 12 changes". When the changes behind a number are few enough to name, name them instead of a median or share. State that they show what happened, not what usually happens.
- **Do not call a number good, bad, high, or low, and do not set a target.** State the number and show it alongside another number from this repository.
- **Do not compare people.** The records do not name anyone. Do not infer who did the work from a branch or pull request.
- **A median of an even count is the lower of the two middle values.** Of two changes it is the smaller one: name both instead.
- **A missing record is not a zero.** A `null` in the output, or a record type not listed in "What there is", means nothing was recorded.
- **The queries require `jq` 1.6 or later.** If it is missing, ask the human to install it. If `aoni telemetry` fails, report its stderr and stop.

## What there is

Where `share-since` is set under `[telemetry]` in `.shampoo/settings.toml` on the default branch, run `aoni telemetry sync` first, and tell the human that it also sends the records of this clone to the remote. The output then holds the records of the other clones too.

```sh
aoni telemetry | jq -sc '
  def at: ."seen-at" // ."recorded-at" // ."started-at";
  group_by(.type)[]
  | {type: .[0].type, records: length, changes: (map(.change.id) | unique | length),
     first: (.[0] | at), last: (.[-1] | at)}'
```

- No output: this clone holds no records. Say so and stop.
- `changes` for `change-merge` is the number of merged changes. Any other change is in progress, abandoned, or merged without a record.
- Two clones that recorded the same change give it two ids, so `changes` counts it twice, here and in the other queries. Only the second query of section 2 counts an attempt or a merge that both recorded once. In the rows per change (section 3), two rows with one `pull_request` are one change: count it once, also in `merged_changes` (section 5).
- A missing type answers nothing. Each query names the types it reads. If any is missing, state which part of the question remains open.
- `first` is when records of that type begin. Nothing before then is counted, so a change that was in progress at that time shows only its later part.

## 1. Where the policies have holes

```sh
aoni telemetry | jq -sc '
  def of($type): map(select(.type == $type));
  [of("agent-review")[] | . as $r | .findings[] | select(.severity == "must")
   | . + {at: [$r.change.id, $r.review, .id], before: [$r.change.id, $r.review - 1, .repeats]}] as $musts
  | [of("finding-dispute")[] | [.change.id, .review, .finding]] as $disputes
  | [of("thread-entry") | group_by([.change.id, .review, .thread])[] | select(any(.kind == "resolution"))] as $threads
  | [$threads[] | map(select(.severity)) | last | select(.severity == "must")
     | .policy // {"absent": "(not in the project)", "unread": "(policies not readable)"}[."untold-policy" // ""] // "(none named)"] as $missed
  | [of("agent-review")[].policies // [] | .[]] as $given
  | (($given + $missed + [$musts[].policy] | unique[]) as $p
     | {policy: $p,
        reviews: ($given | map(select(. == $p)) | length),
        found: ($musts | map(select(.policy == $p and .repeats == null)) | length),
        disputed: ($musts | map(select(.policy == $p and (.at | IN($disputes[])))) | length),
        kept: ($musts | map(select(.policy == $p and .kept and (.before | IN($disputes[])))) | length),
        missed: ($missed | map(select(. == $p)) | length)}),
    {reviews: (of("agent-review") | length),
     changes_reviewed: (of("agent-review") | map(.change.id) | unique | length),
     changes_seen_by_human: (of("state-entry") | map(select(.state == "HumanReview").change.id) | unique | length),
     threads: ($threads | length),
     shift_right: ($threads | map(select(map(select(has("shift-right"))) | last | ."shift-right")) | length),
     questions: ([of("state-entry") | group_by(.change.id)[] | [null] + map(.state)
                   | range(1; length) as $i | select(.[$i] == "Asking" and .[$i - 1] != "Asking")] | length)}'
```

Prints one row per policy, then a row of totals. `reviews` is how many reviews were given the policy. `found` counts its `must` findings. `disputed` counts findings the authoring agent disputed, and `kept` counts those the next review kept after the dispute. `missed` counts resolved threads that ended as `must`: what the human found after agent review passed the change.

- `missed` on a named policy: the principle exists, but the reviewer did not apply it. Compare its `text` with what the human tells you about the thread, and state what the policy leaves open. If `reviews` is 0, no recorded review was given the policy. See whether it has `review = true`.
- `missed` on `(none named)` or `(not in the project)`: no policy covers it, or nobody named the one that does. These are the candidates for a new check or policy.
- A policy without a row was given to no recorded review, and no finding or thread names it. See whether it has `review = true`.
- `disputed`: the author and the reviewer interpreted the policy differently. `kept` shows how often the reviewer stood by it.
- `reviews` with `found` 0 and `missed` 0: nothing was found under this policy. The records do not show whether the policy prevents violations, is not applied, or does not apply to anything here.
- `questions` and `shift_right`: choices that neither the agreed scope nor a policy settled. `questions` were asked during the work; `shift_right` were raised only in HumanReview. If the same choice comes up again, it is a candidate for a policy.

**Not in the records:** what a finding or thread said, where it was, whether a finding was fixed or withdrawn, and what nobody noticed. A change that no human reviewed cannot have any `missed`, so read `missed` against `changes_seen_by_human`. Ask the human what the threads were about before proposing policy text.

## 2. Where work waits

Time in each state:

```sh
aoni telemetry | jq -sc '
  def t: .[:19] + "Z" | fromdate;
  def median: sort | .[(length - 1) / 2 | floor];
  def r: if . == null then null else . * 100 | round / 100 end;
  [map(select(.type == "state-entry")) | group_by(.change.id)[]
   | reduce .[] as $e ([]; if .[-1].state == $e.state then . else . + [$e] end)
   | . as $s | range(length) as $i | $s[$i] as $in | $s[$i + 1] as $out
   | {state: $in.state, change: $in.change.id,
      hours: (if $out then (($out | ."entered-at" // ."seen-at" | t) - ($in | ."entered-at" // ."seen-at" | t)) / 3600 else null end),
      exact: ($in."entered-at" != null and $out."entered-at" != null)}]
  | group_by(.state)[] | map(select(.hours != null)) as $left
  | {state: .[0].state, entries: length, changes: (map(.change) | unique | length),
     hours: ($left | map(.hours) | add | r), median_hours: ($left | map(.hours) | median | r),
     inexact: ($left | map(select(.exact | not)) | length), last: (length - ($left | length))}'
```

What changes waited for in PR:

```sh
aoni telemetry | jq -sc '
  def t: .[:19] + "Z" | fromdate;
  def median: sort | .[(length - 1) / 2 | floor];
  def r: . * 100 | round / 100;
  (map(select(.type == "workflow-run")) | unique_by([.run, ."started-at"]) | group_by([.workflow, .event])[]
   | {workflow: .[0].workflow, event: .[0].event, attempts: length, changes: (map(.change.id) | unique | length),
      failed: (map(select(.conclusion | IN("success", "neutral", "skipped") | not)) | length),
      median_minutes: (map((."updated-at" | t) - (."started-at" | t)) | median / 60 | r)}),
  (map(select(.type == "change-merge")) | sort_by(.reviewers == null) | unique_by(."pull-request") | map(select(."reviewed-at"))
   | select(. != [])
   | {reviewers_on_github: (map(.reviewers) | add), changes: length,
      median_hours_from_opened_to_approved: (map((."reviewed-at" | t) - (."opened-at" | t)) | median / 3600 | r)})'
```

- `hours` totals every stay that ended. `last` counts changes whose latest record is this state. Their time in that stay is not in `hours`, and they may have left the state since. When `last` is not 0 for any state other than `Merged` or `Abandoned`, report how many changes are missing from the time.
- Asking and Stuck wait for a human. In Scoping and HumanReview, both the human and the agent act, and the hours do not separate their time. Editing and AgentReview are the agent's time. PR waits for CI and the requested reviewers.
- `entries` above `changes`: changes returned to the state. For Editing, these are returns from Asking and Stuck, plus send-backs from AgentReview, HumanReview, and PR. For Stuck, a budget was exceeded again.
- `inexact` counts stays whose start or end aoni detected later. Part of their time may belong to the previous or next state. Report this count alongside the hours.
- `failed` in a workflow: the `task` checks let the change through, but CI did not. A cancelled run counts as failed.

**Not in the records:** whether anyone was working during that time. Hours run through nights, weekends, and time when a machine is switched off, so they measure elapsed time, not effort. The records also do not show why a human took as long as they did, or which job in a workflow failed.

## 3. Where tokens go

```sh
aoni telemetry | jq -sc '
  map(select(.type == "token-usage")) | group_by([.state, ."used-by", .model])[]
  | {state: (.[0].state // "not known"), used_by: .[0]."used-by", model: .[0].model, changes: (map(.change.id) | unique | length),
     input: (map(.tokens.input) | add), cache_creation: (map(.tokens."cache-creation") | add),
     cache_read: (map(.tokens."cache-read") | add), output: (map(.tokens.output) | add)}'
```

- Keep the four token counts separate. Each has its own price, and prices vary by model. The records store no prices; ask the human for them when the question is about money.
- `subagent` in AgentReview is the closest measure of review cost. It also includes any other subagent running during AgentReview.
- `not known`: aoni could not determine the state. Report its share before discussing the other states.

To compare tokens with change size, print one row per merged change. Section 5 also uses these rows; here `<file>` is `aoni`:

```sh
aoni telemetry | jq -sc --arg file '<file>' '
  def t: .[:19] + "Z" | fromdate;
  def of($type): map(select(.type == $type));
  def told(f): if . == [] then null else f end;
  def missed: of("thread-entry") | group_by([.review, .thread])
    | map(select(any(.kind == "resolution")) | map(select(.severity)) | last | select(.severity == "must"));
  ($file | ltrimstr("policies/")) as $policy
  | [group_by(.change.id)[]
   | (of("change-merge") | sort_by(.reviewers == null) | .[0] | select(.)) as $merge
   | of("state-entry") as $s
   | ($s[0] | if .state == "Scoping" then ."entered-at" else null end) as $began
   | {pull_request: $merge."pull-request", branch: $merge.change.branch,
      version: (of("process-version") | map(getpath($file / "/") // "none") | unique
                | if length > 1 then "several" else .[0] // "not known" end),
      began: $began, merged: $merge."seen-at",
      hours: (if $began then (($merge."seen-at" | t) - ($began | t)) / 36 | round / 100 else null end),
      lines: ($merge."changed-lines" | .added + .deleted),
      check_minutes: (of("check-run") | told(map(."duration-ms") | add / 600 | round / 100)),
      reviews: (of("agent-review") | told(length)),
      musts: (of("agent-review") | told(map(.findings[] | select(.severity == "must" and .repeats == null)) | length)),
      missed: (if any($s[]; .state == "HumanReview")
               then missed | length else null end),
      policy_musts: (of("agent-review") | map(select(any(.policies // [] | .[]; . == $policy)))
                     | told(map(.findings[] | select(.severity == "must" and .repeats == null and .policy == $policy)) | length)),
      policy_missed: (if any(of("agent-review")[].policies // [] | .[]; . == $policy) and any($s[]; .state == "HumanReview")
                      then missed | map(select(.policy == $policy)) | length else null end),
      sent_back: ($s | told([range(1; length) as $i | select(.[$i].state == "Editing" and (.[$i - 1].state | IN("AgentReview", "HumanReview", "PR")))] | length))}
     + (of("token-usage") | map(.tokens | to_entries[]) | group_by(.key) | map({key: .[0].key, value: (map(.value) | add)}) | from_entries)]
  | sort_by(.merged)[]'
```

- `lines` is added plus deleted lines, including generated files and lines brought in from the base branch. `musts` and `missed` count this change's `must` findings and missed threads (section 1). `merged` is when aoni found the change merged. `sent_back` is how many times AgentReview, HumanReview, or PR returned the change to Editing.
- See whether the changes with the most tokens also have the most `lines`, or the most `reviews` and `sent_back`. The first points to task slicing; the second points to what reviews keep finding (section 1).

**Not in the records:** what tokens were spent on within a state, and tokens used in a session after its last stop. Each stop records all tokens the session used since the previous stop, even on another branch, so one change can include tokens from another. Rely on sums across many changes rather than a single row.

## 4. Which checks earn their cost

```sh
aoni telemetry | jq -sc '
  def median: sort | .[(length - 1) / 2 | floor];
  map(select(.type == "check-run")) | group_by([.check, .transition])[]
  | {check: .[0].check, transition: .[0].transition, runs: length, changes: (map(.change.id) | unique | length),
     minutes: (map(."duration-ms") | add / 600 | round / 100), median_seconds: (map(."duration-ms") | median / 10 | round / 100),
     outcomes: (group_by(.outcome) | map(.[0].outcome + {runs: length, changes: (map(.change.id) | unique | length)}))}'
```

- **What an `exit` means is defined in the rules, not the records.** In `.shampoo/rules/`, find the rules whose `check` matches this one and read `judge.exit`: `task-failure` sent work back, `applies` and `not-applies` decided whether a rule applies to the change, `budget` charged the budget of the rule and let the work go on, and `workflow-failure` means the check misbehaved. When the judge has a `command`, that command's exit decides the outcome and is not recorded, so the runs show cost but not catches. A check not named by any rule passes on 0 and sends work back on 1.
- Cost is `minutes`, and catches are the outcome that sends work back. Count catches by `changes`, because re-running a check before a fix fails again on the same violation.
- A check with no catches: the records do not show whether there was nothing to catch, whether the agent avoided violations because the check exists, or whether the check cannot catch what it should. Before proposing anything for it, try it on a violation.
- Many `workflow-failure` outcomes or a `signal`: the check itself needs repair.
- What checks let through appears in `failed` for workflows (section 2) and in `missed` (section 1).

**Not in the records:** checks skipped because a prerequisite check failed, what checks cost in CI, what a check reported, and what a violation would have cost had it gone further.

## 5. Whether a change to the process helped

Find which process files changed and when:

```sh
aoni telemetry | jq -sc '
  map(select(.type == "process-version")) as $v
  | ([$v[] | {aoni, settings, rules, checks, policies} | paths(strings)] | unique[]) as $p
  | [$v[] | {version: (getpath($p) // "none"), change: .change.id, at: ."seen-at"}] | group_by(.version)
  | select(length > 1) | sort_by(.[0].at)[]
  | {file: ($p | join("/")), version: .[0].version, changes: (map(.change) | unique | length), first: .[0].at, last: .[-1].at}'
```

- `version` is a digest of the content of the file. For `aoni` it is the version `aoni version` prints, which is `dev` for every build that is no release.
- `none` means that the file did not exist, or that aoni could not read it.
- No output means every change used the same files of `.shampoo/` and the same version of aoni, leaving nothing to compare. Scripts, CI workflows, and skills are not recorded: for these, see the last item below.
- A version seen by only one change is usually a draft from the change that edited the file.

Then run the per-change query from section 3 for the `file` in question (such as `policies/dead-code`, `rules/lint`, `checks/lint`, `settings`, or `aoni`) and pipe its output into this query:

```sh
jq -sc '
  def median: sort | .[(length - 1) / 2 | floor];
  group_by(.version)[]
  | {version: .[0].version, merged_changes: length, first_merged: (map(.merged) | min), last_merged: (map(.merged) | max)}
    + (map(del(.pull_request) | to_entries[] | select(.value | type == "number")) | group_by(.key)
       | map({key: .[0].key, value: {total: (map(.value) | add * 100 | round / 100), median: (map(.value) | median), changes: length}}) | from_entries)'
```

- Compare the version before with the version after. Exclude `several`: those changes ran under both, including the change that edited the file.
- Compare `lines` first. If changes under one version are larger, other numbers differ for that reason too; say so.
- For a policy, `policy_musts` and `policy_missed` count the `must` findings and the missed threads of that policy alone, over the changes with a review that was given it. A version without these numbers has no such change, as before the policy existed.
- Look at the number the process change was meant to move, then at the others. Fewer `musts` with more `missed` is not the same as fewer `musts` alone.
- If another file changed over the same days (shown by the first query in this section), the records cannot show which of the two made the difference. Name both.
- These rows include merged changes only. Under the newer version, changes still in progress are missing, and changes that take longer merge last.
- For a process change outside these files (a script run by a check, a CI workflow, a skill, or agent instructions), ask the human for the UTC date it took effect, formatted as `2026-12-30`. Put this before `group_by(.version)[]` in the query above: `map(select(.began) | .version = (if .began >= "<day>" then "after" else "before" end)) |`. A change that began before that date counts as before, even if it continued after it.

**Not in the records:** what changed in a file, whether it matters (even a space creates a new version), who changed it and why (`git log -- .shampoo` shows this), and whether differences come from the process change or from different work. Say "after", not "because of".

## End in a proposal

Reply to the human in this order: the answer in one sentence, the numbers with their counts, what the records leave open, and one proposal (or none when the records do not support one). A proposal is one of:

- **A policy**, added or clarified: follow "Writing a policy" in the `aoni-start` skill.
- **A rule or check**, added when a command can decide it, or repaired, made faster, or moved between `edit` and `task`.
- **Task slicing**: what the human could agree on differently in Scoping.
- **Asking again later**, when there are too few records: state which number to look at and what must happen first.

Do not propose loosening a review, such as unmarking a policy or lowering `human_review`. Report the numbers and leave that decision to the human.

State which number the proposal should move, so section 5 can check it later. Change nothing yourself. Once the human agrees, take it through the loop on its own branch like any other change, using the `aoni-start` skill.
