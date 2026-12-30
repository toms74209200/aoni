Feature: Handing out the telemetry of the repository
  Telemetry is the records of what aoni measured, kept for analysis, and
  aoni telemetry hands them out (#777). The first kind of record is the
  run of a check: what the checks cost and what they found is seen only
  when every run is kept, not the totals a change ends with
  (measure.feature). aoni does not judge the numbers: it draws no
  limit on them and gives no summary, and whoever analyses them reads the
  records.

  The state of a change is never determined from telemetry. The records
  aoni guard keeps in the ledger, the failed runs, the timed runs and the
  judgments of the rules among them, and what is determined from them stay
  as guard.feature states them, and no telemetry record stands in for one.

  aoni telemetry prints every record of the repository on stdout, one JSON
  object a line, and exits 0: those made here and, where the project shares
  its telemetry, those received from other clones (telemetry-share.feature).
  The records belong to the repository, not to a change or a working tree,
  so it prints the same ones on any branch, on the default branch and on a
  detached HEAD, in any state and in every worktree. They come oldest first,
  by when what they state happened, and those of the same time in the order
  they were recorded. How those of several clones come then is in
  telemetry-share.feature. With no record it prints nothing and exits 0:
  nothing measured is no failure. When the records cannot be read it exits
  2 with nothing on stdout and the reason on stderr, as any failure of aoni
  itself (docs/requirements.md). It takes no argument, changes nothing, and
  reaches no network.

  A record states something that has happened, so it never changes, and it
  has an "id" of its own, so that the same record received twice counts
  once. The "id" is a string made at random, which no other record has,
  whichever machine made it; it says nothing else, and a reader only
  compares it. "type" names the kind of the record, so that a reader takes
  the kinds it knows once there are others. A record of a run of a check
  is:
  - "id": the id of the record
  - "type": "check-run"
  - "change": the change the check ran for, as {"branch", "id"}
  - "started-at": when the check started, by the clock of the machine, in
    UTC, as RFC 3339 writes it, always to the millisecond, such as
    "2026-12-29T01:02:03.456Z"
  - "check": the name of the check, its file in .shampoo/checks/ without
    ".toml"
  - "transition": "edit" for a run by aoni guard edit and "task" for one
    by aoni guard task, as the rules name them
  - "outcome": how the command of the check ended
  - "duration-ms": how long the check took, in whole milliseconds

  The "id" of a change is the "id" of the first record that was made of it
  here, of whichever kind. It tells apart the changes that took the same
  branch name one after another, stays the same for every record of the
  change, and tells nothing of who made it. It is not the name of the
  change in the refs of aoni, which comes from the creation of its branch
  and so from the name and the address of whoever created it. Another
  clone gives the change another "id". The "branch" is what another clone
  and GitHub know the change by, and the time of a record tells which
  change of that name it was, so the records about a change can be put
  together wherever each was made.

  The "outcome" is what the check did, whichever rules judge it: {"exit"}
  with the exit code of the shell that ran its command, or {"signal"} with
  the number of the signal that killed that shell, which then has no exit
  code. aoni gives no word such as passed or failed, since the same exit
  means different things to different rules: 1 sends the work back under
  one, and says that another does not apply. A command the shell cannot
  find or run ends the shell with a code of its own, such as 127, and that
  is the outcome: the shell ran. A run judged by several rules is one run
  and one record.

  Every run of a check by aoni guard edit and aoni guard task is a record,
  whether the check passed or not, whatever the run of the guard comes to
  after it, a failure of aoni itself included, and also when aoni hook
  edit and aoni hook task run the guard (hook.feature). A check that did
  not run leaves none: one skipped because a check it needs failed, one
  left after a stop, one whose rules do not guard the transition, and an
  edit answered with the report of a tree already judged. Nor does a check
  whose shell cannot be started, which stays aoni's own failure as today.
  The command of a judge is no check, and the cost check is run by aoni
  next (measure.feature), so neither leaves a record.

  A failure to record is told on stderr and changes nothing else: neither
  the exit code of the guard, nor the state of the change, nor what the
  guard records in the ledger. The work is not wrong because aoni could
  not measure it. A hook has in its "report" what aoni guard prints on
  stderr (hook.feature), so the failure is there, and in a "reason" or a
  "systemMessage" that is the report. The "code" of its answer, and
  whether it has a "decision" or a "systemMessage", stay as they would be
  without the failure.

  The second kind of record is a change entering a state: where work
  waits, and how often it is sent back, is read from the states a change
  went through and when (#781). A record of it is:
  - "id" and "change": as in a record of a run of a check
  - "type": "state-entry"
  - "state": the state, as aoni next names it under "state"
  - "seen-at": when the command that recorded it found the change in the
    state, or moved it there
  - "entered-at": when the change entered the state, left out when aoni
    does not know it
  Both times are by the clock of the machine and written as "started-at"
  is. Among the records of every kind, one of a state comes by its
  "seen-at".

  aoni finds the state of a change when a command runs and keeps it
  nowhere, so a state the change enters between two commands is seen only
  by the second, hours later when nobody runs one. "seen-at" is therefore
  not when the change entered the state, but the latest it can have done
  so. aoni knows when it did in two cases:
  - A command moved the change there itself, as aoni agree moves it to
    Editing, aoni review sends it back there, and aoni next that merges
    its pull request moves it to Merged. "entered-at" is when the command
    moved it, not when the command started, and "seen-at" is the same.
  - The change is in Scoping and has not left it since it started.
    "entered-at" is the creation of its branch, from which "lead-time"
    runs too (measure.feature), to the second, as git keeps it.
  In every other case the record has no "entered-at": a commit on the
  branch voided the approval, the checks failed on GitHub, a reviewer
  requested changes there, somebody merged the pull request there, or the
  command that moved the change could not record it. aoni gives no time
  near the entry in its place: a commit may come after the failed check
  that had already sent the change back, and the times of GitHub are by
  another clock.

  A command records the state it finds the change in, unless the last
  record of that change names the same state, and then each state it moves
  the change to. So a command that finds the state as it was leaves no
  record, and a change sent back to a state it was in before enters it
  again, with a record of its own. The first record of a change is of the
  state the first command found it in: Scoping, or a later state when the
  change was under way before its states were recorded. aoni does not
  make up the states before that one.

  The commands that record are those that act on the state of the change:
  aoni next, at each check of a wait too, agree, ask, answer, guard edit,
  guard task, review with each of its options, and approve, and aoni hook
  edit and aoni hook task, which run the guard. Each does so whatever it
  exits with, also when it refuses because of the state it found. aoni
  policies, telemetry, init, version and help do not look at the change
  and record none, nor does any command where there is no change, as on
  the default branch, or where the state cannot be told.

  A command records only a state it can tell. Of an approved change, only
  aoni next reads the checks, the conflicts and the reviews of the pull
  request, and so tells PR from the Editing they send it back to. Another
  command that finds the change approved records nothing, or Merged when
  it finds the pull request merged. The approval itself, by aoni approve
  or by the rules in aoni review, moves the change to PR and is recorded
  as PR. No command reads GitHub for the sake of a record.

  The time a change spent in each state is worked out from the records
  alone. As far as they tell, a change is in the state of a record until
  it enters that of its next record. When it did is the "entered-at" of
  that one or, without it, some time after the "seen-at" of the record
  before and no later than its own "seen-at". A state entered and left
  between two commands, or before a command could record it, is in no
  record, so the records of a state are the fewest times the change
  entered it. The last record of a change does not tell that the change is
  still in that state.

  The commands that record the states of the changes of a repository run
  one after another, in whichever worktree they are started, so when
  several started at the same time find a new state, one records it and
  the others find it recorded. Where they cannot wait for each other, as a
  machine and a container that share the repository may not, several may
  record it, and aoni telemetry prints it once, as the first of them
  recorded it. When one of them moved the change to that state and another
  saw it there first, the move stays a record of its own, as aoni cannot
  tell whether the change had left the state unseen in between. Another
  clone makes a record of its own of a state it finds the same change in.
  So for a reader, two in a row of a change that name the same state are
  one entry.

  aoni reads the records of the states of a change to tell whether the
  state it found is a new one and which of them tokens were used in, as
  below, and for nothing else. The state itself never comes from there:
  with the records lost, broken or wrong, every command on a change finds
  the same state and does the same. The measures of a merged change,
  "lead-time" and "stuck" among them, stay as measure.feature states them,
  from the ledger and git.

  A failure to record a state, or to read those recorded, is told on
  stderr and changes nothing else, as with a run of a check: neither the
  exit code of the command, nor what it prints on stdout, nor the state of
  the change, nor the ledger. The "report" of a hook has it, as above. The
  next command that can record and finds the change still in that state
  records it, with no "entered-at" unless it is the Scoping the change has
  not left since it started.

  The third kind of record is the tokens a change used: where they go is
  read from the state they were used in, the model, and whether the agent
  of the session or a subagent of it used them (#785). A record of them
  is:
  - "id" and "change": as in a record of a run of a check
  - "type": "token-usage"
  - "seen-at": when the stop that recorded the tokens read them, by the
    clock of the machine and written as "started-at" is. Among the records
    of every kind, one of tokens comes by it
  - "state": the state the change was in when the tokens were used, named
    as in a record of a state, left out when aoni does not know it
  - "model": the model, as the transcript names it, left out when it names
    none
  - "used-by": "agent" for tokens in the transcript of the session and
    "subagent" for those in the transcript of a subagent
  - "tokens": how many, under the names the measures of a merged change
    give them (token-usage.feature): {"input", "cache-creation",
    "cache-read", "output"}
  - "parts": how many of those tokens are of a kind the transcript tells
    apart within one of the four: "cache-creation-5m" and
    "cache-creation-1h", the cache creation by how long the cache is kept,
    and "thinking", the output that is the thinking of the model. They are
    counted in "tokens" already. One the transcript does not tell for
    every message of the record is left out, and so is "parts" with none

  aoni hook task records at a stop, in the telemetry too, the tokens it
  records in the ledger of the change (token-usage.feature): the same
  tokens for the same change, whatever the guard comes to after it.
  Those of one state, one model and one "used-by" are one record, so a
  stop leaves a record for each of these it read tokens of. A message
  that used none leaves none, such as those Claude Code writes itself
  under the model "<synthetic>". The records of a change therefore add
  up to what its stops recorded in the ledger, and a token a stop has
  read is in no record of a later one, however often the transcript is
  read. What the ledger counts again, such as a message written again
  after a stop, or a transcript that a stop in another working tree had
  read, is in the records again too. The "tokens" of a merged change
  stay as token-usage.feature states them, from the ledger, and hold
  what the stops until its merge recorded.

  A stop sees the tokens only after they were used, and the change may
  have entered several states since the stop before. The "state" is
  therefore not the one the stop finds, but the one the change was in when
  the message was written: Claude Code writes that time on the line of the
  message, by the clock of the machine, and the records of the states tell
  the state at that time. A message on several lines is of the time and
  the model of the last of them, as its tokens are. The change was in the
  state of a record from its "entered-at" or, without it, its "seen-at",
  until the "entered-at" of its next state, or until the stop when that is
  the last record and the stop finds the change in that state. In every
  other case the record of the tokens has no "state":
  - The message was written before the first of these times: before the
    branch was created, or before a command saw the change.
  - It was written after the "seen-at" of a record and before that of the
    next, which has no "entered-at": the change left the one state for the
    other at some time between the two.
  - It was written after the last record, and the stop cannot tell the
    state, such as PR from the Editing that the checks on GitHub send an
    approved change back to.
  - Its line tells no time.
  A state the change entered and left between two commands is in no
  record. Tokens used in it are told as those of the state before it when
  the change came back to that one, and tell no state when the next record
  has no "entered-at".

  The "change" is that of the branch the stop is on, as in the ledger, and
  it can be wrong for some of the tokens. A stop counts for its change all
  that the session and its subagents used since the stop before it in the
  same working tree, on another branch, in another working tree or where
  no change was as well, and a record does not tell those from the rest.
  What was used before the branch was created has no "state", but so has
  what else is listed above. What a stop reads where no change is, is in
  no record, and what was used after the last stop on a branch is counted
  by the next stop, for the change of its branch.

  A record of tokens has no text of a transcript, and neither the type nor
  the name nor the description of a subagent: a project names its types,
  and whoever starts a subagent writes the rest. So the records do not
  tell a reviewer from another subagent, nor how many subagents used the
  tokens. Nearest to the cost of the reviews is what subagents used in
  AgentReview, and any other subagent at work then is in it.

  A stop that fails to read a transcript or to record its tokens in the
  ledger (token-usage.feature) leaves no record of them. A failure to
  record them in the telemetry, or to read the records of the states for
  it, is told in the "report" of the hook and changes nothing else, as
  above: neither its answer, nor the state of the change, nor the ledger.
  No later stop reads those tokens again, so they are in no record, and
  the records of the change add up to less than its ledger, as do those of
  a change under way before its tokens were recorded here.

  Three more kinds of record are what AgentReview found and what became of
  it: which policies bring findings, which findings are accepted, declined,
  disputed or kept, and how many reviews find nothing (#791). A review is
  one record with all its findings, so one that found nothing is a record
  too. What becomes of a finding is known only later, so its settlement and
  its dispute are records of their own. A record of a review is:
  - "id" and "change": as in a record of a run of a check
  - "type": "agent-review"
  - "recorded-at": when aoni review recorded the review in the ledger, by
    the clock of the machine and written as "started-at" is
  - "review": the number of the review in the change, counted from 0, as in
    its ref, whose name ends in "/reviews/<review>" (review.feature)
  - "policies": the ids of the policies marked for review, those whose
    findings aoni review accepts, as it reads them when it records the
    review and in the order aoni next gives them, [] when there are none.
    Left out when aoni cannot read them
  - "findings": the findings in the order of the review, [] when it found
    none. Each has:
    - "id": the id aoni next gives it, its position counted from 1
    - "severity": "must", "task", "imo" or "nit"
    - "policy": the policy a must finding names, its file in
      .shampoo/policies/ without ".toml". A finding of another severity
      names none and has no "policy"
    - "repeats": the "id" of the must finding of the review before that
      this one finds left unfixed, left out when it names none
    - "kept": true for a must finding kept after a dispute, as aoni next
      gives it, left out for any other

  A record of a settlement, by aoni review --resolve, is:
  - "id", "change" and "recorded-at": as in a record of a review
  - "type": "finding-settlement"
  - "review" and "finding": the number of the review, and the "id" of the
    finding in it
  - "resolution": "accepted" or "declined"
  A record of a dispute, by aoni review --dispute, is the same without
  "resolution", and its "type" is "finding-dispute". A change gives the
  number of a review once, so "change", "review" and "finding" name one
  finding wherever the records are put together.

  Among the records of every kind, one of these comes by its
  "recorded-at". A command that also records states, as above, leaves the
  record of the state it found, then that of the review or the settlement,
  and then that of the state it moved the change to. A dispute moves the
  change to no state.

  Every review, settlement and dispute that aoni review records in the
  ledger is a record, whatever aoni review comes to after it, such as a
  failure to keep the tree of the review. So is a review that takes the
  place of the latest one, whose record stays with those of its
  settlements, and so is each settlement of a finding settled again, the
  last of which stands. What aoni review refuses, or cannot record in the
  ledger, leaves no record. Neither does, in HumanReview, aoni review
  --resolve, which files the task of a thread (thread.feature) and settles
  no finding. The record aoni review --reply leaves is of another kind,
  below.

  The counts are worked out from these records alone:
  - The reviews that found nothing are those whose "findings" is [].
  - The reviews of a policy are those whose "policies" name it, whether or
    not they found something by it. A policy with reviews and no finding
    brought none in all of these reviews.
  - The findings of a severity or a policy are those without "repeats", as
    one with it is a finding of the review before, found again.
  - The findings accepted and those declined are the ones the last
    settlement of each names so. Only a task, an imo or a nit finding is
    settled, so they are counted by severity and by no policy.
  - The findings disputed are the ones the disputes name. Only a must
    finding is disputed, and only once.
  - The findings kept after a dispute are those that a finding with "kept"
    repeats, except the ones with "kept" themselves, as a finding kept is
    kept again in each review that repeats it.
  - The findings left unfixed with no dispute are those that a finding with
    "repeats" and without "kept" repeats, except the ones with "repeats"
    themselves, which are the same finding left unfixed again.

  aoni records only what it knows, and the records do not tell:
  - Why a must finding is gone from the next review. It may be fixed, it
    may be withdrawn after its dispute, or the reviewer may have found it
    again without "repeats". aoni cannot tell these apart, so there is no
    record of a finding fixed or withdrawn. Where no review came after, the
    records do not tell whether it was fixed either.
  - Whether the agent did what an accepted finding asks.
  - Why a finding was not settled. One found beside a must finding cannot
    be, and one whose review another took the place of no longer can.
  - Whether a task, an imo or a nit finding was found before, as only a
    must finding has "repeats".
  - What the reviewer made of the policies. They are read when the review
    is recorded, so one marked for review, or marked no longer, since aoni
    next gave the prompt is told as it is at the review. Their names tell
    neither the text a policy had then, nor that the reviewer held the
    change against each.

  Nothing of the text of a finding, of a dispute or of the change is in
  these records: not the evidence, the fix, the title, the cases, the
  alternative and the tradeoff of a finding, nor the reason of a dispute.
  The places of a finding, "at" and "caused_by", are left out as well, as
  they name files and commits of the change, so the records do not tell
  where a finding was. A "policy" is no text of the reviewer: aoni review
  refuses one that is not the name of a policy marked for review
  (review.feature).

  The review of a finding may be in no record, as when the change was
  under way before its reviews were recorded here. A settlement or a
  dispute of the finding is recorded all the same and names it, but no
  record tells its severity or its policy, so it is in no count by them.
  aoni does not make up the record of the review. The numbers of the
  reviews of a change skip none, so one missing below another is a review
  with no record. "repeats" and "kept" come from the ledger, and are right
  also where the review before or the dispute is in no record.

  A failure to record a review, a settlement or a dispute is told on
  stderr, which names which of them it was, and changes nothing else, as
  above: neither the exit code of aoni review, nor what it prints on
  stdout, nor the ledger, nor the state of the change. No later command
  records it. So it is when aoni cannot read the policies, as with one that
  is not TOML, for a review with no must finding, which needs none of them:
  the review is recorded without "policies", and why is told on stderr.
  With a must finding that is aoni's own failure (review.feature), and there
  is no record. aoni reads these records only to hand them out.

  The seventh kind of record is an entry of a thread of HumanReview
  (thread.feature): what a human still finds after AgentReview, by which
  policy, and how long the two talk about it (#795). A thread is as many
  records as it has entries, and what it came to is worked out from them. A
  record of an entry is:
  - "id", "change" and "recorded-at": as in a record of a review
  - "type": "thread-entry"
  - "review": the number of the review the change entered the round of
    HumanReview from, as in the record of that review. It names the round
  - "thread": the number of the thread in the round, its "id" in aoni next
  - "entry": the position of the entry in the thread, counted from 1
  - "kind": "comment" for the entry that opens the thread, "reply" for one
    of the agent, by aoni review --reply, and "answer" or "resolution" for
    any other of the human, by aoni answer
  - "severity" and "shift-right": as the entry gives them, each left out
    when it gives none
  - "policy": the policy an entry of "must" names, its file in
    .shampoo/policies/ without ".toml", when the project has it, marked for
    review or not
  - "untold-policy": why the policy an entry names is not told in "policy":
    "absent" when the project has none of that name, and "unread" when aoni
    could not read the policies of the project
  An entry that names a policy has one of "policy" and "untold-policy", and
  one that names none has neither.

  "change", "review" and "thread" name one thread, and "entry" orders its
  records, wherever they are put together. Among the records of every kind,
  one of an entry has the place that one of a review has: after the state
  the command found, and before the one it moved the change to.

  The policy a thread names is not checked (thread.feature), so it may be
  words of the human or the agent, and even one that reads as the name of a
  policy may be. aoni therefore records it only when it is the name of a
  policy of the project, as aoni reads them when it records the entry. Of
  any other the records tell only why it is left out: neither what it is,
  nor whether two threads name the same one.

  Every comment, answer, reply and resolution recorded in the ledger is a
  record. What aoni answer and aoni review --reply refuse, or cannot record
  in the ledger, leaves none. Nor does what is no entry of a thread: the
  filing of its task, an approval, an abandon, and what the human answers
  outside HumanReview.

  The counts are worked out from these records and those of the states and
  the reviews:
  - The rounds of HumanReview are the reviews the change entered it from:
    for each record of the change entering HumanReview, the last record of
    a review before it. Entries from the same review are one round.
  - The threads of a round are those the records with its "review" name. A
    round that none of them names had no thread.
  - A thread ended with its resolution, as the last "severity" given in it,
    unclassified when none was, and marked shift right when the last
    "shift-right" given is true. One with no resolution has not ended.
  - The policy of a thread that ended as "must" is that of the entry that
    gave this last "severity": the one in "policy", one the project does
    not have where "untold-policy" is "absent", and one not known where it
    is "unread". With neither key the thread named none. The "policies" of
    the review of its round tell whether a policy was marked for review
    then.
  - The corrections of the agent's classification are the answers and
    resolutions that give another "severity" or "shift-right" than the last
    one given before in the thread, where a reply gave that one. A "must"
    given again may change the policy, and is not one of them.
  - The exchanges of a thread are the replies right after an entry of the
    human, as two replies in a row answer the same one.
  - A thread waited for the agent from each entry of the human to the next
    entry, and for the human from each reply to the next entry. The waits of
    threads open at the same time overlap.

  The records do not tell:
  - When the human spoke, as aoni records the words of the human when the
    agent relays them. What the agent took to relay a comment is in no wait,
    and what it took to relay an answer or a resolution is in the wait for
    the human.
  - Who ran the command. The "kind" tells whose words it said they were.
  - Whether a thread was to be fixed, as the stance of a reply is left out.
    That the change went back to Editing is in the records of the states.
  - What the human or the agent wrote, or where in the change: the "answer"
    and "grounds" of the entries and the "at" of the thread are left out.

  An entry may be in no record, as when its thread was opened before the
  threads were recorded here, and aoni does not make it up. The numbers of
  the entries of a thread and of the threads of a round skip none, so one
  missing below another is one with no record. What a missing entry gave is
  not known, so only what was given after it tells how the thread ended, and
  a wait is known only between two entries whose numbers follow each other.
  A round none of whose entries is in a record looks like one with no
  thread, and the rounds are counted right only where the reviews and the
  states of the change are all in the records.

  A failure to record an entry is told on stderr, which names the thread,
  and changes nothing else, as above: neither the exit code of the command,
  nor what it prints on stdout, nor the ledger, nor the state of the change.
  No later command records it. When an entry names a policy and aoni cannot
  read those of the project, as with one that is not TOML, the entry is
  recorded with "untold-policy" as "unread", and why is told on stderr.
  aoni reads these records only to hand them out.

  The eighth kind of record is a run of a workflow of CI: how much of the
  wait in PR is CI, which workflows fail, and what fails there though it
  passed on the machine (#804). A run started again on GitHub keeps its
  number, and each start is an attempt of its own, so a record is of one
  attempt, once it is complete:
  - "id" and "change": as in a record of a run of a check
  - "type": "workflow-run"
  - "seen-at": when the aoni next that recorded the attempt read it, by the
    clock of the machine and written as "started-at" of a check is
  - "workflow": the name of the workflow, as aoni next gives it in its
    "failures" (next.feature)
  - "event": what started the run, in the word of GitHub, such as
    "pull_request", "push" or "workflow_dispatch"
  - "run": the number GitHub names the run by, its "databaseId", which no
    other run has
  - "conclusion": how the attempt ended, in the word of GitHub, such as
    "success", "failure" or "cancelled"
  - "created-at": when the run was first made, its "createdAt", which stays
    when the run is started again
  - "started-at": when the attempt started, its "startedAt", which GitHub
    sets anew each time the run is started again. The attempt may still
    have waited for a runner after it
  - "updated-at": when GitHub had last updated the run, its "updatedAt".
    GitHub gives no time of the end here, and the attempt ended no later
    than this
  The last three are by the clock of GitHub, to the second, and written as
  the others are.

  aoni next records the attempts from the runs it reads in PR for its
  decision (next.feature), at each check of a wait too, and asks GitHub for
  nothing more. Each complete attempt of a workflow expected is a record,
  whether or not it is of the run that counts, on any commit of the pull
  request, those before and after the branch head among them. So it is
  whatever aoni next comes to after reading the runs, such as a failure to
  read the reviews or to merge. These leave none:
  - A run whose conclusion is "action_required", as that of a commit CI
    pushed may be: it waits for approval and has not run.
  - A run of a workflow that is not expected: the change does not wait for
    it.
  - A run on a commit that is not of the pull request, as an earlier change
    of the same branch name leaves: aoni cannot tell whose it is.

  An attempt aoni has recorded leaves no further record, however often aoni
  next reads it, and aoni telemetry prints it once, as it was recorded
  first, also where a machine and a container that share the repository
  both recorded it, as above. Another clone makes a record of its own of the
  same attempt. "run" and "started-at" name one attempt wherever the records
  are put together, so those with the same two count once, as the one with
  the earliest "seen-at".

  Among the records of every kind, one of these comes by its "seen-at", and
  an aoni next leaves those of the runs it read before that of the state it
  found.

  The counts are worked out from these records and those of the states and
  the checks:
  - An attempt took the time from its "started-at" to its "updated-at", the
    wait for a runner among it.
  - The attempts that failed are those whose "conclusion" is none of
    "success", "neutral" and "skipped", as aoni next counts them.
  - How long a workflow took and how often it failed can be told by the
    "event" too. A workflow on both push and pull_request runs twice on one
    commit, as two runs of one name. Both ran and took time, so both count.
  - A run was started again at least as many times as it has records with a
    "started-at" later than its "created-at", also where the attempts before
    are in no record. This rests on the first attempt of a run starting at
    its "created-at", as in every run looked at, though GitHub does not
    promise it.
  - The CI of a change ran while at least one of its attempts did, so the
    time that several ran at once counts once. The part of it in PR is what
    falls within the times the change was in PR, as closely as the records
    of the states tell them. Those are by the clock of the machine, so the
    part is off by as much as the two clocks differ, which the records do
    not tell.
  - What failed though it passed on the machine is an attempt that failed,
    beside the last run of each check of the change at "task" before it
    started, compared across the two clocks as well. Which check does what
    a workflow does is the project's to know.

  The records do not tell:
  - An attempt aoni next never read complete. GitHub lists a run with its
    latest attempt alone, so one started again before aoni next read it is
    in no record, and nothing tells how many were. Nor is one that ended
    after the last reading, as when the pull request was merged on GitHub
    and aoni next reads its runs no more, one whose commit a force push took
    from the pull request before, or one past the 200 runs gh lists. The
    attempts recorded are therefore the fewest there were.
  - What failed in a run: neither the job nor the step.
  - Which commit it ran on, and so whether CI had pushed it. The commit and
    the URL, which holds the name of the repository, are left out, as no
    count needs them.
  - Who started a run again, or why.

  The runs of a change under way before they were recorded here are
  recorded once an aoni next reads them, as any others.

  A failure to record an attempt, or to tell whether it is recorded, is
  told on stderr, which names the workflow, and changes nothing else, as
  above: neither the exit code of aoni next, nor what it prints on stdout,
  nor the ledger, nor the state of the change. A later aoni next that reads
  the attempt records it. aoni reads these records only to tell which
  attempts it has recorded, and to hand them out.

  The ninth kind of record is the merge of a change: how large the change
  was and how it was approved, so that the tokens, the time and the findings
  the other records tell of it can be set against its size (#810). A record
  of it is:
  - "id" and "change": as in a record of a run of a check
  - "type": "change-merge"
  - "seen-at": when the aoni next that recorded the merge had merged the
    change or found it merged, by the clock of the machine and written as
    "started-at" of a check is
  - "pull-request": the number of the pull request on GitHub, its "number"
  - "changed-lines": the lines the change added and those it deleted, as
    {"added", "deleted"}, from the tree of the commit the branch was created
    from to the tree of the branch head, as "git diff --numstat" counts
    them. The two add up to the "changed-lines" of the measures
    (measure.feature)
  - "approval": how the change was approved in aoni, in the shape of the
    measures: {"by": "human"}, or {"by": "rule", "rules"} with the names of
    the rules that let it skip HumanReview. "rules" is left out when the
    ledger names none, and "approval" when it does not tell who approved
  - "opened-at": when the pull request was opened, its "createdAt"
  - "reviewers": how many reviewers aoni next waited for on the pull request
    (next.feature), each of whom had approved it when aoni next merged it, 0
    when it had none. Left out when this aoni next found the change merged,
    as it then reads no reviews
  - "reviewed-at": when the last of the approvals of these reviewers was
    given, its "submitted_at", left out when there is none
  "opened-at" and "reviewed-at" are by the clock of GitHub, to the second,
  and written as the others are.

  aoni next records the merge once it has merged the pull request or found
  it merged on GitHub, at a check of a wait too, whatever aoni next comes
  to after that, such as measures it cannot record, a cost check that
  misbehaves or refs it cannot delete. It asks GitHub for nothing more
  than it does without the record, and the size needs none of the refs it
  deletes. These leave no record:
  - A change that was abandoned.
  - A pull request merged on GitHub while its change is not approved in
    aoni, as aoni does not find that change Merged.
  - Any other command that finds the pull request merged, as aoni guard task
    may: it does not read the number.

  A merge aoni has recorded leaves no further record, however often aoni
  next finds it, and aoni telemetry prints it once, as it was recorded
  first, also where a machine and a container that share the repository
  both recorded it, as above. When one of them merged the pull request and
  another recorded it as found merged first, the merge is two records: the
  one of the merge found stays, as every record does, and only that of the
  merge made has "reviewers". Another clone where the change was approved
  too makes a record of its own of the same merge. "pull-request" names one
  merge wherever the records of a repository of GitHub are put together,
  so those with the same one count once: as the one that has "reviewers",
  which only the aoni next that merged the pull request leaves, and as the
  one with the earliest "seen-at" when none has them. The changes they
  name are then one change, known to each clone by an "id" of its own.

  A merge that could not be recorded, or that was made before merges were
  recorded here, is recorded by a later aoni next that finds the change
  Merged. Its "seen-at" is then only the latest the merge can have been, and
  it has no "reviewers". When no aoni next finds it any more, as when its
  branch is gone, it is in no record, and aoni does not make one up from the
  measures in the ledger.

  Among the records of every kind, one of these comes by its "seen-at", and
  an aoni next leaves it after that of the state Merged.

  The counts are worked out from these records and those of the same
  "change" of the other kinds:
  - The size of a change is its "added" and "deleted" together, and its
    tokens, its reviews, their findings and its runs of checks are set
    against that.
  - The time a change took is from the "entered-at" of the Scoping it
    started in to its entry of Merged, as closely as the records of the
    states tell that.
  - The changes no human approved are those approved by "rule" with 0
    "reviewers". Without "reviewers" it is not known whether somebody
    approved the change on GitHub.
  - The reviewers took the time from "opened-at" to "reviewed-at". What the
    change waited for them alone is from the last "updated-at" of its runs
    of CI to "reviewed-at", where that is later. All three are by the clock
    of GitHub.

  The records do not tell:
  - A merge no aoni next found. A change with no record of its merge may be
    under way or abandoned, or merged without a record.
  - When a pull request was merged on GitHub, and by whom. The entry of
    Merged has no "entered-at" then, and "seen-at" may be days later.
  - Which of the lines the change wrote itself. The lines of a base taken
    into the branch, by a merge or a rebase, count as its own, and so do
    those a tool generated. A branch made from one already on GitHub counts
    only what came after it was made, and a commit of the pull request after
    the branch head, as CI may push, counts in none. A binary file and a
    file only renamed count no line.
  - Which files the change touched, and what it is about: neither the title
    nor the commits, nor the names of who approved it.
  - Whether a later change reverted it or fixed it.

  A failure to record a merge, or to tell whether it is recorded, is told on
  stderr, which names the pull request by its number, and changes nothing
  else, as above: neither the exit code of aoni next, nor what it prints on
  stdout, nor the ledger, nor the state of the change. aoni reads these
  records only to tell which merges it has recorded, and to hand them out.

  The tenth kind of record is the version of the process a change is worked
  under: its rules, checks, policies and settings, and aoni itself, so that
  the changes before and after the process changed can be told apart and
  what the other records tell of them compared (#812). A record of it is:
  - "id" and "change": as in a record of a run of a check
  - "type": "process-version"
  - "seen-at": when the command that recorded the version read the files,
    by the clock of the machine and written as "started-at" of a check is
  - "aoni": the version of the aoni that ran, as aoni version prints it
    (version.feature)
  - "settings": the digest of .shampoo/settings.toml, left out when there
    is no such file
  - "rules", "checks" and "policies": the digest of each rule, check and
    policy by its name, its file in .shampoo/rules/, .shampoo/checks/ or
    .shampoo/policies/ without ".toml", as {"<name>": "<digest>"}, {} when
    there are none

  A digest tells one content of a file from another and nothing of what it
  says: the first 16 hexadecimal digits, in lower case, of the SHA-256 of
  the content, with each CR LF counted as LF. Nothing else of the file
  counts, neither its mode nor its times nor the name git gives its object.
  The files of one commit therefore have the same digests in every clone,
  on any operating system, with the line endings git writes in either, and
  whether the repository names its objects by SHA-1 or by SHA-256. Only a
  clone that reads another content makes them differ: one that runs a
  filter of git on them, or that checks out a symbolic link as a plain
  file with the path in it.

  The version is that of the files in the working tree the command runs in,
  which aoni acts on, and not that of a commit. A change to a file counts
  before it is committed, and a file git ignores or does not track counts
  as any other, as aoni reads it too. What aoni does not read of .shampoo/
  is not of the version, such as a file whose name does not end in ".toml"
  or one in a directory below these.

  Two versions are the same when "aoni", "settings", "rules", "checks" and
  "policies" are, in whatever order the files were listed. A version has no
  other name.

  The commands that record a state, as above, record the version too: at
  each check of a wait, whatever they exit with, and also where they cannot
  tell the state. Each reads the files before it records anything else but
  the tokens of a stop, and leaves a record when the last one of the change
  tells another version, or when there is none. So a change has a record of
  the version its first command found, and another each time a command
  finds that the version is no longer that of the record before: by an edit
  in the working tree, a commit, a base taken into the branch or another
  aoni. A version the change was under before is a record again, and so is
  one that another change has a record of, as each record is of one change.
  A command that finds the version as it was leaves none. Where commands
  cannot wait for each other, as above, each may record it, and two records
  in a row of a change that tell the same version are one.

  A file that aoni cannot read, such as one it has no right to, has null in
  the place of its digest, and a directory that it cannot list has null in
  the place of its names. The command that records this tells why on
  stderr, and a later one that finds it so again tells nothing. A file that
  aoni reads and cannot use, such as one that is not TOML, has a digest as
  any other.

  Among the records of every kind, one of these comes by its "seen-at", and
  a command leaves it before the others it leaves, but for those of the
  tokens a stop read, which come before it.

  What is asked of the versions is worked out from these records and those
  of the same "change" of the other kinds:
  - A run of a check, a state, a review or any other record of a change is
    of the version in the last record of these before it. The tokens of a
    stop were used before the stop, so when the next record is of another
    version, some of them may have been used under that one.
  - Two versions differ in the names that only one of them has and in those
    whose digests differ. A file given another name is one name gone and
    one new, with the same digest.
  - The changes worked under one version alone are those whose records all
    tell it. A change with several was under each from its record to the
    next.
  - The changes before and after one policy changed are told apart by the
    digest of that policy alone, whatever else differs between their
    versions, and so are those of a rule or a check.

  The records do not tell:
  - What a file says, or what changed in it. Whoever has the repository can
    work out the digests of the files of a commit, and so find a version
    that was committed. One that never was is found nowhere.
  - Whether a difference matters: a comment or a space makes another
    digest. Nor does the same digest tell that a file works alike in two
    clones, as a command on several lines may not with other line endings.
  - What a check runs. A script, a tool or a dependency that the command of
    a check or of a judge uses is outside these files, so a check whose
    script changed has the digest it had, and what it finds may differ all
    the same.
  - What else guides the work: .shampoo/tasks.md, the workflows of CI, the
    hooks of git, and the instructions, the skills and the settings of the
    agent.
  - When a version came. It was after the record of the one before, and no
    later than its own "seen-at". A version that came and went between two
    commands is in no record, and a file changed while a command runs may
    be used by it before a record tells so.
  - Whether the agent had read the policies as they were then: one it was
    given at the start of its session may have changed since.
  - Who changed the process, why, and whether it was reviewed.
  - One build of aoni from another when neither is a release, as both are
    "dev".

  The version of a change under way before versions were recorded here is
  recorded by the next command, and what it was until then is in no record.

  To record the version asks GitHub for nothing. Every command that records
  it takes longer by the time to read the files and to compare them with
  the last record, and none runs a check, a judge or git for it.

  A failure to record the version, or to read the last record, is told on
  stderr, which names the version of the process, and changes nothing else,
  as above: neither the exit code of the command, nor what it prints on
  stdout, nor the ledger, nor the state of the change. The "report" of a
  hook has it. The next command that can record leaves the record, of the
  version it then finds. aoni reads these records only to tell whether the
  version it found is another one, and to hand them out.

  The scenarios below count and number the records of each kind apart: a
  "telemetry record" is one of a run of a check, a "state-entry record"
  one of a change entering a state, a "token-usage record" one of tokens
  used, an "agent-review record" one of a review, a "finding-settlement
  record" one of a settlement, a "finding-dispute record" one of a dispute,
  a "thread-entry record" one of an entry of a thread, a "workflow-run
  record" one of an attempt of a run of a workflow, a "change-merge
  record" one of the merge of a change, and a "process-version record" one
  of the version of the process. As any command may leave a record of the
  version, a scenario that names the records in their order tells of those
  of the version only where it names one.

  Telemetry stays on the machine unless the project shares it
  (telemetry-share.feature): nothing here sends it anywhere.

  @sha:e280ae88d815
  Scenario Outline: A run of a check is one record, whichever command runs it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a rule "lint" guarding <transition> with check "lint"
    And "main.go" changed in the working tree
    And the agent has run "aoni <command>"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 telemetry record
    And the telemetry record 1 has the keys "id", "type", "change", "started-at", "check", "transition", "outcome" and "duration-ms" alone
    And the telemetry record 1 is of the type "check-run"
    And the telemetry record 1 names a change of the branch "add-greeting"
    And the telemetry record 1 is of the check "lint" at "<transition>"
    And the telemetry record 1 has the outcome {"exit": 0}

    Examples:
      | command    | transition |
      | guard edit | edit       |
      | guard task | task       |
      | hook edit  | edit       |
      | hook task  | task       |

  @sha:16dd3972332a
  Scenario: A record tells when the check started and how long it took
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" whose command is "sleep 1"
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 telemetry record
    And the telemetry record 1 started while the agent ran the guard
    And the telemetry record 1 took at least 1000 milliseconds and no longer than the guard

  @sha:985bd0059d4a
  Scenario Outline: The outcome of a run is how the command of the check ended
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" whose command is "<command>"
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 telemetry record
    And the telemetry record 1 is of the check "lint" at "task"
    And the telemetry record 1 has the outcome <outcome>

    Examples:
      | command         | outcome       |
      | exit 1          | {"exit": 1}   |
      | exit 2          | {"exit": 2}   |
      | scripts/lint.sh | {"exit": 127} |
      | kill -9 $$      | {"signal": 9} |

  @sha:d76780fa7b01
  Scenario: A run judged by several rules is one record of what the check did
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint"
    And a rule "few-todos" guarding task with check "lint" whose judge prints "one TODO" and exits 0
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 telemetry record
    And the telemetry record 1 is of the check "lint" at "task"
    And the telemetry record 1 has the outcome {"exit": 1}

  @sha:6c6e737a0093
  Scenario: The records are printed oldest first
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "test" that exits 0
    And a rule "test" guarding edit with check "test"
    And a check "lint" that exits 0
    And "main.go" changed in the working tree
    And the agent has run "aoni guard edit"
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 telemetry records
    And the telemetry record 1 is of the check "test" at "edit"
    And the telemetry record 2 is of the check "lint" at "task"
    And the telemetry records 1 and 2 have different ids
    And the telemetry records 1 and 2 name the same change

  @sha:65744688f57b
  Scenario: A record stays as it was after later runs
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And the agent has run "aoni guard task"
    And what "aoni telemetry" prints has been noted
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 telemetry records
    And stdout starts with what was noted

  @sha:1e571705f3f1
  Scenario Outline: The records are printed on any branch
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the agent has run "aoni guard task"
    And the agent has run "git switch <arguments>"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 telemetry record
    And the telemetry record 1 names a change of the branch "add-greeting"

    Examples:
      | arguments              |
      | master                 |
      | -c add-farewell master |
      | --detach               |

  @sha:afba6b4a1751
  Scenario: The records are printed in every worktree
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry" in another worktree
    Then the exit code is 0
    And stdout holds 1 telemetry record
    And the telemetry record 1 names a change of the branch "add-greeting"

  @sha:30a7fe786eff
  Scenario: The records of two changes of the same branch name name two changes
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the agent has run "aoni guard task"
    And the branch "add-greeting" has been deleted and created again from the same commit a day later
    And the scope of the change has been agreed
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 telemetry records
    And the telemetry record 1 names a change of the branch "add-greeting"
    And the telemetry record 2 names a change of the branch "add-greeting"
    And the telemetry records 1 and 2 name different changes

  @sha:63e87c794a3b
  Scenario: Every record of a change names it by the id of its first record, and not as the refs of aoni do
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the agent has run "aoni guard task"
    And the review has found no findings
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 telemetry record
    And every record on stdout names the change by the "id" of the record 1
    And stdout does not contain the name of the change in the refs of aoni on the branch "add-greeting"

  @sha:d2f9f9d398f1
  Scenario: Each change is named by the id of its own first record, as it was before the next change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And what "aoni telemetry" prints has been noted
    And the agent has run "git switch -q -c add-farewell"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout starts with what was noted
    And the states recorded are "Scoping", "Editing" and "Scoping"
    And the state-entry record 1 names its change by its own "id"
    And the state-entry record 3 names its change by its own "id"

  @sha:f1411dac9c13
  Scenario: A repository with no record prints nothing
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty

  @sha:088c3647543c
  Scenario: A guard that runs no check leaves no record of a run
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a rule "lint" guarding edit with check "lint"
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 0 telemetry records
    And stderr is empty

  @sha:354afd56c4f7
  Scenario: A skipped check leaves no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a check "test" that needs "lint" and records that it ran
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 telemetry record
    And the telemetry record 1 is of the check "lint" at "task"

  @sha:de65703bbdfe
  Scenario: An edit answered with the report of an unchanged tree leaves no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    And the agent has run "aoni guard edit"
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 telemetry record

  @sha:673dc7142cee
  Scenario: The cost check, which aoni next runs, leaves no record of a run
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" has been merged
    And a check "costly" that records that it ran, prints "too costly" and exits 1
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 0 telemetry records
    And the check "costly" has run once

  @sha:d9622ab898fd
  Scenario: A check that ran before aoni failed itself leaves its record
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.harness-repair
      max-failed-attempts = 1
      """
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint"
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 telemetry record
    And the telemetry record 1 is of the check "lint" at "task"
    And the telemetry record 1 has the outcome {"exit": 1}

  @sha:d1cec4243caa
  Scenario: Records that cannot be read are aoni's own failure
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the agent has run "aoni guard task"
    And the telemetry can no longer be read or written
    When the agent runs "aoni telemetry"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "telemetry"

  @sha:5f0cb4b63107
  Scenario Outline: A failure to record changes neither the exit code nor the state of the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "format" that exits 0
    And a rule "format" guarding edit with check "format"
    And "main.go" changed in the working tree
    And the agent has run "aoni guard edit"
    And the telemetry can no longer be read or written
    And a check "lint" that exits <code>
    And a rule "lint" guarding <transition> with check "lint"
    When the agent runs "aoni guard <transition>"
    Then the exit code is <code>
    And stdout is empty
    And stderr contains "telemetry"
    And "aoni next" reports the state "<state>"

    Examples:
      | transition | code | state       |
      | edit       | 0    | Editing     |
      | edit       | 1    | Editing     |
      | edit       | 2    | Editing     |
      | task       | 0    | AgentReview |
      | task       | 1    | Editing     |
      | task       | 2    | Editing     |

  @sha:cac78a4eecf7
  Scenario: A failure to record leaves the count of the failed runs as it is
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "format" that exits 0
    And a rule "format" guarding edit with check "format"
    And "main.go" changed in the working tree
    And the agent has run "aoni guard edit"
    And the telemetry can no longer be read or written
    And a check "lint" that exits 1
    And a rule "lint" guarding task with check "lint"
    And declaring done has failed 3 times
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stderr contains "telemetry"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:94670e234e77
  Scenario: A failure to record is in the report of the hook, which answers as without it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    And the agent has run "aoni guard edit"
    And the telemetry can no longer be read or written
    And "farewell.go" changed in the working tree
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON whose "report" contains "telemetry"
    And stdout is JSON without "decision"
    And stdout is JSON without "systemMessage"

  @sha:55311194aef0
  Scenario Outline: The first command on a change records the state it finds, whatever it exits with
    Given a git repository on the branch "add-greeting"
    And the agent has run "aoni <command>"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And the states recorded are "Scoping"
    And the state-entry record 1 has the keys "id", "type", "change", "state", "seen-at" and "entered-at" alone
    And the state-entry record 1 names a change of the branch "add-greeting"
    And the state-entry record 1 was seen while the agent ran the command
    And the state-entry record 1 was entered when the branch "add-greeting" was created

    Examples:
      | command                     |
      | next                        |
      | agree                       |
      | ask                         |
      | answer                      |
      | guard edit                  |
      | guard task                  |
      | hook edit                   |
      | hook task                   |
      | review                      |
      | review --resolve 1 accepted |
      | review --reply 1            |
      | review --dispute 1          |
      | approve                     |

  @sha:18e841e73704
  Scenario: Every state a change goes through is a record, one for each time it entered the state
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    And the question has been answered
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "Asking", "Editing", "AgentReview", "Editing", "AgentReview", "HumanReview", "PR" and "Merged"
    And every state-entry record after the first was entered when it was seen
    And the state-entry records 2 and 4 have different ids
    And the state-entry records 1 and 10 name the same change

  @sha:1489aace9e31
  Scenario: A state a command moves the change to is entered when the command moves it, not when it starts
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" whose command is "sleep 1"
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing" and "AgentReview"
    And the state-entry record 3 was seen while the agent ran the command
    And the state-entry record 3 was seen at least 1000 milliseconds after the agent started the command
    And the state-entry record 3 was entered when it was seen

  @sha:7580e6613491
  Scenario: Settling the last finding is recorded as the HumanReview it moves the change to
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview" and "HumanReview"
    And the state-entry record 4 was entered when it was seen

  @sha:3e5721a9155d
  Scenario: Resolving the last thread is recorded as the Editing it sends the change back to for a fix
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview" and "Editing"
    And the state-entry record 5 was entered when it was seen

  @sha:5a15458dca16
  Scenario: An edit check over its budget is recorded as the Stuck it moves the change to
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and stop = { violations = 1, runs = 1 }
    And "main.go" changed in the working tree
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing" and "Stuck"
    And the state-entry record 3 was entered when it was seen

  @sha:ddb4f9ea236a
  Scenario Outline: What the human chooses in Stuck is recorded as the state it moves the change to
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the human's choice to <choice> has been recorded
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "Stuck" and "<state>"
    And every state-entry record after the first was entered when it was seen

    Examples:
      | choice  | state     |
      | rescope | Scoping   |
      | abandon | Abandoned |

  @sha:89370b48f894
  Scenario: A change stopped by its reviews is recorded in Stuck and in the Editing the human sends it back to
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the must findings of the reviews have not converged
    And the direction of the human has been recorded
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "Editing", "AgentReview", "Stuck" and "Editing"
    And every state-entry record after the first was entered when it was seen

  @sha:aba3c85b0651
  Scenario: A change approved by the rules is recorded in PR and never in HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview" and "PR"
    And the state-entry record 4 was entered when it was seen

  @sha:a6b8ee151805
  Scenario Outline: A command that finds the state as it was leaves no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And what "aoni telemetry" prints has been noted
    And the agent has run "aoni <command>"
    And the agent has run "aoni <command>"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is what was noted

    Examples:
      | command    |
      | next       |
      | agree      |
      | guard edit |
      | hook edit  |
      | review     |
      | approve    |

  @sha:1b42bbec5c7a
  Scenario Outline: A state entered by a commit is recorded when a command sees it, with no time of entry
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And "greeting.txt" changed and committed on the branch
    And the agent has run "aoni <command>"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview", "PR" and "Editing"
    And the state-entry record 6 has the keys "id", "type", "change", "state" and "seen-at" alone
    And the state-entry record 6 was seen while the agent ran the command

    Examples:
      | command    |
      | next       |
      | guard edit |
      | hook edit  |
      | approve    |

  @sha:5cbd683de596
  Scenario: A state entered on GitHub is recorded when aoni next sees it, with no time of entry
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview", "PR" and "Editing"
    And the state-entry record 6 has the keys "id", "type", "change", "state" and "seen-at" alone
    And the state-entry record 6 was seen while the agent ran the command

  @sha:ea6a069a7476
  Scenario Outline: A pull request merged on GitHub is recorded when a command sees it, with no time of entry
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" has been merged
    And the agent has run "aoni <command>"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview", "PR" and "Merged"
    And the state-entry record 6 has the keys "id", "type", "change", "state" and "seen-at" alone
    And the state-entry record 6 was seen while the agent ran the command

    Examples:
      | command    |
      | next       |
      | guard task |

  @sha:b90971eb7331
  Scenario Outline: A command that cannot tell PR from Editing records neither
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the agent has run "aoni next"
    And the agent has run "aoni <command>"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview", "PR" and "Editing"

    Examples:
      | command    |
      | agree      |
      | ask        |
      | answer     |
      | guard edit |
      | guard task |
      | hook edit  |
      | hook task  |
      | review     |
      | approve    |

  @sha:a806dbf59677
  Scenario: An aoni next that merges a change sent back before records the PR it found and the Merged it made
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the agent has run "aoni next"
    And the workflow "build" has concluded "success" in the run 2 on the branch head
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview", "PR", "Editing", "PR" and "Merged"
    And the state-entry record 7 tells no time of entry
    And the state-entry record 8 was entered when it was seen

  @sha:68f4d2deb31a
  Scenario: A wait records the states the change enters while it waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the agent has run "aoni next"
    And the workflow "build" is running in the run 2 on the branch head for the first 2 times gh lists it, then has concluded "failure"
    And the intervals of the wait are scaled by 0.001
    And the agent has run "aoni next --wait"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview", "PR", "Editing", "PR" and "Editing"
    And the state-entry record 7 tells no time of entry
    And the state-entry record 8 tells no time of entry

  @sha:580d86b39958
  Scenario: A change under way when its first state is recorded has no record of the states before
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the telemetry has been lost
    And the agent has run "aoni next"
    And the work of the change has been declared done
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Editing" and "AgentReview"
    And the state-entry record 1 tells no time of entry
    And the state-entry record 2 was entered when it was seen

  @sha:c498f43f32b0
  Scenario: A Scoping the change came back to is not told as entered when the branch was created
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    And the question has been answered
    And the telemetry has been lost
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping"
    And the state-entry record 1 tells no time of entry

  @sha:a420c2528c54
  Scenario: A Scoping the human sent the change back to is not told as entered when the branch was created
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the human's choice to rescope has been recorded
    And the telemetry has been lost
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping"
    And the state-entry record 1 tells no time of entry

  @sha:949234a4eab2
  Scenario: The states of each change are recorded apart
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the agent has run "git switch -c add-farewell master"
    And the agent has run "aoni next"
    And the agent has run "git switch add-greeting"
    And the agent has run "aoni next"
    And the agent has run "git switch add-farewell"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing" and "Scoping"
    And the state-entry record 2 names a change of the branch "add-greeting"
    And the state-entry record 3 names a change of the branch "add-farewell"

  @sha:ca93210a54dd
  Scenario: The states of two changes of the same branch name are recorded apart
    Given a git repository on the branch "add-greeting"
    And the agent has run "aoni next"
    And the branch "add-greeting" has been deleted and created again from the same commit a day later
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping" and "Scoping"
    And the state-entry records 1 and 2 name different changes

  @sha:06ad1ab1d3aa
  Scenario: The records of both kinds name the same change and are printed together, oldest first
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" whose command is "sleep 0.1"
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds the records "state-entry", "state-entry", "check-run" and "state-entry" in this order
    And every record on stdout names the same change

  @sha:e410b488e0b9
  Scenario: Commands run at the same time in two worktrees record each entry once
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the branch head has left the reviewed tree and come back 5 times, with "aoni next" run 4 times at the same time in each of two worktrees after each move
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 14 state-entry records
    And no two state-entry records in a row name the same state

  @sha:8cd66ddf737f
  Scenario Outline: A command that does not look at the change records no state
    Given a git repository on the branch "add-greeting"
    And the agent has run "aoni <command>"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is empty

    Examples:
      | command   |
      | policies  |
      | telemetry |
      | init      |
      | version   |
      | help      |

  @sha:b4f61fc35257
  Scenario: A command on the default branch records no state
    Given a clone of a repository whose default branch is "main"
    And the agent has run "aoni next"
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is empty

  @sha:fc02afeaa334
  Scenario Outline: A failure to record a state changes neither the exit code nor the state of the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the telemetry can no longer be read or written
    When the agent runs "aoni <command>"
    Then the exit code is <code>
    And stdout is empty
    And stderr contains "telemetry"
    And "aoni next" reports the state "<state>"

    Examples:
      | command    | code | state       |
      | guard edit | 0    | Editing     |
      | guard task | 0    | AgentReview |
      | approve    | 1    | Editing     |

  @sha:3fffeedaae2b
  Scenario: A failure to record a state changes nothing aoni next prints on stdout
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And what "aoni next" prints has been noted
    And the telemetry can no longer be read or written
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is what was noted
    And stderr contains "telemetry"

  @sha:99a3bf87796c
  Scenario: A failure to record a state is in the report of the hook, which sends the change on as without it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the telemetry can no longer be read or written
    When the agent runs "aoni hook task" with no input
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON whose "report" contains "telemetry"
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "reason" is "aoni guard task passed and the change is in AgentReview; run aoni next for what to do there"
    And stdout is JSON without "systemMessage"
    And "aoni next" reports the state "AgentReview"

  @sha:c8d4a7851222
  Scenario: A state that could not be recorded is recorded by a later command, with no time of entry
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the telemetry can no longer be read or written
    And the work of the change has been declared done
    And the telemetry can be read and written again
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing" and "AgentReview"
    And the state-entry record 3 tells no time of entry
    And the state-entry record 3 was seen while the agent ran the command

  @sha:83e3f389be89
  Scenario: The tokens a stop reads are a record of their state, their model and who used them
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has run "aoni hook task" with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 token-usage record
    And the token-usage record 1 has the keys "id", "type", "change", "seen-at", "state", "model", "used-by" and "tokens" alone
    And the token-usage record 1 names a change of the branch "add-greeting"
    And the token-usage record 1 was seen while the agent ran the command
    And the token-usage record of 1 input, 2 cache creation, 3 cache read and 4 output tokens has the "state" "Editing"
    And the token-usage record of 1 input, 2 cache creation, 3 cache read and 4 output tokens has the "model" "claude-opus-4-5"
    And the token-usage record of 1 input, 2 cache creation, 3 cache read and 4 output tokens has the "used-by" "agent"

  @sha:0961e80bdce3
  Scenario: Each stop records the tokens added since the stop before
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 token-usage records
    And the token-usage record 1 holds 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the token-usage record 2 holds 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the token-usage records 1 and 2 have different ids
    And the token-usage records 1 and 2 name the same change

  @sha:9c7b5fee8bb9
  Scenario: A stop that reads no new tokens leaves no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And what "aoni telemetry" prints has been noted
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And stdout is what was noted

  @sha:22f8f369526d
  Scenario: The messages of one state, one model and one user are one record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 holds 11 input, 22 cache creation, 33 cache read and 44 output tokens

  @sha:24933953ed5a
  Scenario: The tokens of each model are a record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the transcript adds a message of the model "claude-haiku-4-5" using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 token-usage records
    And the token-usage record of 1 input, 2 cache creation, 3 cache read and 4 output tokens has the "model" "claude-opus-4-5"
    And the token-usage record of 10 input, 20 cache creation, 30 cache read and 40 output tokens has the "model" "claude-haiku-4-5"

  @sha:af23092b10b1
  Scenario: The tokens of the subagents are a record apart from those of the agent
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And a subagent transcript with a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And another subagent transcript with a message using 100 input, 200 cache creation, 300 cache read and 400 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 token-usage records
    And the token-usage record of 1 input, 2 cache creation, 3 cache read and 4 output tokens has the "used-by" "agent"
    And the token-usage record of 110 input, 220 cache creation, 330 cache read and 440 output tokens has the "used-by" "subagent"

  @sha:e99687377164
  Scenario: Tokens are of the state they were used in, not of the one the stop finds
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And a subagent transcript with a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the review has found no findings
    And the transcript adds a message using 100 input, 200 cache creation, 300 cache read and 400 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 3 token-usage records
    And the token-usage record of 1 input, 2 cache creation, 3 cache read and 4 output tokens has the "state" "AgentReview"
    And the token-usage record of 10 input, 20 cache creation, 30 cache read and 40 output tokens has the "state" "AgentReview"
    And the token-usage record of 100 input, 200 cache creation, 300 cache read and 400 output tokens has the "state" "HumanReview"

  @sha:896363f2b5d7
  Scenario: Tokens used before the first command on the change are of the Scoping it started in
    Given a git repository on the branch "add-greeting"
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the scope of the change has been agreed
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 holds 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the token-usage record 1 has the "state" "Scoping"

  @sha:29da721859a1
  Scenario: A message written on several lines is of the state it was in at the last of them
    Given a git repository on the branch "add-greeting"
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the scope of the change has been agreed
    And the transcript writes the message again using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 holds 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the token-usage record 1 has the "state" "Editing"

  @sha:b3f91f3a1116
  Scenario: Tokens used before the branch was created tell no state
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message written before the branch "add-greeting" was created using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 has the keys "id", "type", "change", "seen-at", "model", "used-by" and "tokens" alone
    And the token-usage record 1 holds 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the token-usage record 1 names a change of the branch "add-greeting"

  @sha:780f565de8b2
  Scenario: Tokens used around a commit that voids the approval tell no state
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And "greeting.txt" changed and committed on the branch
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 holds 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the token-usage record 1 has no "state"

  @sha:80dc3e9bb161
  Scenario: Tokens used where a stop cannot tell PR from Editing tell no state
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 holds 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the token-usage record 1 has no "state"

  @sha:87ab99a577aa
  Scenario: Tokens of a message that tells no time tell no state
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the transcript adds a message that tells no time using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 token-usage records
    And the token-usage record of 1 input, 2 cache creation, 3 cache read and 4 output tokens has the "state" "Editing"
    And the token-usage record of 10 input, 20 cache creation, 30 cache read and 40 output tokens has no "state"

  @sha:e91ddd112bd4
  Scenario Outline: Tokens of a message that names no model are recorded without one
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the transcript adds a message <naming> using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 token-usage records
    And the token-usage record of 1 input, 2 cache creation, 3 cache read and 4 output tokens has the "model" "claude-opus-4-5"
    And the token-usage record of 10 input, 20 cache creation, 30 cache read and 40 output tokens has no "model"

    Examples:
      | naming                  |
      | with no model           |
      | whose model is a number |

  @sha:aa9b8e3d3473
  Scenario: A message that used no tokens leaves no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the transcript adds a message of the model "<synthetic>" using 0 input, 0 cache creation, 0 cache read and 0 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 has the "model" "claude-opus-4-5"

  @sha:993b1ef004ba
  Scenario: A record tells the parts of the tokens that the transcript tells
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens, of which 5 cache creation for 5 minutes, 15 cache creation for an hour and 12 thinking
    And the transcript adds a message using 100 input, 200 cache creation, 300 cache read and 400 output tokens, of which 0 cache creation for 5 minutes, 200 cache creation for an hour and 150 thinking
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 token-usage records
    And the token-usage record 1 has no "parts"
    And the token-usage record 2 holds 110 input, 220 cache creation, 330 cache read and 440 output tokens
    And the token-usage record 2 has the parts {"cache-creation-5m": 5, "cache-creation-1h": 215, "thinking": 162}

  @sha:93deace454ba
  Scenario: A part that one message of a record does not tell is left out
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens, of which 1 cache creation for 5 minutes, 1 cache creation for an hour and 2 thinking
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens, of which 5 cache creation for 5 minutes and 15 cache creation for an hour
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 holds 11 input, 22 cache creation, 33 cache read and 44 output tokens
    And the token-usage record 1 has the parts {"cache-creation-5m": 6, "cache-creation-1h": 16}

  @sha:edd8331cf3be
  Scenario: The records of a change add up to the tokens of its stops in the ledger
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the transcript writes the message again using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And a subagent transcript with a message using 100 input, 200 cache creation, 300 cache read and 400 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 3 token-usage records
    And the token-usage records add up to 111 input, 222 cache creation, 333 cache read and 444 output tokens
    And the measures recorded for the change "add-greeting" hold 111 input, 222 cache creation, 333 cache read and 444 output tokens

  @sha:e9be206638a5
  Scenario Outline: Tokens a stop reads where no change is are in no record
    Given <place>
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has run "aoni hook task" with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is empty

    Examples:
      | place                                                  |
      | a clone of a repository whose default branch is "main" |
      | a git repository on a detached HEAD                    |

  @sha:9f1b00941371
  Scenario: The tokens are of the change of the branch the stop is on
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the agent has run "git switch -c add-farewell master"
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 token-usage records
    And the token-usage record 1 names a change of the branch "add-greeting"
    And the token-usage record 2 names a change of the branch "add-farewell"
    And the token-usage record 2 holds 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the token-usage record 2 has the "state" "Scoping"

  @sha:435cb9bc8d4e
  Scenario Outline: Tokens are recorded whatever the guard of the stop comes to
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits <code>
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has run "aoni hook task" with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 holds 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the token-usage record 1 has the "state" "Editing"

    Examples:
      | code |
      | 1    |
      | 2    |

  @sha:b0e83e614969
  Scenario: The tokens of a stop come among the other records by when the stop read them
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds the records "state-entry", "state-entry", "token-usage", "check-run" and "state-entry" in this order
    And every record on stdout names the same change

  @sha:d762f0ed3860
  Scenario: Nothing people wrote in a session is in a record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And a transcript of a subagent of the type "release-notes" described as "Write the release notes" with a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 token-usage records
    And stdout does not contain "Greet the user by name"
    And stdout does not contain "Done."
    And stdout does not contain "release-notes"
    And stdout does not contain "Write the release notes"

  @sha:6903238c2673
  Scenario: A stop that cannot read a transcript leaves its tokens to the record of the next stop
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with a subagent transcript that cannot be read
    And the subagent transcript has been removed
    And the agent has stopped with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 holds 1 input, 2 cache creation, 3 cache read and 4 output tokens

  @sha:537667136086
  Scenario: A failure to record tokens is in the report of the hook, which sends the change on as without it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the telemetry can no longer be read or written
    When the agent runs "aoni hook task" with the transcript
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON whose "report" contains "tokens"
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "reason" is "aoni guard task passed and the change is in AgentReview; run aoni next for what to do there"
    And stdout is JSON without "systemMessage"
    And "aoni next" reports the state "AgentReview"

  @sha:d652a68b7918
  Scenario: Tokens that could not be recorded stay in the ledger and in no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the telemetry can no longer be read or written
    And the agent has stopped with the transcript
    And the telemetry can be read and written again
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 token-usage record
    And the token-usage record 1 holds 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the measures recorded for the change "add-greeting" hold 11 input, 22 cache creation, 33 cache read and 44 output tokens

  @sha:0b6f5b9ee2f9
  Scenario: A review that found nothing is a record with no finding
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the agent has run "aoni review" with the input {"findings": []}
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 agent-review record
    And the agent-review record 1 has the keys "id", "type", "change", "recorded-at", "review", "policies" and "findings" alone
    And the agent-review record 1 names a change of the branch "add-greeting"
    And the agent-review record 1 was recorded while the agent ran the command
    And the agent-review record 1 is of the review 0
    And the agent-review record 1 has the findings []

  @sha:46e7fdab0e1d
  Scenario: A review is one record of the severity of each finding and the policy of a must finding, with nothing else of them
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding of the policy "tests", one of the policy "functions", a task finding, an imo finding and a nit finding
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 agent-review record
    And the agent-review record 1 has the policies ["functions", "tests"]
    And the agent-review record 1 has the findings [{"id": 1, "severity": "must", "policy": "tests"}, {"id": 2, "severity": "must", "policy": "functions"}, {"id": 3, "severity": "task"}, {"id": 4, "severity": "imo"}, {"id": 5, "severity": "nit"}]

  @sha:db40b1e6aae0
  Scenario: The record of a review names every policy marked for review, though none brought a finding
    Given a git repository on the branch "add-greeting"
    And a policy "tests" for review
    And a policy "naming" not for review
    And a policy "layout"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 agent-review record
    And the agent-review record 1 has the policies ["functions", "tests"]

  @sha:5e0e1e58b8c2
  Scenario: The policies are those marked at the review, none when the last was unmarked after the prompt
    Given a git repository on the branch "add-greeting"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the agent has run "aoni next"
    And a policy "functions" not for review
    And the review has found no findings
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 agent-review record
    And the agent-review record 1 has the policies []

  @sha:9e2037c54450
  Scenario: A review with no must finding whose policies cannot be read is recorded without them
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And a policy "functions" that is not TOML
    And the review has found no findings
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 agent-review record
    And the agent-review record 1 has the keys "id", "type", "change", "recorded-at", "review" and "findings" alone

  @sha:90f5eb5bd68b
  Scenario: Policies that cannot be read change neither the exit code of a review with no must finding nor the state of the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And a policy "functions" that is not TOML
    When the agent runs "aoni review" with the input {"findings": []}
    Then the exit code is 0
    And stdout is empty
    And stderr contains "policies"
    And "aoni next" reports the state "HumanReview"

  @sha:7f07fa7519cf
  Scenario: A review that takes the place of the latest one is a record beside it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    And the review has found no findings
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 agent-review records
    And the agent-review record 1 is of the review 0
    And the agent-review record 1 has the findings [{"id": 1, "severity": "imo"}, {"id": 2, "severity": "nit"}]
    And the agent-review record 2 is of the review 1
    And the agent-review record 2 has the findings []
    And the agent-review records 1 and 2 have different ids
    And the agent-review records 1 and 2 name the same change
    And stdout holds 1 finding-settlement record

  @sha:246311ccb233
  Scenario: A must finding left unfixed names the finding of the review before that it repeats
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding of the policy "tests", one of the policy "functions", a task finding, an imo finding and a nit finding
    And the work of the change has been declared done
    And the review has found the must finding 2 left unfixed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 agent-review records
    And the agent-review record 2 has the findings [{"id": 1, "severity": "must", "policy": "functions", "repeats": 2}]

  @sha:4b71fa9768c0
  Scenario: A must finding kept after a dispute is told from one left unfixed
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding of the policy "tests", one of the policy "functions", a task finding, an imo finding and a nit finding
    And the finding 2 has been disputed because "greet parses the name into a greeting"
    And the finding 2 has been kept by 1 review after its dispute
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 agent-review records
    And the agent-review record 2 has the findings [{"id": 1, "severity": "must", "policy": "functions", "repeats": 2, "kept": true}]

  @sha:f152ab42b6d8
  Scenario: A must finding kept after a dispute is kept in each review that repeats it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the finding 1 has been kept by 2 reviews after its dispute
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 3 agent-review records
    And the agent-review record 3 has the findings [{"id": 1, "severity": "must", "policy": "functions", "repeats": 1, "kept": true}]

  @sha:15123f503963
  Scenario: A review that moves the change to Stuck is a record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the must findings of the reviews have not converged
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 agent-review records
    And the agent-review record 2 is of the review 1

  @sha:28fd1d412c01
  Scenario: A review whose tree git could not keep is a record, as it is in the ledger
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the work of the change has been declared done
    And the review has found no findings, but git could not keep its tree
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 agent-review records
    And the agent-review record 2 is of the review 1

  @sha:6058dd631b81
  Scenario Outline: The settlement of a finding is a record that names the finding and its review
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the agent has run "aoni review --resolve 2 <resolution>"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 finding-settlement record
    And the finding-settlement record 1 has the keys "id", "type", "change", "recorded-at", "review", "finding" and "resolution" alone
    And the finding-settlement record 1 names a change of the branch "add-greeting"
    And the finding-settlement record 1 was recorded while the agent ran the command
    And the finding-settlement record 1 is of the finding 2 of the review 1
    And the finding-settlement record 1 has the resolution "<resolution>"

    Examples:
      | resolution |
      | accepted   |
      | declined   |

  @sha:ff4c8a1a706c
  Scenario: Each settlement of a finding settled again is a record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    And the finding 1 has been settled as declined
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 finding-settlement records
    And the finding-settlement record 1 is of the finding 1 of the review 0
    And the finding-settlement record 1 has the resolution "accepted"
    And the finding-settlement record 2 is of the finding 1 of the review 0
    And the finding-settlement record 2 has the resolution "declined"

  @sha:28a5b937bde8
  Scenario: The dispute of a finding is a record that names the finding and its review, without the reason
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the work of the change has been declared done
    And the review has found a must finding of the policy "tests", one of the policy "functions", a task finding, an imo finding and a nit finding
    And the agent has run "aoni review --dispute 2" with the input {"reason": "greet parses the name into a greeting"}
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 finding-dispute record
    And the finding-dispute record 1 has the keys "id", "type", "change", "recorded-at", "review" and "finding" alone
    And the finding-dispute record 1 names a change of the branch "add-greeting"
    And the finding-dispute record 1 was recorded while the agent ran the command
    And the finding-dispute record 1 is of the finding 2 of the review 1

  @sha:b3c07442d6ba
  Scenario: A must finding gone from the next review after its dispute leaves no record of why
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds the records "state-entry", "state-entry", "state-entry", "agent-review", "state-entry", "finding-dispute", "state-entry", "agent-review" and "state-entry" in this order
    And every record on stdout names the same change
    And the agent-review record 2 has the findings []

  @sha:9075156cb921
  Scenario: A review is recorded when it is in the ledger, not when aoni review starts
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And a check "dependency-updates" whose command is "sleep 1"
    And the agent has run "aoni review" with the input {"findings": []}
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 agent-review record
    And the agent-review record 1 was recorded at least 1000 milliseconds after the agent started the command

  @sha:99e834d7f0ce
  Scenario: The settlement of a finding comes after the state the command found and before the one it moved the change to
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a nit finding
    And the telemetry has been lost
    And the finding 1 has been settled as accepted
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds the records "state-entry", "finding-settlement" and "state-entry" in this order

  @sha:b87dd06b5e6c
  Scenario Outline: What aoni review refuses in AgentReview leaves no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the agent has run "aoni <command>" with the input <input>
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 agent-review record
    And stdout holds 0 finding-settlement records
    And stdout holds 0 finding-dispute records

    Examples:
      | command                     | input                                               |
      | review                      | {"findings": [{"severity": "nit"}]}                 |
      | review --resolve 3 accepted | {}                                                  |
      | review --dispute 1          | {"reason": "greet parses the name into a greeting"} |

  @sha:c0e65213cac0
  Scenario Outline: What aoni review refuses in Editing leaves no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the agent has run "aoni <command>" with the input <input>
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 agent-review record
    And stdout holds 0 finding-settlement records
    And stdout holds 1 finding-dispute record

    Examples:
      | command                     | input                                |
      | review                      | {"findings": []}                     |
      | review --resolve 2 accepted | {}                                   |
      | review --dispute 1          | {"reason": "greet is a deep module"} |

  @sha:c09c56a0e62c
  Scenario: Filing the task of a thread of HumanReview is no settlement of a finding
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as declined
    And the human's comment on a line has been recorded
    And the agent has run "aoni review --reply 1" with the input {"stance": "push-back", "grounds": "The login name is a change of its own", "severity": "task"}
    And the human's resolution of thread 1 has been recorded
    And the agent has run "aoni review --resolve 1 accepted"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 finding-settlement record
    And the finding-settlement record 1 has the resolution "declined"

  @sha:5418994ac373
  Scenario: The settlement of a finding whose review is in no record names it all the same
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the telemetry has been lost
    And the finding 2 has been settled as declined
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 0 agent-review records
    And stdout holds 1 finding-settlement record
    And the finding-settlement record 1 is of the finding 2 of the review 0

  @sha:5ebaed30dc3c
  Scenario: A must finding whose dispute is in no record is told as kept
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the telemetry has been lost
    And the finding 1 has been kept by 1 review after its dispute
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 0 finding-dispute records
    And stdout holds 1 agent-review record
    And the agent-review record 1 is of the review 1
    And the agent-review record 1 has the findings [{"id": 1, "severity": "must", "policy": "functions", "repeats": 1, "kept": true}]

  @sha:d09c759889d5
  Scenario Outline: A failure to record a review changes neither the exit code nor the state of the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the telemetry can no longer be read or written
    When the agent runs "aoni review" with the input <input>
    Then the exit code is 0
    And stdout is empty
    And stderr contains "review"
    And "aoni next" reports the state "<state>"

    Examples:
      | input                                                                    | state       |
      | {"findings": []}                                                         | HumanReview |
      | {"findings": [{"severity": "nit", "fix": "Spell greeting in the help"}]} | AgentReview |

  @sha:3c57f52c0fc3
  Scenario: A failure to record a settlement changes neither the exit code nor the settlement in the ledger
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the telemetry can no longer be read or written
    When the agent runs "aoni review --resolve 1 declined"
    Then the exit code is 0
    And stdout is empty
    And stderr contains "settlement"
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists the imo finding with id 1 settled as declined

  @sha:5befab52dd3f
  Scenario: A failure to record a dispute changes neither the exit code nor the dispute in the ledger
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the telemetry can no longer be read or written
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 0
    And stdout is empty
    And stderr contains "dispute"
    And "aoni next" reports the state "Editing"
    And "aoni next" lists the must finding with id 1 disputed because "greet parses the name into a greeting"

  @sha:74d9c6b577b7
  Scenario: A review that could not be recorded is in no record later
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the telemetry can no longer be read or written
    And the review has found a must finding
    And the telemetry can be read and written again
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 agent-review record
    And the agent-review record 1 is of the review 1

  @sha:666f05efd174
  Scenario: A comment of the human is a record that names its thread and the review of its round
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the agent has run "aoni answer" with the input {"answer": "Greet with the name given", "at": {"file": "greeting.txt", "side": "new", "start": 1, "end": 1}}
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 thread-entry record
    And the thread-entry record 1 has the keys "id", "type", "change", "recorded-at", "review", "thread", "entry" and "kind" alone
    And the thread-entry record 1 names a change of the branch "add-greeting"
    And the thread-entry record 1 was recorded while the agent ran the command
    And the thread-entry record 1 is the comment 1 of the thread 1 of the review 0

  @sha:c7044a831cbd
  Scenario: Each entry of a thread is a record of its own
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the agent has run "aoni answer" with the input {"answer": "The first argument is what I meant", "thread": 1}
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 5 thread-entry records
    And the thread-entry record 1 is the comment 1 of the thread 1 of the review 0
    And the thread-entry record 2 is the reply 2 of the thread 1 of the review 0
    And the thread-entry record 2 has the keys "id", "type", "change", "recorded-at", "review", "thread", "entry" and "kind" alone
    And the thread-entry record 3 is the answer 3 of the thread 1 of the review 0
    And the thread-entry record 4 is the reply 4 of the thread 1 of the review 0
    And the thread-entry record 5 is the resolution 5 of the thread 1 of the review 0
    And the thread-entry records 1 and 5 have different ids
    And the thread-entry records 1 and 5 name the same change

  @sha:66e06491d9b2
  Scenario: The entries of each thread are numbered apart
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the human's comment on a line has been recorded
    And the agent's reply to thread 2 that takes the stance ask has been recorded
    And the agent's reply to thread 1 that takes the stance ask has been recorded
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 4 thread-entry records
    And the thread-entry record 1 is the comment 1 of the thread 1 of the review 0
    And the thread-entry record 2 is the comment 1 of the thread 2 of the review 0
    And the thread-entry record 3 is the reply 2 of the thread 2 of the review 0
    And the thread-entry record 4 is the reply 2 of the thread 1 of the review 0

  @sha:dfb5a3eade3d
  Scenario: A round with no thread is one whose review no record of a thread names
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "Editing", "AgentReview", "HumanReview", "PR", "Editing", "AgentReview" and "HumanReview"
    And stdout holds 3 agent-review records
    And stdout holds 1 thread-entry record
    And the thread-entry record 1 is the comment 1 of the thread 1 of the review 2

  @sha:4cad43117ac5
  Scenario Outline: The record of a reply tells the classification it gives
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent has run "aoni review --reply 1" with the input <input>
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 thread-entry records
    And the thread-entry record 2 was recorded while the agent ran the command
    And the thread-entry record 2 gives the classification <classification>

    Examples:
      | input                                                                                          | classification                             |
      | {"stance": "agree", "grounds": "Greet with the first argument", "severity": "must"}            | {"severity": "must"}                       |
      | {"stance": "ask", "grounds": "Which name is meant?", "severity": "imo"}                        | {"severity": "imo"}                        |
      | {"stance": "agree", "grounds": "Greet with the first argument", "severity": "nit"}             | {"severity": "nit"}                        |
      | {"stance": "ask", "grounds": "Which name is meant?", "shift-right": true}                      | {"shift-right": true}                      |
      | {"stance": "ask", "grounds": "Which name is meant?", "severity": "task", "shift-right": false} | {"severity": "task", "shift-right": false} |

  @sha:23ef5ae53dcd
  Scenario: Each record tells the classification its entry gives, not the one the thread has
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent has run "aoni review --reply 1" with the input {"stance": "ask", "grounds": "Which name is meant?", "severity": "must", "shift-right": true}
    And the agent has run "aoni answer" with the input {"answer": "The first argument is what I meant", "thread": 1, "shift-right": false}
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the agent has run "aoni answer" with the input {"answer": "Resolved", "choice": "resolve", "thread": 1, "severity": "nit"}
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 5 thread-entry records
    And the thread-entry record 2 gives the classification {"severity": "must", "shift-right": true}
    And the thread-entry record 3 gives the classification {"shift-right": false}
    And the thread-entry record 4 gives the classification {}
    And the thread-entry record 5 gives the classification {"severity": "nit"}

  @sha:394c382cf2fc
  Scenario Outline: A policy of the project that a thread names is in the record, marked for review or not
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And a policy "tests" for review
    And a policy "naming" not for review
    And the human's comment on a line has been recorded
    And the agent has run "aoni review --reply 1" with the input {"stance": "agree", "grounds": "Greet with the first argument", "severity": "must", "policy": "<policy>"}
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 thread-entry records
    And the thread-entry record 2 gives the classification {"severity": "must", "policy": "<policy>"}

    Examples:
      | policy |
      | tests  |
      | naming |

  @sha:7f7e2ffa996b
  Scenario Outline: A policy the project does not have is told as absent, without what it is
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And a policy "tests" for review
    And the human's comment on a line has been recorded
    And the agent has run "aoni answer" with the input {"answer": "Resolved", "choice": "resolve", "thread": 1, "severity": "must", "policy": "<policy>"}
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 thread-entry records
    And the thread-entry record 2 gives the classification {"severity": "must", "untold-policy": "absent"}
    And stdout does not contain "<policy>"

    Examples:
      | policy                        |
      | greetings                     |
      | Never greet by the login name |

  @sha:2f3ca903adaf
  Scenario: An entry that names a policy when the policies cannot be read tells that they were not
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And a policy "tests" that is not TOML
    And the agent has run "aoni review --reply 1" with the input {"stance": "agree", "grounds": "Greet with the first argument", "severity": "must", "policy": "tests"}
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 thread-entry records
    And the thread-entry record 2 gives the classification {"severity": "must", "untold-policy": "unread"}

  @sha:44dc3832bbdb
  Scenario: Policies that cannot be read change neither the exit code of a reply nor the thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And a policy "tests" that is not TOML
    When the agent runs "aoni review --reply 1" with the input {"stance": "agree", "grounds": "Greet with the first argument", "severity": "must", "policy": "tests"}
    Then the exit code is 0
    And stdout is empty
    And stderr contains "policies"
    And "aoni next" lists thread 1 open, breaking the policy "tests"

  @sha:494a3b201d6a
  Scenario: An entry comes after the state the command found and before the one it moved the change to
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the telemetry has been lost
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds the records "state-entry", "thread-entry" and "state-entry" in this order
    And every record on stdout names the same change

  @sha:126bb6ff78a0
  Scenario: Nothing written in a thread is in a record, nor the place it is about
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the agent has run "aoni answer" with the input {"answer": "Greet with the name given", "at": {"file": "greeting.txt", "side": "new", "start": 1, "end": 1}}
    And the agent has run "aoni review --reply 1" with the input {"stance": "push-back", "grounds": "The scope says so"}
    And the agent has run "aoni answer" with the input {"answer": "The login name is wrong", "thread": 1}
    And the agent has run "aoni answer" with the input {"answer": "Leave it then", "choice": "resolve", "thread": 1}
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 4 thread-entry records
    And stdout does not contain "Greet with the name given"
    And stdout does not contain "greeting.txt"
    And stdout does not contain "The scope says so"
    And stdout does not contain "The login name is wrong"
    And stdout does not contain "Leave it then"

  @sha:1962a2e91237
  Scenario Outline: What is refused in a thread leaves no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent has run "aoni <command>" with the input <input>
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 thread-entry record

    Examples:
      | command          | input                                                                       |
      | answer           | {"answer": "Greet with the name given", "at": {"file": "greeting.txt"}}     |
      | answer           | {"answer": "The first argument is what I meant", "thread": 2}               |
      | answer           | {"answer": "Resolved", "choice": "resolve", "thread": 1, "policy": "tests"} |
      | review --reply 1 | {"stance": "understood", "grounds": "Greet with the first argument"}        |
      | review --reply 2 | {"stance": "agree", "grounds": "Greet with the first argument"}             |

  @sha:de0b8094d6df
  Scenario Outline: What is no entry of a thread leaves no record of one
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    And the question has been answered
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent has run "aoni review --reply 1" with the input {"stance": "push-back", "grounds": "The login name is a change of its own", "severity": "<severity>"}
    And the human's resolution of thread 1 has been recorded
    And the agent has run "aoni <command>" with the input <input>
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 3 thread-entry records
    And "aoni next" reports the state "<state>"

    Examples:
      | severity | command                     | input                                               | state       |
      | task     | review --resolve 1 accepted | {}                                                  | HumanReview |
      | nit      | approve                     | {}                                                  | PR          |
      | nit      | answer                      | {"answer": "Drop this change", "choice": "abandon"} | Abandoned   |

  @sha:b0b2ea47f186
  Scenario: An entry of a thread whose earlier entries are in no record tells its position and nothing of them
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent has run "aoni review --reply 1" with the input {"stance": "push-back", "grounds": "The scope says so", "severity": "must"}
    And the telemetry has been lost
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 thread-entry record
    And the thread-entry record 1 is the resolution 3 of the thread 1 of the review 0
    And the thread-entry record 1 gives the classification {}

  @sha:9793502a46dc
  Scenario: A failure to record a comment changes neither the exit code nor the thread it opens in the ledger
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the telemetry can no longer be read or written
    When the agent runs "aoni answer" with the input {"answer": "Greet with the name the user gave, not the login name", "at": {"file": "greeting.txt", "side": "new", "start": 1, "end": 1}}
    Then the exit code is 0
    And stdout is empty
    And stderr contains "thread 1"
    And "aoni next" lists thread 1 open with the human's comment alone

  @sha:71ce7de2036e
  Scenario: A failure to record a reply changes neither the exit code nor the thread in the ledger
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the telemetry can no longer be read or written
    When the agent runs "aoni review --reply 1" with the input {"stance": "agree", "grounds": "Read the name from the first argument and greet with it"}
    Then the exit code is 0
    And stdout is empty
    And stderr contains "thread 1"
    And "aoni next" lists thread 1 open with the human's comment and the reply that takes the stance agree

  @sha:9aaa29892b7d
  Scenario: A failure to record a resolution changes neither the exit code nor the state it moves the change to
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the telemetry can no longer be read or written
    When the agent runs "aoni answer" with the input {"answer": "Resolved", "choice": "resolve", "thread": 1}
    Then the exit code is 0
    And stdout is empty
    And stderr contains "thread 1"
    And "aoni next" reports the state "Editing"

  @sha:9b3e0858d14e
  Scenario: An entry that could not be recorded is in no record later
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the telemetry can no longer be read or written
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the telemetry can be read and written again
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 thread-entry records
    And the thread-entry record 1 is the comment 1 of the thread 1 of the review 0
    And the thread-entry record 2 is the resolution 3 of the thread 1 of the review 0

  @sha:bb33f72b300f
  Scenario: An attempt of a run of a workflow is a record of how it ended and when
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 50000000001 on the branch head
    And the run 50000000001 started at "2026-12-29T01:02:03Z" and was last updated at "2026-12-29T01:14:33Z"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 workflow-run record
    And the workflow-run record 1 has the keys "id", "type", "change", "seen-at", "workflow", "event", "run", "conclusion", "created-at", "started-at" and "updated-at" alone
    And every record on stdout names the same change
    And the workflow-run record 1 was seen while the agent ran the command
    And the workflow-run record 1 was created at "2026-12-29T01:02:03.000Z", started at "2026-12-29T01:02:03.000Z" and was last updated at "2026-12-29T01:14:33.000Z"
    And the attempts recorded are:
      | workflow | run         | conclusion |
      | build    | 50000000001 | failure    |

  @sha:a1b0cd8ba4fb
  Scenario Outline: How an attempt ended is told in the word of GitHub
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "<conclusion>" in the run 1 on the branch head
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion   |
      | build    | 1   | <conclusion> |

    Examples:
      | conclusion      |
      | success         |
      | neutral         |
      | skipped         |
      | cancelled       |
      | timed_out       |
      | startup_failure |

  @sha:279b4f5aeb59
  Scenario Outline: A run that has not run to its end leaves no record
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "test" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the workflow "test" <state> in the run 2 on the branch head
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 1   | failure    |

    Examples:
      | state                           |
      | is running                      |
      | has concluded "action_required" |

  @sha:12249e010f6c
  Scenario: An attempt read again leaves no further record
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the agent has run "aoni next"
    And what "aoni telemetry" prints has been noted
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is what was noted
    And stdout holds 1 workflow-run record

  @sha:f3a39e1f54c0
  Scenario: A wait records each run when it first reads it complete
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "test" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    And the workflow "test" is running in the run 2 on the branch head for the first 2 times gh lists it, then has concluded "success"
    And the intervals of the wait are scaled by 0.001
    And the agent has run "aoni next --wait"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 1   | success    |
      | test     | 2   | success    |
    And the run 1 was seen before the run 2

  @sha:c9b788217e27
  Scenario: Each attempt of a run started again is a record
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the agent has run "aoni next"
    And the run 1 has been started again and has concluded "success"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 1   | failure    |
      | build    | 1   | success    |
    And the workflow-run records 1 and 2 have different ids

  @sha:7d42033cd609
  Scenario: The next attempt of a run started again before aoni next read it tells when the run was created
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the run 1 started at "2026-12-29T01:02:03Z" and was last updated at "2026-12-29T01:14:33Z"
    And the run 1 has been started again and has concluded "success"
    And the run 1 started at "2026-12-29T02:10:05Z" and was last updated at "2026-12-29T02:11:45Z"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 1   | success    |
    And the workflow-run record 1 was created at "2026-12-29T01:02:03.000Z", started at "2026-12-29T02:10:05.000Z" and was last updated at "2026-12-29T02:11:45.000Z"

  @sha:3c21246767c3
  Scenario: A run that a later one of its workflow took the place of is a record too
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the commit before the branch head
    And the workflow "build" has concluded "success" in the run 2 on the branch head
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 1   | failure    |
      | build    | 2   | success    |

  @sha:12991e4b63d7
  Scenario: A run on a commit pushed after the branch head is a record
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head
    And the workflow "build" has concluded "success" in the run 1 on the last commit of the pull request
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 1   | success    |

  @sha:cca600acd83d
  Scenario: A run on a commit outside the pull request leaves no record
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on a commit outside the pull request
    And the workflow "build" has concluded "success" in the run 2 on the branch head
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 2   | success    |

  @sha:5457f7977b49
  Scenario: The runs of a workflow that a push and a pull request each started are told apart by their event
    Given a git repository on the branch "add-greeting"
    And a workflow file "build.yml" committed on the branch with
      """
      name: build
      on: [push, pull_request]
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" has concluded "success" in the run 2 on the branch head
    And the event "push" started the run 2
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | event        | run | conclusion |
      | build    | pull_request | 1   | failure    |
      | build    | push         | 2   | success    |

  @sha:c9a1c6aff189
  Scenario: A run of a workflow that is not expected leaves no record
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "deploy" on pushes committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "deploy" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" has concluded "success" in the run 2 on the branch head
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 2   | success    |

  @sha:604c0f1426e3
  Scenario: The runs come before the state aoni next found from them
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds the records "state-entry", "state-entry", "state-entry", "agent-review", "state-entry", "state-entry", "workflow-run" and "state-entry" in this order
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview", "PR" and "Editing"

  @sha:94867e705c74
  Scenario Outline: The runs are recorded whatever aoni next comes to after reading them
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    And <failure>
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 1   | success    |

    Examples:
      | failure                                    |
      | the "gh api" command fails for the reviews |
      | the "gh pr merge" command fails            |

  @sha:92481fd5404d
  Scenario: A run that ended after the last reading of a pull request merged on GitHub is in no record
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "test" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    And the workflow "test" is running in the run 2 on the branch head for the first 1 times gh lists it, then has concluded "success"
    And the agent has run "aoni next"
    And the pull request has been merged on GitHub
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 1   | success    |

  @sha:5f2dbbd475aa
  Scenario: Recording the runs asks GitHub for nothing more than the decision does
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 workflow-run record
    And aoni has asked gh for the pull requests, the runs and the reviews alone, once each

  @sha:e026ef1b2844
  Scenario: A failure to record a run changes nothing aoni next prints on stdout
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And what "aoni next" prints has been noted
    And the telemetry can no longer be read or written
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is what was noted
    And stderr contains "build"

  @sha:7406f256bbec
  Scenario: A failure to record a run changes neither the merge of the change nor its measures in the ledger
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    And the run 1 started at "2026-12-29T01:02:03Z" and was last updated at "2026-12-29T01:14:33Z"
    And the telemetry can no longer be read or written
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stderr contains "build"
    And the measures recorded for the change "add-greeting" hold "ci-time" at 12
    And "aoni next" reports the state "Merged"

  @sha:61f8ab83cbe6
  Scenario: A run that could not be recorded is recorded by a later aoni next
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the telemetry can no longer be read or written
    And the agent has run "aoni next"
    And the telemetry can be read and written again
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the attempts recorded are:
      | workflow | run | conclusion |
      | build    | 1   | failure    |
    And the workflow-run record 1 was seen while the agent ran the command

  @skip
  @sha:91309a4b96a1
  Scenario: A merge is a record of the size of the change, its approval and its pull request
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request is the number 4711 on GitHub
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 change-merge record
    And the change-merge record 1 has the keys "id", "type", "change", "seen-at", "pull-request", "changed-lines", "approval", "opened-at" and "reviewers" alone
    And every record on stdout names the same change
    And the change-merge record 1 was seen while the agent ran the command
    And the change-merge record 1 is of the pull request 4711, opened when GitHub tells
    And the change-merge record 1 has 2 lines added and 1 deleted
    And the change-merge record 1 has the approval {"by": "human"}
    And the change-merge record 1 has 0 reviewers

  @skip
  @sha:90613dfe17d5
  Scenario: A pull request merged on GitHub is a record that tells of no reviewer
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request is the number 4711 on GitHub
    And "alice" has approved the branch head on the pull request
    And the pull request has been merged on GitHub
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record
    And the change-merge record 1 has the keys "id", "type", "change", "seen-at", "pull-request", "changed-lines", "approval" and "opened-at" alone
    And the change-merge record 1 was seen while the agent ran the command
    And the change-merge record 1 is of the pull request 4711, opened when GitHub tells
    And the change-merge record 1 has 2 lines added and 1 deleted

  @skip
  @sha:01dd0128fc57
  Scenario: The lines are those between the start and the head of the branch, as the measures count them
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "farewell.txt" changed and committed on the branch
    And the last commit on the branch has been reverted
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the agent has run "git rm -q greeting"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the change-merge record 1 has 2 lines added and 1 deleted
    And the measures recorded for the change "add-greeting" hold "changed-lines" at 3

  @skip
  @sha:b884eb079d4a
  Scenario: The merge of a change that skipped HumanReview names the rules that approved it
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "lock-files" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the pull request of the branch "update-dependencies" is open
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the change-merge record 1 has the approval {"by": "rule", "rules": ["dependency-updates", "lock-files"]}

  @skip
  @sha:aa4656503e61
  Scenario: An approval by the rules recorded without "rules" is told with no rule named
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "lock-files" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the ledger holds the approval by the rules without "rules"
    And the pull request of the branch "update-dependencies" is open
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the change-merge record 1 has the approval {"by": "rule"}

  @skip
  @sha:1e96fd6dd179
  Scenario: An approval recorded without "by" is not told
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "lock-files" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the ledger holds the approval without "by"
    And the pull request of the branch "update-dependencies" is open
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record
    And the change-merge record 1 has the keys "id", "type", "change", "seen-at", "pull-request", "changed-lines", "opened-at" and "reviewers" alone

  @skip
  @sha:3d3d6674af6d
  Scenario: The reviewers who approved on GitHub are counted once each, with the time of the last approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has approved the branch head on the pull request
    And "bob" has approved the branch head on the pull request
    And "alice" has approved the branch head on the pull request
    And "bob" has commented on the branch head on the pull request
    And the reviews on the pull request were given at "2026-12-29T01:02:03Z", "2026-12-29T02:03:04Z", "2026-12-29T03:04:05Z" and "2026-12-29T04:05:06Z"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record
    And the change-merge record 1 has the keys "id", "type", "change", "seen-at", "pull-request", "changed-lines", "approval", "opened-at", "reviewers" and "reviewed-at" alone
    And the change-merge record 1 has 2 reviewers, the last of whom approved at "2026-12-29T03:04:05.000Z"

  @skip
  @sha:6d01e2c0bccc
  Scenario: The merge comes after the state it moved the change to
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds the records "state-entry", "state-entry", "state-entry", "agent-review", "state-entry", "state-entry", "state-entry" and "change-merge" in this order
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview", "PR" and "Merged"

  @skip
  @sha:10f58aeec6e2
  Scenario: A merge found again leaves no further record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the agent has run "aoni next"
    And what "aoni telemetry" prints has been noted
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is what was noted
    And stdout holds 1 change-merge record

  @skip
  @sha:fe7e8d1af0d9
  Scenario: A merge that several aoni next find at the same time is one record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" has been merged
    And "aoni next" has been run 3 times at the same time in each of two worktrees
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record

  @skip
  @sha:d94a4cf3637c
  Scenario: The merge of each change is a record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the agent has run "aoni next"
    And the agent has run "git switch -q -c add-farewell"
    And the scope of the change has been agreed
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-farewell" is open
    And the pull request is the number 4712 on GitHub
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 change-merge records
    And the change-merge records 1 and 2 have different ids
    And the change-merge records 1 and 2 name different changes
    And the change-merge record 2 is of the pull request 4712, opened when GitHub tells
    And the change-merge record 2 has 1 lines added and 0 deleted

  @skip
  @sha:9daa333ccdc1
  Scenario Outline: A change that aoni next does not find Merged leaves no record of a merge
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the agent has run "aoni next"
    And the agent has run "git switch -q -c add-farewell"
    And the scope of the change has been agreed
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And <end>
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record
    And the change-merge record 1 names a change of the branch "add-greeting"

    Examples:
      | end                                                           |
      | the human's choice to abandon has been recorded               |
      | the pull request of the branch "add-farewell" has been merged |

  @skip
  @sha:750155385435
  Scenario: A merge that a wait comes to is a record
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request is the number 4711 on GitHub
    And "alice" has approved the branch head on the pull request
    And the workflow "build" is running in the run 1 on the branch head for the first 2 times gh lists it, then has concluded "success"
    And the intervals of the wait are scaled by 0.001
    And the agent has run "aoni next --wait"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record
    And the change-merge record 1 was seen while the agent ran the command
    And the change-merge record 1 is of the pull request 4711, opened when GitHub tells
    And the change-merge record 1 has 1 reviewers

  @skip
  @sha:3a3284d6866d
  Scenario: A merge that GitHub refused is recorded once the pull request is merged
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the "gh pr merge" command fails
    And the agent has run "aoni next"
    And the pull request has been merged on GitHub
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record
    And the change-merge record 1 was seen while the agent ran the command

  @skip
  @sha:20b0bcb11c1f
  Scenario: A merge that another command finds is recorded by the next aoni next
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" has been merged
    And the agent has run "aoni guard task"
    And what "aoni telemetry" prints has been noted
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout starts with what was noted
    And stdout holds the records "state-entry", "state-entry", "state-entry", "agent-review", "state-entry", "state-entry", "state-entry" and "change-merge" in this order

  @skip
  @sha:9aabfab68eed
  Scenario: A merge is recorded though aoni next fails after it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the measures of the merged changes can no longer be read
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record

  @skip
  @sha:d579b2039987
  Scenario Outline: Recording a merge asks GitHub for nothing more than the state does
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" <state>
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record
    And aoni has run <calls> alone, in this order

    Examples:
      | state           | calls                                                    |
      | is open         | "gh pr list", "gh run list", "gh api" and "gh pr merge" |
      | has been merged | "gh pr list"                                             |

  @skip
  @sha:54834f3f7acb
  Scenario: A failure to record a merge changes neither the merge nor the measures in the ledger
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request is the number 4711 on GitHub
    And the telemetry can no longer be read or written
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "merged"
    And stderr contains "4711"
    And the measures recorded for the change "add-greeting" hold "changed-lines" at 3
    And "aoni next" reports the state "Merged"

  @skip
  @sha:8042c8ae159b
  Scenario: A merge that could not be recorded is recorded by a later aoni next, which reads no reviews
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request is the number 4711 on GitHub
    And "alice" has approved the branch head on the pull request
    And the telemetry can no longer be read or written
    And the agent has run "aoni next"
    And the telemetry can be read and written again
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 change-merge record
    And the change-merge record 1 has the keys "id", "type", "change", "seen-at", "pull-request", "changed-lines", "approval" and "opened-at" alone
    And the change-merge record 1 was seen while the agent ran the command
    And the change-merge record 1 is of the pull request 4711, opened when GitHub tells
    And the change-merge record 1 has 2 lines added and 1 deleted

  @skip
  @sha:bb2e83363ec8
  Scenario: The process a change is worked under is a record of the version of each of its files
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.review]
      max-reviews = 3
      """
    And a check "lint" that exits 0
    And a check "test" that exits 0
    And a rule "no-todo" guarding edit with check "lint"
    And a policy "naming" for review
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 process-version record
    And the process-version record 1 has the keys "id", "type", "change", "seen-at", "aoni", "settings", "rules", "checks" and "policies" alone
    And the process-version record 1 names a change of the branch "add-greeting"
    And every record on stdout names the same change
    And the process-version record 1 was seen while the agent ran the command
    And the process-version record 1 tells the version of the files in the working tree
    And the process-version record 1 has the "aoni" "dev"
    And the process-version record 1 has the "settings" "be9898673da104de"
    And aoni has run no "gh"

  @skip
  @sha:1c4a17124667
  Scenario Outline: The first command on a change records the version it finds, whatever it exits with
    Given a git repository on the branch "add-greeting"
    And a policy "naming"
    And the agent has run "aoni <command>"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout holds 1 process-version record
    And the process-version record 1 was seen while the agent ran the command
    And the process-version record 1 has the "policies" {"naming": "3218acf57e578d8a"}

    Examples:
      | command                     |
      | next                        |
      | agree                       |
      | ask                         |
      | answer                      |
      | guard edit                  |
      | guard task                  |
      | hook edit                   |
      | hook task                   |
      | review                      |
      | review --resolve 1 accepted |
      | review --reply 1            |
      | review --dispute 1          |
      | approve                     |

  @skip
  @sha:db8b5933ebc1
  Scenario: A project with no file of the process has a version too
    Given a git repository on the branch "add-greeting"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 process-version record
    And the process-version record 1 has the keys "id", "type", "change", "seen-at", "aoni", "rules", "checks" and "policies" alone
    And the process-version record 1 has the "rules" {}
    And the process-version record 1 has the "checks" {}
    And the process-version record 1 has the "policies" {}

  @skip
  @sha:acaac4b89223
  Scenario Outline: A file of the process changed in the middle of a change is a record of the version from then on
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line max-reviews = 3
    And a check "lint" that exits 0
    And a rule "no-todo" guarding edit with check "lint"
    And a policy "naming"
    And the scope of the change has been agreed
    And <change>
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 process-version records
    And the process-version records 1 and 2 have different ids
    And the process-version records 1 and 2 name the same change
    And the process-version records 1 and 2 differ in the <difference> alone
    And the process-version record 2 was seen while the agent ran the command
    And the process-version record 2 tells the version of the files in the working tree

    Examples:
      | change                                             | difference      |
      | a policy "naming" for review                       | policy "naming" |
      | a policy "errors"                                  | policy "errors" |
      | a check "lint" whose command is "true"             | check "lint"    |
      | a rule "no-todo" guarding task with check "lint"   | rule "no-todo"  |
      | the agent has run "git clean -q -f .shampoo/rules" | rule "no-todo"  |
      | the settings file deleted from the working tree    | settings        |

  @skip
  @sha:a5acbe8bf01d
  Scenario: Another version of aoni is another version of the process
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the release "1.2.3" of aoni has run "guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 process-version records
    And the process-version records 1 and 2 differ in the aoni alone
    And the process-version record 2 has the "aoni" "1.2.3"

  @skip
  @sha:bbe9463b5340
  Scenario: A version the change was under before is a record again
    Given a git repository on the branch "add-greeting"
    And a policy "naming"
    And the scope of the change has been agreed
    And a policy "naming" for review
    And the agent has run "aoni guard edit"
    And a policy "naming"
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 3 process-version records
    And the process-version records 1 and 2 differ in the policy "naming" alone
    And the process-version records 1 and 3 have different ids
    And the process-version records 1 and 3 tell the same version

  @skip
  @sha:1b0e30977488
  Scenario Outline: What is no file of the process leaves no further record when it changes
    Given a git repository on the branch "add-greeting"
    And a check "lint" that exits 0
    And a policy "naming"
    And the scope of the change has been agreed
    And "<file>" changed in the working tree
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 process-version record

    Examples:
      | file                             |
      | main.go                          |
      | scripts/lint.sh                  |
      | .shampoo/tasks.md                |
      | .shampoo/policies/README.md      |
      | .shampoo/policies/old/tests.toml |

  @skip
  @sha:ebfdc89eee3a
  Scenario: A file of the process git ignores is of the version as any other
    Given a git repository on the branch "add-greeting"
    And git ignores ".shampoo/policies/"
    And a policy "naming"
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 process-version record
    And the process-version record 1 has the "policies" {"naming": "3218acf57e578d8a"}

  @skip
  @sha:8083c01887a2
  Scenario Outline: Files committed and checked out anew are the same version, whatever git makes of them
    Given a git repository on the branch "add-greeting"
    And a policy "naming"
    And the scope of the change has been agreed
    And the agent has run "git add .shampoo"
    And the agent has run "git <setting>"
    And the agent has run "git commit -q -m Policy"
    And the agent has run "git rm -q -r -f .shampoo"
    And the agent has run "git reset -q --hard"
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 process-version record

    Examples:
      | setting                                               |
      | config core.autocrlf false                            |
      | config core.autocrlf true                             |
      | update-index --chmod=+x .shampoo/policies/naming.toml |

  @skip
  @sha:d8e35648db50
  Scenario Outline: A file that is not TOML is of the version as any other
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line max-reviews = 3
    And a check "lint" that exits 0
    And a rule "no-todo" guarding edit with check "lint"
    And a policy "naming"
    And the scope of the change has been agreed
    And ".shampoo/<file>.toml" changed in the working tree
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 process-version records
    And the process-version records 1 and 2 differ in the <difference> alone
    And the process-version record 2 tells the version of the files in the working tree

    Examples:
      | file            | difference      |
      | settings        | settings        |
      | rules/no-todo   | rule "no-todo"  |
      | checks/lint     | check "lint"    |
      | policies/naming | policy "naming" |

  @skip
  @sha:3b6f09a874a6
  Scenario: A file aoni cannot read is told by its name, without a digest
    Given a git repository on the branch "add-greeting"
    And a policy "naming"
    And ".shampoo/policies/errors.toml/text" changed in the working tree
    And the agent has run "aoni guard edit"
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 process-version record
    And the process-version record 1 has the "policies" {"errors": null, "naming": "3218acf57e578d8a"}

  @skip
  @sha:9d21227a028b
  Scenario: A directory of the process aoni cannot list tells no name
    Given a git repository on the branch "add-greeting"
    And ".shampoo/policies" changed in the working tree
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 process-version record
    And the process-version record 1 has the "policies" null
    And the process-version record 1 has the "checks" {}

  @skip
  @sha:f698d576b448
  Scenario: A file aoni cannot read is told on stderr once, and changes nothing else
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And ".shampoo/policies/errors.toml/text" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And stderr contains "errors.toml"
    And "aoni guard edit" run again tells nothing on stderr

  @skip
  @sha:1908aa468686
  Scenario: A command leaves the version before its other records
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds the records "process-version", "state-entry", "state-entry", "process-version", "check-run" and "state-entry" in this order

  @skip
  @sha:b2cf1011db71
  Scenario: The tokens a stop reads come before the version it finds
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And a check "lint" that exits 0
    And the agent has run "aoni hook task" with the transcript
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds the records "process-version", "state-entry", "state-entry", "token-usage", "process-version", "check-run" and "state-entry" in this order

  @skip
  @sha:6645b97e69bd
  Scenario: The version is recorded where the state cannot be told
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And a policy "naming"
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded are "Scoping", "Editing", "AgentReview", "HumanReview" and "PR"
    And stdout holds 3 process-version records
    And the process-version records 2 and 3 differ in the policy "naming" alone
    And the process-version record 3 was seen while the agent ran the command

  @skip
  @sha:6f006c0316be
  Scenario: A wait records a version that comes while it waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" is running in the run 1 on the branch head for the first 2 times gh lists it, then has concluded "failure"
    And the intervals of the wait are scaled by 0.02
    And the agent has run "aoni next --wait", and the policy "naming" was written once it waited
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 3 process-version records
    And the process-version records 2 and 3 differ in the policy "naming" alone

  @skip
  @sha:409ab8351eef
  Scenario Outline: The version is recorded for each change, though it is the same
    Given a git repository on the branch "add-greeting"
    And a policy "naming"
    And the scope of the change has been agreed
    And <change>
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 process-version records
    And the process-version records 1 and 2 name different changes
    And the process-version records 1 and 2 tell the same version

    Examples:
      | change                                                                                        |
      | the agent has run "git switch -q -c add-farewell"                                             |
      | the branch "add-greeting" has been deleted and created again from the same commit a day later |

  @skip
  @sha:07c7d83d32ad
  Scenario: A version that several commands find at the same time is one record
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line max-reviews = 3
    And "aoni next" has been run 3 times at the same time in each of two worktrees
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 process-version record

  @skip
  @sha:bf5cf41eb1f1
  Scenario: Nothing the files of the process say is in a record
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line max-reviews = 3
    And a check "lint" that exits 0
    And a rule "no-todo" guarding edit with check "lint"
    And a policy "naming"
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 process-version record
    And stdout does not contain "max-reviews"
    And stdout does not contain "scripts/lint.sh"
    And stdout does not contain "The check lint passes."
    And stdout does not contain "The policy naming."

  @skip
  @sha:57565eac9c23
  Scenario Outline: A failure to record the version changes neither the exit code nor the state of the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the telemetry can no longer be read or written
    When the agent runs "aoni <command>"
    Then the exit code is <code>
    And stdout is empty
    And stderr contains "version of the process"
    And "aoni next" reports the state "<state>"

    Examples:
      | command    | code | state       |
      | guard edit | 0    | Editing     |
      | guard task | 0    | AgentReview |
      | approve    | 1    | Editing     |

  @skip
  @sha:a1e1c15d774c
  Scenario: A failure to record the version changes nothing aoni next prints on stdout
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And what "aoni next" prints has been noted
    And the telemetry can no longer be read or written
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is what was noted
    And stderr contains "version of the process"

  @skip
  @sha:40f3305528eb
  Scenario: A failure to record the version is in the report of the hook, which answers as without it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the telemetry can no longer be read or written
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON whose "report" contains "version of the process"
    And stdout is JSON without "decision"
    And stdout is JSON without "systemMessage"

  @skip
  @sha:dbb7b9610fbb
  Scenario: A version that could not be recorded is recorded by a later command
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a policy "naming"
    And the telemetry can no longer be read or written
    And the agent has run "aoni guard edit"
    And the telemetry can be read and written again
    And the agent has run "aoni guard edit"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 2 process-version records
    And the process-version records 1 and 2 differ in the policy "naming" alone
    And the process-version record 2 was seen while the agent ran the command
