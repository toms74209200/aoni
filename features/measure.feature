Feature: Measuring the process of merged changes against its own history
  The loop is managed as production is: what a change cost the process is
  measured once it is merged, and a change far from what the project's own
  history leads to expect is a signal to look for a special cause in the
  process, not a fault of the change. aoni never refuses a change, fails a
  check or trims the product because of these measures: the signal comes
  only after the change is merged.

  aoni next, the first time it finds the change of the branch Merged,
  whether it merged the pull request or found it merged, records the
  measures of the change beside the ledger, in the git common directory,
  as shampoo records the statistics of a merged task. A later aoni next
  in Merged records nothing more. A change that a human abandoned is not
  merged, and records no measures, as shampoo records the statistics of
  merged tasks only: it draws no limit and no effect, and its ledger stays
  as it was. The measures are derived from the
  ledger of the change and from git, never from a count kept apart:
  - "rounds": the declarations of done, the passing runs of
    aoni guard task
  - "must-findings": the must findings of every review of the change
  - "failed-runs": the failed runs of aoni guard task
  - "stuck": the times the change entered Stuck
  - "questions": the questions asked with aoni ask
  - "changed-lines": the lines added and deleted from the tree of the
    commit the branch was created from to the tree of the branch head, as
    "git diff --numstat" counts them
  - "lead-time": the whole minutes from the creation of the branch, which
    aoni reads from the reflog, to the aoni next that records the measures
  - "must-threads": the threads of every round of HumanReview of the
    change classified "must" (thread.feature), the must findings that
    AgentReview missed and only a human caught: a change enters
    HumanReview only from a review with no must finding, so no thread
    classified "must" was found by the review before it
  - "shift-right-threads": the threads of every round of HumanReview of
    the change marked shift right, the design discussions that Scoping
    left to review
  A thread is counted by how it was classified and marked when it was
  resolved, after any correction of the human. A record written before
  the threads were measured reads them as 0.

  The limit of a measure comes from the changes recorded before the
  change, the latest 20 of them, as shampoo's workflow review counts the
  latest 20 merged tasks. Each value x is taken as log(1+x), since the
  measures are counts that cannot fall below zero and run far to the
  right; the limit is exp(m+3s)-1, with m the mean and s the sample
  standard deviation of those logs: three standard deviations above the
  mean, in the measure's own unit. A change is an outlier on a measure
  whose value is above its limit. With fewer than 10 changes recorded
  before the change, as shampoo's workflow review compares no fewer than
  10 tasks, no limit is drawn and no change is an outlier. Only the
  samples count, not the time they span. aoni reads no settings for them.

  When the change of the branch is an outlier on any measure, or the cost
  check judges it costly (below), and no workflow review of the change is
  recorded after its measures, aoni next in Merged gives the "action"
  "review-workflow" in place of "merged", as shampoo next does in place of
  a new task, with the "outliers", one for each measure the change is an
  outlier on, in the order above, each as
  {"change", "measure", "value", "limit"}: the branch, the name of the
  measure, its value and its limit; and the "costly", as
  {"change", "check", "output"}: the branch, the name of the cost check
  and what it printed. "outliers" is left out when the change is an
  outlier on no measure, and "costly" when the change is not costly. It
  records the workflow review when it says so, as shampoo does, so that
  the same change does not signal again, as
  {"review": "workflow", "change"}: "change" names the branch, as in the
  record of the measures of the change. A workflow review recorded with no
  change named counts as the review of the latest change recorded before
  it, as when a workflow review is judged (below). The agent then looks
  for the special cause in the process, such as how the tasks are cut, the
  policies or the checks, and takes the fix through the loop as a change
  like any other. Otherwise the "action" is "merged". A change on another
  branch goes on whatever the measures and the cost check say.

  What a change cost for its size is the project's to judge: aoni keeps
  the state machine and the records, and the project weighs the tokens of
  a change (token-usage.feature) against its changed lines, or whatever
  else it reads in the records, as shampoo's workflow review lists a task
  as "costly" by its own weighing. aoni draws no limit on the tokens and
  reads no settings for them. The project writes the cost check as a
  check of .shampoo/checks/<check>.toml, in shampoo's shape, and names it
  with "cost-check" under [state-machine.workflow-review] of
  .shampoo/settings.toml, beside "max-failed-attempts", as it names the
  guide of HumanReview under [state-machine.human-review]. No rule names
  the check: aoni guard task and aoni guard edit do not run it
  (guard.feature), and shampoo runs no check that no rule names. While
  the file, the table or the key is absent, no change is costly.

  aoni next in Merged runs the cost check when it reads the outliers of
  the change of the branch: after it has recorded the measures of the
  change, while no workflow review of the change is recorded after them
  and the budget of failed workflow reviews is not spent (below), however
  few changes are recorded before it. It runs the check once, through a
  shell from the root of the repository, as aoni guard task runs a check,
  and runs none of the checks it needs. In its command aoni replaces
  "<records>" with the path of a file it writes for the run, as shampoo
  gives a check the commit it checks as "<commit>". The file holds the
  records of the merged changes as aoni recorded them, one JSON object a
  line, in the order they were recorded, from the first up to the change
  of the branch, the last line. The workflow reviews and the directions
  of the human recorded beside them are not among them, nor are the
  changes recorded after the change of the branch, so the check judges
  the change against the history before it, however late aoni next runs
  it. Which records the check weighs, and how, is the project's: aoni
  gives them all, as recorded, a record written before a measure or the
  tokens were recorded included. The check counts no time budget, no
  rule's budget and no failed run: those are counts of the work of a
  change, and a merged change has no work left to send back or to stop.

  A cost check that exits 0 lets the change go, and one that exits 1
  judges it costly. One that exits with any other code, such as a command
  the shell cannot find or run, tells nothing of the change: it
  misbehaved, and aoni next exits 2, with nothing on stdout and the check
  and what it printed on stderr, as aoni guard task tells a misbehaving
  check to the human. The change stays Merged and its measures stay
  recorded, as when aoni next cannot delete the refs of the change
  (review.feature), and no workflow review is recorded, so a later aoni
  next runs the check again once the human has repaired it. aoni reads
  "cost-check" from the working tree in Merged when it runs the cost
  check, as it reads "max-failed-attempts" (below), the table in any shape
  of TOML, beside other keys it ignores. A "cost-check" that is not a
  string, is empty, or names no check of .shampoo/checks/, a
  [state-machine.workflow-review] that is not a table, and a file that is
  not TOML are aoni's own failure, the same way.

  A workflow review changes the process, so the recorded workflow review
  splits the merged changes into those before it and those after it. aoni
  next in Merged, when it gives "merged" or "review-workflow", gives the
  "effect" of the latest workflow review recorded before it runs, once at
  least 10 changes are recorded after that review, the same fewest as for a
  limit; with fewer it gives no "effect". The changes after the review are
  the latest 20 recorded after it, the change of the branch among them once
  measured; the changes before it are the latest 20 recorded before it, as
  for a limit, the change that signaled among them. Each measure is taken as
  log(1+x), as for a limit. The "effect" holds one entry for each measure,
  in the order above, each as {"measure", "before", "after", "verdict"}:
  "before" and "after" are exp(m)-1 of the mean m of the logs before and
  after, in the measure's own unit, and "verdict" compares the difference d
  of the means, after less before, with its standard error e, the square
  root of the sum of the sample variance of the logs over the count on each
  side (Welch): "worse" when d is above 3e, "improved" when d is below -3e,
  and "unchanged" otherwise, the same three deviations as a limit. With no
  spread on both sides, e is 0 and any difference is a change. The cost
  check has no entry: aoni does not know what it weighs. The effect of
  one workflow review only reports: whatever it says, aoni next gives the
  same "action", and no command refuses and no check fails because of it.
  Only workflow reviews that keep failing stop the loop (below).

  A workflow review has failed when its effect did not improve what it was
  raised for: of the measures the change that signaled was an outlier on,
  none has the "verdict" "improved", each "unchanged" or "worse". It is
  judged once, by the effect drawn from the first 10 changes recorded
  after it, the one aoni next first gives; a workflow review followed by
  another before 10 changes is never judged. The change that signaled is
  the change the review names, the latest recorded under its name before
  the review, whatever was recorded between them: an aoni next that fails
  to record the review leaves it to a later aoni next, which records it
  after whatever changes were merged meanwhile. A review recorded with no
  change named reads as the review of the latest change recorded before
  it. The effect that judges a review is drawn around the review where it
  is recorded, as any effect is. A costly verdict is not among what a
  workflow review was raised for: aoni has no measure of what the cost
  check weighs, so it cannot tell whether the review improved it, and the
  cost check goes on judging the changes after the review itself. So a
  workflow review raised by the cost check alone, for no measure, is never
  judged, and one raised by the cost check and outliers is judged by its
  outliers. Failed workflow reviews are a budget, as shampoo's are, in the
  manner of SRE's error budget: corrections of the process that keep not
  working are for a human to decide (docs/design.md). aoni counts the
  failed workflow reviews in a row, the latest judged ones back to one
  that did not fail, as shampoo counts the workflow reviews that failed in
  a row, and the count starts again with the direction of a human (below).
  The limit is "max-failed-attempts" under [state-machine.workflow-review]
  of .shampoo/settings.toml, 3 while the file or the key is absent, as in
  shampoo. aoni reads it from the working tree in Merged when it counts a
  failed workflow review, as aoni guard task reads
  [state-machine.harness-repair] when a run fails: the table in any shape
  of TOML, beside other keys it ignores. A "max-failed-attempts" that is
  negative or not an integer, a [state-machine.workflow-review] that is
  not a table, and a file that is not TOML are aoni's own failure: aoni
  next exits 2, with nothing on stdout and the reason on stderr.

  While the count is over the limit, the budget is spent and the loop
  stops: every aoni next in Merged gives the "action" "hand-to-human" in
  place of "merged" and "review-workflow", as aoni next hands a change in
  Stuck to a human and as shampoo next hands the workflow to a human in
  place of a review. It records no workflow review, runs no cost check,
  and gives no "outliers", "costly", "effect" or "must-threads" but the
  "reviews": the failed workflow reviews counted, in the order they were
  recorded, each as {"outliers", "effect"}, the "outliers" aoni next gave
  when it said to review the workflow and the "effect" that judged it.
  aoni hands the process over locally and opens no issue, unlike shampoo,
  since what a review holds stays local (docs/requirements.md). A change
  already taken goes on until it is Merged, as in shampoo.

  The human then gives a direction, which the agent records with aoni
  answer on the branch of a change in Merged, in the shape of a direction
  in Stuck (ask.feature): the "answer", the human's own words. aoni records
  the direction beside the measures, and the failed workflow reviews
  recorded before it count no more, as a direction in Stuck starts the
  count of failed runs again and as shampoo counts afresh once its issue
  is closed. The process has no scope to agree again and no change to
  abandon, so a "choice", "rescope" and "abandon" among them, is rejected
  with "choice" named on stderr. Input that is not JSON, JSON that is not
  an object, an object with no "answer", an "answer" of only white space,
  and no input at all, are rejected as they are for a direction in
  Stuck: aoni answer exits 1 with nothing on stdout and the reason on
  stderr, records nothing, and the process stays with the human. While
  the budget is not spent there is no direction to record, and aoni
  answer in Merged exits 1 the same way, as aoni answer with no open
  question does in Scoping and Editing.

  A must thread is counted, and it is also listed, so that what only a
  human caught is fed back into the checks and the policies (docs/design.md
  3.1 and 4.5). With the measures of a change aoni records its must
  threads, each with its "at", its "entries" and its "policy" when it has
  one (thread.feature), as they were when the thread was resolved. When
  aoni next gives "review-workflow", it gives beside the "outliers" the
  "must-threads": the must threads of the changes recorded after the
  latest workflow review recorded before it runs, or of every change
  recorded while there is none, the latest 20 of them, the change of the
  branch among them, as shampoo's workflow review lists the tasks that
  asked and repaired among the latest 20 merged tasks after its latest
  review. They come in the order the changes were recorded, and within a
  change in the order of its rounds and of the threads in each, each as
  {"change", "at", "entries", "policy"}: the branch, the "at" and the
  "entries" of the thread, and its "policy", which is left out when the
  thread has none. With no such thread there are no "must-threads", and
  aoni next gives none with "merged". So the must threads of changes that
  signaled nothing are tallied until the next workflow review, which
  lists each once, and the workflow review that a change with must
  threads signals lists them. A record written before must threads were
  listed holds none.

  The agent reads them as candidates, as shampoo's agent reads the tasks
  of its workflow review: it adds or clarifies under .shampoo/checks/ a
  check, such as a lint or an ast-grep rule, that would have caught a
  thread, and under .shampoo/policies/ the policy a thread names, or a new
  one where it names none, as the policies of the project are its own. It
  takes the fix through the loop as a change like any other: a change to
  a file under .shampoo/ always moves to HumanReview (review.feature), so
  a human approves every check and policy that a must thread brought.
  aoni changes no check and no policy itself, and does not check that one
  was changed: the "effect" of the workflow review on "must-threads" shows
  whether the fix worked.

  With the measures of a change aoni records how it was approved, as
  "approval": {"by": "human"} for an approval by the human, and
  {"by": "rule", "rules": [...]} for one by the rules that let the change
  skip HumanReview, named as summary.feature names them, in the order the
  ledger records them. It is the latest approval of the ledger of the
  change, with the "by" and the "rules" the ledger records for it and
  without its "tree": what the record tells is who approved the change,
  not which tree. So an approval by the rules recorded before aoni named
  them gives {"by": "rule"}, as aoni does not look the names up again,
  and an approval recorded before aoni recorded who gave it gives {}, as
  the missing "by" is how an unknown approver reads (summary.feature). A
  change is found Merged only from PR, which holds an approval, so every
  change records one; a record written before the approval was recorded
  has no "approval".
  Whether a change skipped HumanReview is telemetry, not history (#667):
  the merge leaves no mark of it in git (next.feature), and the record is
  where the changes that skipped it are counted from. The "approval" is a
  fact of the change, not a count: it is no measure, so it draws no limit,
  makes no outlier and has no entry in the "effect".

  With the measures of a change that aoni merged itself, aoni records how
  long its pull request waited for CI and for the reviewers, in GitHub's
  timestamps, so that the rules of the project can read them (#738). aoni
  takes them from what it read for the merge, in the aoni next that merged
  the pull request (next.feature), each in whole minutes, as "lead-time":
  - "ci-time": from the earliest "createdAt" to the latest "updatedAt" of
    the runs that "gh run list" gave on the branch head and on the commits
    of the pull request after it, whatever their workflow; GitHub last
    updates a completed run when it ends
  - "review-time": from the "createdAt" of the pull request to the latest
    "submitted_at" of the reviews that gave the reviewers their verdict
    APPROVED on the branch head or on a commit of the pull request after
    it, the approvals the merge waited for
  A commit pushed by CI may have no run that executed, and the runs on the
  branch head still give the time. A change with no run on these commits
  has no "ci-time", and one with no reviewer has no "review-time", as a
  change none of whose stops named a transcript has no "tokens"
  (token-usage.feature). A change aoni found merged, not merged itself,
  read neither the runs nor the reviews at its merge, and has neither. The
  times are recorded, not measured, as the tokens are: aoni draws no limit
  on them, and they make no outlier and have no entry in the "effect". How
  long CI or the reviewers may take is the project's to judge, by the cost
  check that reads the records.

  @sha:9589c3192d63
  Scenario: Too few merged changes draw no limit
    Given a git repository on the branch "add-greeting"
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 1000 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "merged"

  @sha:0cfdfbddf481
  Scenario: An abandoned change draws no limit
    Given a git repository on the branch "add-greeting"
    And 9 merged changes of 1 to 9 changed lines
    And an abandoned change of 1 changed line
    And the change has come to an open pull request with 1000 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "merged"

  @sha:a34f3cc52caa
  Scenario: A change within the limits is merged
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 20 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "merged"

  @sha:a61c779fd94d
  Scenario: A change beyond the limit of a measure reviews the workflow
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "changed-lines" of the change "add-greeting" at 100 beyond 29.38

  @sha:ed6c6041f7b9
  Scenario Outline: A change beyond what no merged change has needed reviews the workflow
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 1 changed line after it <event>
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout hold "<measure>" of the change "add-greeting" at <value> beyond <limit>

    Examples:
      | event                    | measure       | value | limit |
      | had a must finding       | rounds        | 2     | 1     |
      | had a must finding       | must-findings | 1     | 0     |
      | failed a run             | failed-runs   | 1     | 0     |
      | ran over the budget      | stuck         | 1     | 0     |
      | asked a question         | questions     | 1     | 0     |
      | was created a day before | lead-time     | 1440  | 0     |

  @sha:f9ab116b5b97
  Scenario Outline: A change with threads beyond what no merged change has had reviews the workflow
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 1 changed line after it <event>
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout hold "<measure>" of the change "add-greeting" at <value> beyond <limit>

    Examples:
      | event                                                    | measure             | value | limit |
      | had a thread read as must                                | must-threads        | 1     | 0     |
      | had a thread read as nit that the human resolved as must | must-threads        | 1     | 0     |
      | had a thread marked shift right                          | shift-right-threads | 1     | 0     |

  @sha:9c9c4e8e8685
  Scenario: A thread read as must that the human resolved as nit is no must thread
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 1 changed line after it had a thread read as must that the human resolved as nit
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "rounds" of the change "add-greeting" at 2 beyond 1

  @sha:2ccad3a61c0f
  Scenario: A thread marked shift right that the human resolved as not shift right is no shift right thread
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 1 changed line after it had a thread marked shift right that the human resolved as not shift right
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the measures recorded for the change "add-greeting" hold "shift-right-threads" at 0

  @sha:86ee6d9fae8e
  Scenario: A thread resolved before any reply counts as neither measure
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 1 changed line after it had a thread the human resolved before any reply
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the measures recorded for the change "add-greeting" hold "must-threads" at 0
    And the measures recorded for the change "add-greeting" hold "shift-right-threads" at 0

  @sha:0ba59a7126d5
  Scenario Outline: A record written before the threads were measured reads them as 0
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines recorded before the threads were measured
    And the change has come to an open pull request with 1 changed line after it <event>
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout hold "<measure>" of the change "add-greeting" at 1 beyond 0

    Examples:
      | event                           | measure             |
      | had a thread read as must       | must-threads        |
      | had a thread marked shift right | shift-right-threads |

  @sha:9180098f8e15
  Scenario: Only the latest 20 merged changes draw the limit
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1000 changed lines each
    And 20 merged changes of 1 to 20 changed lines
    And the change has come to an open pull request with 100 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "changed-lines" of the change "add-greeting" at 100 beyond 70.63

  @sha:18b718b67a81
  Scenario: A change signals once
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    And "aoni next" has said to review the workflow
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "merged"

  @sha:4d3a9bbbcbf5
  Scenario: A workflow review records the change it reviews
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And a workflow review of the change "add-greeting" is recorded

  @sha:bce03676939a
  Scenario: A workflow review of another change recorded after the measures of the change does not review it
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines whose workflow review was not recorded
    And the change has come to an open pull request with 1000 changed lines
    And a check "costly" that prints "broken" and exits 2
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And "aoni next" has exited 2
    And a check "costly" that exits 0
    And the change "merged-11" has reviewed the workflow
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "changed-lines" of the change "add-greeting" at 1000 beyond 154.21
    And a workflow review of the change "add-greeting" is recorded

  @sha:48e93e4474d6
  Scenario: A workflow review of a change merged after the change does not review it
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    And a check "costly" that prints "broken" and exits 2
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And "aoni next" has exited 2
    And a check "costly" that exits 0
    And a merged change of 1000 changed lines that reviewed the workflow
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "changed-lines" of the change "add-greeting" at 100 beyond 29.38
    And a workflow review of the change "add-greeting" is recorded

  @sha:9943489ddd86
  Scenario: A workflow review recorded with no change named after a change merged after the change does not review it
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    And a check "costly" that prints "broken" and exits 2
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And "aoni next" has exited 2
    And a check "costly" that exits 0
    And a merged change of 1000 changed lines whose workflow review was recorded with no change named
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "changed-lines" of the change "add-greeting" at 100 beyond 29.38
    And a workflow review of the change "add-greeting" is recorded

  @sha:c81b33134142
  Scenario: A workflow review naming the change recorded after a later change reviews it
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    And a check "costly" that prints "broken" and exits 2
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And "aoni next" has exited 2
    And a check "costly" that exits 0
    And a merged change of 1 changed line
    And the change "add-greeting" has reviewed the workflow
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"

  @sha:bd8552a48f8d
  Scenario: A workflow review recorded with no change named after the measures of the change reviews it
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    And "aoni next" has said to review the workflow
    And the workflow review of the change "add-greeting" was recorded with no change named
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"

  @sha:1f59cb8070eb
  Scenario: A change beyond a limit stops no other change
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    And "aoni next" has said to review the workflow
    And the branch "fix-slicing" created from "master"
    And the scope of the change has been agreed
    And "slicing.txt" changed and committed on the branch
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And "aoni next" reports the state "AgentReview"

  @sha:b354bda9b834
  Scenario: Too few changes after a workflow review give no effect
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 8 merged changes of 1 changed line each
    And the change has come to an open pull request with 1 changed line
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And stdout is JSON without "effect"

  @sha:4471c8974a0e
  Scenario Outline: A merged change gives the effect of the workflow review before it
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of <after>
    And the change has come to an open pull request with <lines> changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the "effect" on stdout holds "changed-lines" from 6.47 to <typical>, <verdict>
    And the "effect" on stdout holds "rounds" from 1 to 1, unchanged

    Examples:
      | after                  | lines | typical | verdict   |
      | 1 changed line each    | 1     | 1       | improved  |
      | 1 to 9 changed lines   | 10    | 4.76    | unchanged |
      | 1 changed line each    | 17    | 1.49    | unchanged |
      | 30 changed lines each  | 30    | 30      | worse     |

  @sha:fb86316b7957
  Scenario: A merged change gives the effect on its threads
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 changed line each
    And the change has come to an open pull request with 1 changed line
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the "effect" on stdout holds "must-threads" from 0 to 0, unchanged
    And the "effect" on stdout holds "shift-right-threads" from 0 to 0, unchanged

  @sha:22ae8b19232f
  Scenario: A workflow review gives the effect of the one before it
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 changed line each
    And the change has come to an open pull request with 1000 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "changed-lines" of the change "add-greeting" at 1000 beyond 80.75
    And the "effect" on stdout holds "changed-lines" from 6.47 to 2.72, unchanged

  @sha:c8e4fb8d395e
  Scenario Outline: No workflow review recorded gives no effect
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with <lines> changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "<action>"
    And stdout is JSON without "effect"

    Examples:
      | lines | action          |
      | 20    | merged          |
      | 100   | review-workflow |

  @sha:c54038b3cd27
  Scenario: Two workflow reviews give the effect of the latest
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 changed line each
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 changed line each
    And the change has come to an open pull request with 1 changed line
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the "effect" on stdout holds "changed-lines" from 3.92 to 1, improved

  @sha:fe62c13e3953
  Scenario: Only the latest 20 changes on each side give the effect
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1000 changed lines each
    And 20 merged changes of 1 to 20 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 30 changed lines each
    And 19 merged changes of 1 changed line each
    And the change has come to an open pull request with 1 changed line
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the "effect" on stdout holds "changed-lines" from 10.76 to 1, improved

  @sha:9f7428f90e4c
  Scenario: A difference with no spread on both sides is a change
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 30 changed lines each
    And a merged change of 30 changed lines that had a must finding and reviewed the workflow
    And 9 merged changes of 1 changed line each
    And the change has come to an open pull request with 1 changed line
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the "effect" on stdout holds "changed-lines" from 30 to 1, improved

  @sha:7a54a225025c
  Scenario Outline: A workflow review lists the must threads of the change
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 1 changed line after it <event>
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "must-threads" on stdout are a thread of the change "add-greeting" breaking <policy>

    Examples:
      | event                                                                                 | policy             |
      | had a thread read as must                                                             | no named policy    |
      | had a thread read as must breaking the policy "tests"                                 | the policy "tests" |
      | had a thread read as nit that the human resolved as must breaking the policy "tests"  | the policy "tests" |
      | had a thread read as must breaking the policy "tests" that the human resolved as must | no named policy    |

  @sha:789eefa7408a
  Scenario: With no workflow review yet, a workflow review lists the must threads of every merged change
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines that each had a thread read as must breaking the policy "tests"
    And the change has come to an open pull request with 100 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "must-threads" on stdout are one thread breaking the policy "tests" for each merged change, in the order they were merged

  @sha:bb9e1d5284d5
  Scenario: A must thread before the latest workflow review is not listed again
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 1 changed lines that had a thread read as must breaking the policy "tests" and reviewed the workflow
    And the change has come to an open pull request with 1000 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And stdout is JSON without "must-threads"

  @sha:1db2320a337c
  Scenario Outline: Only the must threads of the latest 20 changes, the change of the branch among them, are listed
    Given a git repository on the branch "add-greeting"
    And a merged change of 1 changed line that had a thread read as must breaking the policy "tests"
    And <later> merged changes of 1 to <later> changed lines
    And the change has come to an open pull request with 100 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "must-threads" on stdout are <listed>

    Examples:
      | later | listed                                                        |
      | 18    | a thread of the change "merged-1" breaking the policy "tests" |
      | 19    | none                                                          |

  @sha:39c4a6c877e7
  Scenario: A merged change with a must thread that signals nothing gives no must threads
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines that each had a thread read as must breaking the policy "tests"
    And the change has come to an open pull request with 1 changed line after it had a thread read as must breaking the policy "tests"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And stdout is JSON without "must-threads"

  @sha:1ea2cf80b0ad
  Scenario: A change recorded before must threads were listed lists none
    Given a git repository on the branch "add-greeting"
    And a merged change of 1 changed line recorded before must threads were listed, which had a thread read as must
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And stdout is JSON without "must-threads"

  @sha:dc06edb7a03e
  Scenario: A change that used many tokens for its size is no outlier
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines that each used 10000 tokens
    And the change has come to an open pull request with 1 changed line after it used 2000 input, 4000 cache creation, 6000 cache read and 8000 output tokens
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "merged"
    And stdout is JSON without "outliers"

  @sha:1923c5b30360
  Scenario: A change the cost check judges costly reviews the workflow
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 1 changed line
    And a check "costly" that records that it ran, prints "too costly" and exits 1
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "review-workflow"
    And the "costly" on stdout is the check "costly" of the change "add-greeting" with "too costly"
    And stdout is JSON without "outliers"
    And the check "costly" has run once

  @sha:d8eec9201788
  Scenario Outline: The cost check is named in the settings in any shape of TOML
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a check "costly" that prints "too costly" and exits 1
    And the settings file changed in the working tree with
      """
      <line>
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "costly" on stdout is the check "costly" of the change "add-greeting" with "too costly"

    Examples:
      | line                                                            |
      | state-machine.workflow-review.cost-check = "costly"             |
      | state-machine = { workflow-review = { cost-check = "costly" } } |

  @sha:41d69986ddd6
  Scenario: The cost check reads the tokens and the changed lines of the change
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 2 changed lines after it used 2000 input, 4000 cache creation, 6000 cache read and 8000 output tokens
    And a check "costly" that prints its records and exits 1
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And the last record the check "costly" printed holds "changed-lines" at 2 and 2000 input, 4000 cache creation, 6000 cache read and 8000 output tokens

  @sha:86a7e3a7045e
  Scenario: The cost check reads the records of the merged changes up to the change
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And the change has come to an open pull request with 1 changed line
    And a check "costly" that prints its records and exits 1
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "costly" on stdout is the check "costly" of the change "add-greeting" with the records of every merged change, the change "add-greeting" last

  @sha:22826e0e6ce6
  Scenario: The cost check reads no record of a change merged after the change
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a check "costly" that prints "broken" and exits 2
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And "aoni next" has exited 2
    And a check "costly" that exits 0
    And a merged change of 1 changed line
    And a check "costly" that prints its records and exits 1
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "costly" on stdout is the check "costly" of the change "add-greeting" with the records of the merged changes up to the change "add-greeting", none of the change "merged-1"

  @sha:c8c431360b2e
  Scenario: A change beyond a limit that the cost check judges costly gives both the outliers and the costly
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And the change has come to an open pull request with 100 changed lines
    And a check "costly" that prints "too costly" and exits 1
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "changed-lines" of the change "add-greeting" at 100 beyond 29.38
    And the "costly" on stdout is the check "costly" of the change "add-greeting" with "too costly"

  @sha:c3fd0aee83fb
  Scenario: A costly change signals once
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a check "costly" that records that it ran, prints "too costly" and exits 1
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And "aoni next" has said to review the workflow
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And stdout is JSON without "costly"
    And the check "costly" has run once

  @sha:1d64347751b1
  Scenario: A costly change stops no other change
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a check "costly" that records that it ran, prints "too costly" and exits 1
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And "aoni next" has said to review the workflow
    And the branch "fix-slicing" created from "master"
    And the scope of the change has been agreed
    And "slicing.txt" changed and committed on the branch
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And "aoni next" reports the state "AgentReview"
    And the check "costly" has run once

  @sha:0821310fc95c
  Scenario Outline: A misbehaving cost check is told to the human
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a check "costly" that prints "broken" and exits <code>
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "costly"
    And stderr contains "broken"
    And the measures recorded for the change "add-greeting" hold "changed-lines" at 1

    Examples:
      | code |
      | 2    |
      | 3    |

  @sha:d1c71fb56100
  Scenario: A cost check repaired after it misbehaved is judged again
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a check "costly" that prints "broken" and exits 2
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And "aoni next" has exited 2
    And a check "costly" that prints "too costly" and exits 1
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "costly" on stdout is the check "costly" of the change "add-greeting" with "too costly"

  @sha:036962eeb653
  Scenario Outline: A cost check aoni cannot read is its own failure
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And "aoni next" has given the "action" "merged"
    And a check "costly" that prints "too costly" and exits 1
    And the settings file changed in the working tree with
      """
      <line>
      """
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "<said>"

    Examples:
      | line                                                 | said            |
      | state-machine.workflow-review.cost-check = 1         | cost-check      |
      | state-machine.workflow-review.cost-check = ""        | cost-check      |
      | state-machine.workflow-review.cost-check = "missing" | cost-check      |
      | state-machine.workflow-review = 3                    | workflow-review |
      | [state-machine.workflow-review                       | settings.toml   |

  @sha:b2789073ff95
  Scenario: A merged change approved by the human records the approval of the human
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold the "approval" {"by": "human"}

  @sha:8bb9a3dbe0e0
  Scenario: A merged change that skipped HumanReview records the rules that approved it
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "lock-files" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the pull request of the branch "update-dependencies" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "update-dependencies" hold the "approval" {"by": "rule", "rules": ["dependency-updates", "lock-files"]}

  @sha:9e3da26bb680
  Scenario: A merged change approved by the rules recorded without "rules" records the approval by the rules with no rule named
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the ledger holds the approval by the rules without "rules"
    And the pull request of the branch "update-dependencies" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "update-dependencies" hold the "approval" {"by": "rule"}

  @sha:9735f140e656
  Scenario: A merged change approved without "by" in the ledger records the approval with no approver
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the ledger holds the approval without "by"
    And the pull request of the branch "update-dependencies" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "update-dependencies" hold the "approval" {}

  @sha:84caab249779
  Scenario: A record written before the approval was recorded draws the limits with no approval
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines recorded before the approval was recorded
    And the change has come to an open pull request with 100 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "changed-lines" of the change "add-greeting" at 100 beyond 29.38
    And the measures recorded for the change "add-greeting" hold the "approval" {"by": "human"}

  @sha:b09d56a3d965
  Scenario: The approval of a merged change is no outlier and has no entry in the effect
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 changed line each
    And the change has come to an open pull request with 1000 changed lines
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review-workflow"
    And the "outliers" on stdout are "changed-lines" of the change "add-greeting" at 1000 beyond 80.75
    And the "effect" on stdout holds no "approval"
    And the measures recorded for the change "add-greeting" hold the "approval" {"by": "human"}

  @sha:3a7348476d1e
  Scenario: A merged change records the time of CI from the earliest creation to the latest update of the runs of its head
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a run on the commit before the branch head created 90 minutes ago and updated 1 minute ago
    And a run on the branch head created 30 minutes ago and updated 20 minutes ago
    And a run on the branch head created 25 minutes ago and updated 5.5 minutes ago
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold "ci-time" at 24

  @sha:b75430e35bb4
  Scenario: A merged change with no run on its head records no time of CI
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a run on the commit before the branch head created 90 minutes ago and updated 1 minute ago
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold no "ci-time"

  @skip
  @sha:faf784634cb3
  Scenario: A merged change records the time of CI over the runs of its head and of a commit after it
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a commit has been pushed to the pull request after the branch head
    And a run on the commit before the branch head created 90 minutes ago and updated 1 minute ago
    And a run on the branch head created 30 minutes ago and updated 20 minutes ago
    And a run on the last commit of the pull request created 25 minutes ago and updated 5.5 minutes ago
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold "ci-time" at 24

  @skip
  @sha:aadd26ad64fc
  Scenario: A merged change whose commit after the branch head has no run records the time of CI of its head
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a commit has been pushed to the pull request after the branch head
    And a run on the branch head created 30 minutes ago and updated 20 minutes ago
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold "ci-time" at 10

  @sha:e783f60e341a
  Scenario: A merged change records the time of the reviewers from the opening of its pull request to the last approval of its head
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line after it was created a day before
    And the pull request was opened 60 minutes ago
    And "alice" has approved the branch head on the pull request 40 minutes ago
    And "bob" has approved the branch head on the pull request 20.5 minutes ago
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold "review-time" at 39

  @sha:90a5d97d7f07
  Scenario: A comment after the approval of the head leaves the time of the reviewers at the approval
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line after it was created a day before
    And the pull request was opened 60 minutes ago
    And "alice" has approved the branch head on the pull request 40 minutes ago
    And "alice" has commented on the branch head on the pull request 10 minutes ago
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold "review-time" at 20

  @skip
  @sha:99dfe8424141
  Scenario: A merged change records the time of the reviewers to the last approval of its head or of a commit after it
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line after it was created a day before
    And a commit has been pushed to the pull request after the branch head
    And the pull request was opened 60 minutes ago
    And "alice" has approved the branch head on the pull request 40 minutes ago
    And "bob" has approved the last commit of the pull request 20.5 minutes ago
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold "review-time" at 39

  @sha:a0b48371474f
  Scenario: A merged change with no reviewer records no time of the reviewers
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line
    And a run on the branch head created 30 minutes ago and updated 20 minutes ago
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold "ci-time" at 10
    And the measures recorded for the change "add-greeting" hold no "review-time"

  @sha:deeffc45d1df
  Scenario: A change found merged records neither the time of CI nor the time of the reviewers
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line after it was created a day before
    And the pull request was opened 60 minutes ago
    And a run on the branch head created 30 minutes ago and updated 20 minutes ago
    And "alice" has approved the branch head on the pull request 40 minutes ago
    And the pull request has been merged on GitHub
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold no "ci-time"
    And the measures recorded for the change "add-greeting" hold no "review-time"

  @sha:ea4fa0f942e6
  Scenario: The cost check reads the time of CI and the time of the reviewers of the change
    Given a git repository on the branch "add-greeting"
    And the change has come to an open pull request with 1 changed line after it was created a day before
    And the pull request was opened 60 minutes ago
    And a run on the branch head created 30 minutes ago and updated 20 minutes ago
    And "alice" has approved the branch head on the pull request 40 minutes ago
    And a check "costly" that prints its records and exits 1
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And the last record the check "costly" printed holds "ci-time" at 10
    And the last record the check "costly" printed holds "review-time" at 20

  @sha:73122b0a2dfe
  Scenario Outline: A workflow review that did not improve its measure spends a budget of none and hands the process to a human
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of <after>
    And the change has come to an open pull request with <lines> changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      tasks = 20
      max-questions = 10
      max-repairs = 10
      max-failed-attempts = 0
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "hand-to-human"
    And the "reviews" on stdout hold 1 failed workflow review
    And the review 1 on stdout was raised for "changed-lines" of the change "merged-11" at 100 beyond 29.38
    And the review 1 on stdout was judged by "changed-lines" from 6.47 to <typical>, <verdict>
    And stdout is JSON without "effect"
    And aoni has run no "gh issue"

    Examples:
      | after                 | lines | typical | verdict   |
      | 1 to 9 changed lines  | 10    | 4.76    | unchanged |
      | 30 changed lines each | 30    | 30      | worse     |

  @sha:0e5a471b76e1
  Scenario: A workflow review that improved its measure spends no budget
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 changed line each
    And the change has come to an open pull request with 1 changed line
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the "effect" on stdout holds "changed-lines" from 6.47 to 1, improved

  @sha:c6c0d7419944
  Scenario Outline: Three failed workflow reviews in a row spend no budget while the settings have no max-failed-attempts
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      <line>
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the "effect" on stdout holds "changed-lines" from 7.35 to 4.76, unchanged

    Examples:
      | line                            |
      | [orchestrator]                  |
      | [state-machine.workflow-review] |

  @sha:3e0d3152ae5b
  Scenario Outline: A fourth failed workflow review in a row spends the budget while the settings have no max-failed-attempts
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      <line>
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And the "reviews" on stdout hold 4 failed workflow reviews
    And the review 1 on stdout was raised for "changed-lines" of the change "merged-11" at 100 beyond 29.38
    And the review 4 on stdout was raised for "changed-lines" of the change "merged-44" at 100 beyond 73.89

    Examples:
      | line                            |
      | [orchestrator]                  |
      | [state-machine.workflow-review] |

  @sha:57b914621084
  Scenario Outline: The budget of failed workflow reviews is read from the settings in any shape of TOML
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      <line>
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"

    Examples:
      | line                                                              |
      | state-machine.workflow-review.max-failed-attempts = 0             |
      | state-machine = { workflow-review = { max-failed-attempts = 0 } } |

  @sha:03302439bc50
  Scenario Outline: A budget of failed workflow reviews aoni cannot read is its own failure
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      <line>
      """
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "workflow-review"

    Examples:
      | line                                                     |
      | state-machine.workflow-review.max-failed-attempts = -1   |
      | state-machine.workflow-review.max-failed-attempts = 1.5  |
      | state-machine.workflow-review.max-failed-attempts = "3"  |
      | state-machine.workflow-review = 3                        |

  @sha:32e38eedd338
  Scenario: Failed workflow reviews in a row beyond the budget hand the process to a human with each of them
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 1000 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 1
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And the "reviews" on stdout hold 2 failed workflow reviews
    And the review 1 on stdout was raised for "changed-lines" of the change "merged-11" at 100 beyond 29.38
    And the review 1 on stdout was judged by "changed-lines" from 6.47 to 4.76, unchanged
    And the review 2 on stdout was raised for "changed-lines" of the change "merged-22" at 1000 beyond 73.89
    And the review 2 on stdout was judged by "changed-lines" from 8.36 to 4.76, unchanged

  @sha:96bbeabf28dc
  Scenario: A workflow review that improved its measure ends the row of failed workflow reviews
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 1000 changed lines that reviewed the workflow
    And 9 merged changes of 1 changed line each
    And the change has come to an open pull request with 1 changed line
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"

  @sha:440e465237cc
  Scenario: A spent budget hands the process to a human at every aoni next in Merged
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    And "aoni next" has given the "action" "hand-to-human"
    And a merged change of 1 changed line
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And the review 1 on stdout was raised for "changed-lines" of the change "merged-11" at 100 beyond 29.38

  @sha:4aa69a2b3cc6
  Scenario: The direction of the human lets the loop go on
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    And "aoni next" has given the "action" "hand-to-human"
    And the direction of the human has been recorded
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And the "effect" on stdout holds "changed-lines" from 6.47 to 4.76, unchanged

  @sha:2a42e7a7a19e
  Scenario Outline: A direction with a choice does not reach the process
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    And "aoni next" has given the "action" "hand-to-human"
    When the agent runs "aoni answer" with the input {"answer": "Cut the changes smaller", "choice": "<choice>"}
    Then the exit code is 1
    And stdout is empty
    And stderr contains "choice"
    And "aoni next" still gives the "action" "hand-to-human"

    Examples:
      | choice  |
      | rescope |
      | abandon |

  @sha:42658290d886
  Scenario: Three failed workflow reviews in a row spend no budget with no settings file
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And a settings file committed on the branch "master" with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    And the change has come to an open pull request with 10 changed lines
    And the settings file deleted from the working tree
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"

  @sha:628c52e68205
  Scenario: A fourth failed workflow review in a row spends the budget with no settings file
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And a settings file committed on the branch "master" with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    And the change has come to an open pull request with 10 changed lines
    And the settings file deleted from the working tree
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And the "reviews" on stdout hold 4 failed workflow reviews

  @sha:7cef97c7f0b1
  Scenario: A settings file that is not TOML is aoni's own failure when it counts the failed workflow reviews
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And "aoni next" has given the "action" "merged"
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review
      max-failed-attempts = 3
      """
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:c2b9fe048162
  Scenario: A workflow review followed by another before 10 changes is never judged
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 5 merged changes of 1 to 5 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And the "reviews" on stdout hold 1 failed workflow review
    And the review 1 on stdout was raised for "changed-lines" of the change "merged-17" at 100 beyond 93.40
    And the review 1 on stdout was judged by "changed-lines" from 6.10 to 4.76, unchanged

  @sha:33632ce165b6
  Scenario: A workflow review recorded after the measures of another change is judged on the outliers of its own change
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines whose workflow review was not recorded
    And a merged change of 1 changed line
    And the change "merged-11" has reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And the "reviews" on stdout hold 1 failed workflow review
    And the review 1 on stdout was raised for "changed-lines" of the change "merged-11" at 100 beyond 29.38
    And the review 1 on stdout was judged by "changed-lines" from 5.69 to 4.76, unchanged

  @sha:0939a9489126
  Scenario: A workflow review recorded with no change named is judged on the outliers of the change before it
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines whose workflow review was recorded with no change named
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And the "reviews" on stdout hold 1 failed workflow review
    And the review 1 on stdout was raised for "changed-lines" of the change "merged-11" at 100 beyond 29.38
    And the review 1 on stdout was judged by "changed-lines" from 6.47 to 4.76, unchanged

  @sha:b58500ba625e
  Scenario: A workflow review raised by the cost check alone is never judged
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 1 changed line that was costly and reviewed the workflow
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And the "reviews" on stdout hold 1 failed workflow review
    And the review 1 on stdout was raised for "changed-lines" of the change "merged-22" at 100 beyond 28.06
    And the review 1 on stdout was judged by "changed-lines" from 5.86 to 4.76, unchanged

  @sha:b60d8950c091
  Scenario: A workflow review raised by the cost check alone spends no budget
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 1 changed line that was costly and reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"

  @sha:3c4d3943158c
  Scenario: The hand-over gives neither the outliers of the change nor the must threads
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 100 changed lines after it had a thread read as must breaking the policy "tests"
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And the review 1 on stdout was judged by "changed-lines" from 6.47 to 6.18, unchanged
    And stdout is JSON without "outliers"
    And stdout is JSON without "must-threads"

  @sha:d44ac5dca4f1
  Scenario: The cost check does not run while the process is handed to a human
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And a check "costly" that records that it ran, prints "too costly" and exits 1
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = 0
      cost-check = "costly"
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "hand-to-human"
    And stdout is JSON without "costly"
    And the check "costly" has not run

  @sha:e82ac9c00e80
  Scenario Outline: An answer in Merged that gives no direction records nothing
    Given a git repository on the branch "add-greeting"
    And 10 merged changes of 1 to 10 changed lines
    And a merged change of 100 changed lines that reviewed the workflow
    And 9 merged changes of 1 to 9 changed lines
    And the change has come to an open pull request with 10 changed lines
    And the settings file changed in the working tree with
      """
      [state-machine.workflow-review]
      max-failed-attempts = <limit>
      """
    And "aoni next" has given the "action" "<action>"
    When the agent runs "aoni answer" <input>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still gives the "action" "<action>"

    Examples:
      | limit | action        | input                                                |
      | 1     | merged        | with the input {"answer": "Cut the changes smaller"} |
      | 0     | hand-to-human | with the input Cut the changes smaller               |
      | 0     | hand-to-human | with the input ["Cut the changes smaller"]           |
      | 0     | hand-to-human | with the input {}                                    |
      | 0     | hand-to-human | with the input {"answer": "   "}                     |
      | 0     | hand-to-human | with no input                                        |
