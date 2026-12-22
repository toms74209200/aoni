Feature: Checking the work of the change
  aoni guard task runs every check configured in .shampoo/checks/<name>.toml,
  each with its command run through a shell from the root of the
  repository, and moves the change on the current branch from Editing to
  AgentReview when they all pass. A check that exits 1 sends the work back
  to the agent; a check that exits with any other code, such as a command
  the shell cannot find or run, misbehaved and is told to the human.
  A check that a rule of .shampoo/rules/<rule>.toml points to is judged
  by the judge of that rule, as in shampoo: a review requirement rule's
  check that exits 1 when the rule does not apply, mapped to
  "not-applies", sends nothing back, nor does one that exits 0 when the
  rule applies, mapped to "applies"; one that exits with any other code,
  mapped to "workflow-failure", misbehaved and is told to the human.
  It reads the rules in shampoo's shapes, as shampoo's guard does: a rule
  with transitions is judged only when they include task and, with paths,
  only when one of them covers what changed since the branch left the
  default branch, committed or in the working tree, where a "*" does not
  cross "/"; a rule without paths is judged only when something changed; a
  check that only rules not judged point to does not run, unless a check
  that runs needs it, and then all its rules judge it, as below; a check
  runs once, after the checks it needs, however many rules point to it,
  and checks that need none run in the order of their names;
  "task-failure" sends the work back; a judge command run after the check
  decides in place of the check's exit; a rule without a check, as
  unchecked, runs nothing. A judge command's own exit is judged by its
  rule's exit table, a command the shell cannot find or run included; a
  judge whose shell is killed by a signal has no exit code and falls to
  "other". A code mapped to "workflow-failure", directly or through
  "other", means the judge misbehaved and is told to the human, with what
  the judge printed. A judgment of "budget" sends nothing back. aoni
  counts the time budget of a check by its size, and a rule's budget,
  stop, workflow failures and exceptions, as below.

  aoni also counts the failed runs of aoni guard task in Editing, as
  shampoo counts failed attempts before it hands the task to a human. A
  run fails when a check or a judge sends the work back or misbehaves, as
  shampoo charges both violations and workflow failures. The count starts
  again with a run that moves the change to AgentReview, and with the
  direction of the human recorded in Stuck. The limit is
  "max-failed-attempts" under [state-machine.harness-repair] of
  .shampoo/settings.toml, 3 while the file or the key is absent, as in
  shampoo. A failed run that brings the count over the limit moves the
  change to Stuck and names Stuck on stderr. aoni reads the settings from
  the working tree when a run fails, as aoni next reads them: the table in
  any shape of TOML, beside other keys it ignores. A
  "max-failed-attempts" that is negative or not an integer, a
  [state-machine.harness-repair] that is not a table, and a file that is
  not TOML are aoni's own failure, and the change stays in Editing. In
  Stuck, aoni guard task runs no check: it exits 1, names Stuck on stderr,
  and the change stays in Stuck.

  aoni guard task counts the time budget of each check it runs, as
  shampoo charges a check's time budget by its size after every run of
  the check (#119: what shampoo has, aoni does the same way). A check's
  "size" is "small", "medium" or "large", as in shampoo; any other value
  makes its configuration malformed. The time of a size is "max-seconds"
  under [test-sizes.<size>] of .shampoo/settings.toml, 60, 300 and 900
  seconds while the file or the key is absent, as in shampoo. A run of a
  check that lasts longer than the time of its size is an overrun. A
  count is "violations" overruns in the latest "runs" runs of the check,
  the run just made included, as shampoo counts the latest runs of a
  check in its ledger. "stop" under [time-budget], 2 in the latest 5 while
  absent, moves the change to Stuck once reached, whatever the checks and
  judges decided: aoni guard task names the check, its time budget and
  Stuck on stderr, and exits 1, or 2 when a check or a judge misbehaved.
  shampoo answers the same count with "repair-harness" and hands the task
  to a human after repeated repairs; aoni has no state to repair the
  harness in (docs/design.md §4.3: "Editing --> Stuck: budget exceeded"),
  as aoni next already decides for the failed runs and the reviews, so a
  human decides. The exit is 1 even when every check passed, as shampoo
  blocks the agent on a budget exceeded and aoni guard task exits 1 in
  Stuck. "budget" under [time-budget], 2 in the latest 20 while absent,
  names the check and its time budget on stderr once reached, and moves
  nothing, as shampoo reports a budget burnt. aoni counts the runs of aoni
  guard task in the change from its ledger, as it counts the failed runs,
  and the count starts again with the direction of the human recorded in
  Stuck, as theirs does: in Stuck no check runs, so overruns counted from
  before the direction would send the change back to Stuck at its next
  run, however fast the check has become. Unlike the failed runs, a run
  moving the change to AgentReview leaves the count, as shampoo's does:
  the time of a check is the harness's, not the work's. A check without a
  size, which shampoo does not accept, is not timed. aoni reads
  [test-sizes] and [time-budget] from the working tree once a check with
  a size has run, in any shape of TOML, beside other keys it ignores. A
  count is a table of "violations" and "runs", and a key it leaves out
  keeps the value it has while the count is absent, as shampoo decodes
  its settings over their defaults (#119): stop = { violations = 1 } is 1
  in the latest 5, and stop = { runs = 1 } is 2 in the latest 1. A size
  under [test-sizes] other than the three, a "max-seconds" that is not a
  positive integer, a count that is not a table, a "violations" or "runs"
  that is not an integer, a count whose "runs" is below 1 or whose
  "violations" is below 1 or above its "runs", a value it keeps included,
  and a [test-sizes] or [time-budget] that is not a table are aoni's own
  failure, as shampoo refuses them, and the change stays in Editing. aoni
  guard edit times the checks it runs as well, counted with these runs,
  as below.

  aoni guard task counts the budget and the stop of each rule it judges,
  as shampoo charges a rule after every judgment (#119: what shampoo has,
  aoni does the same way). A violation is a judgment of "task-failure" or
  "budget". A count is "violations" violations in the latest "runs" runs
  of aoni guard task in the change that judged the rule, the run just
  made included, as shampoo counts a rule's latest runs at a transition.
  A rule writes "budget" and "stop" as one count for every transition it
  guards, or as a table from the transitions it guards to counts, as in
  shampoo; aoni guard task counts the count of task. A violation that
  brings the count to the stop, or any violation under a budget of 0
  violations, moves the change to Stuck, whatever the other checks and
  judges decided, as the time budget does: aoni guard task names the
  rule, its budget and Stuck on stderr, and exits 1, or 2 when a check or
  a judge misbehaved. A violation that brings the count to a budget above
  0 names the rule and its budget on stderr and moves nothing, as shampoo
  reports a budget burnt. A judgment of "budget" is a violation, but not a
  failed run: it sends nothing back, as shampoo's fails no transition, so
  the run moves the change to AgentReview when nothing else holds it.
  aoni counts a rule at task only when its budget or its stop gives a
  count for task, and the other then has shampoo's default at task: a
  budget of 2 in the latest 20 and a stop of 2 in the latest 5. The
  violations of a rule that gives neither count only among the failed
  runs, as they did before. shampoo would count every rule at its
  defaults, but a stop of 2 in the latest 5 would move the change to
  Stuck at the second failed run, before the failed runs reach their own
  limit of 3, and "A judge sending the work back or misbehaving counts as
  a failed run" would no longer hold; the defaults stay shampoo's (#72),
  and a rule that writes a count is counted as shampoo counts it.

  A judgment of "workflow-failure" is a workflow failure of its rule.
  Once .shampoo/settings.toml has [workflow-failure], aoni guard task
  counts the workflow failures of each rule it judges in its latest runs,
  apart from the rule's violations, as shampoo counts them by rule: "stop"
  under [workflow-failure], 2 in the latest 5 while absent, moves the
  change to Stuck once reached, naming the rule, its workflow failures
  and Stuck on stderr, and aoni guard task exits 2; "budget", 2 in the
  latest 20 while absent, names the rule and its workflow-failure budget
  on stderr once reached, and moves nothing. Without [workflow-failure]
  the workflow failures count only among the failed runs, for the same
  reason as a rule's counts. aoni reads [workflow-failure] from the
  working tree when a run judges a workflow failure, as it reads
  [time-budget]: its counts in the same shapes, a key a count leaves out
  keeping the value it has while the count is absent, and the same
  shapes, or a [workflow-failure] that is not a table, are aoni's own
  failure, and the change stays in Editing.

  A rule that writes "exceptions" names the file its check writes its
  exceptions to, one per line, and their "limit", 3 while absent, as in
  shampoo. aoni guard task removes the file before the check runs and
  counts its lines that are not empty after, so a file left from before
  is not counted. More exceptions than the limit move the change to
  Stuck, whatever the checks and judges decided, naming the rule, its
  exceptions and Stuck on stderr, and aoni guard task exits 1, or 2 when
  a check or a judge misbehaved; shampoo sends the work to repair the
  harness, and aoni has no state for it. A file the check did not write
  makes the judgment of the rule a workflow failure, as in shampoo: aoni
  guard task names the rule and the file on stderr and exits 2.

  Each count is its own, so a run is counted once in each that holds it,
  as shampoo charges it: a task failure is a failed run and a violation
  of its rule, a workflow failure a failed run and a workflow failure of
  its rule, a judgment of "budget" a violation alone, and a run over the
  time of its size an overrun alone. A run that reaches several limits
  moves the change to Stuck once. A check that no rule points to runs,
  and a failure of it counts among the failed runs, as before, though
  shampoo does not run it: it belongs to no rule, so no rule's count
  holds it. The cost check, the check that "cost-check" under
  [state-machine.workflow-review] of .shampoo/settings.toml names, does
  not run: it judges a merged change, and aoni next runs it once the
  change is merged (measure.feature). aoni guard task reads "cost-check"
  from the working tree when .shampoo/checks/ holds a check that no rule
  points to, as aoni next reads it, and a value aoni next cannot read is
  its own failure, told to the human with exit 2, and the change stays in
  Editing. A rule's counts are those of the time budget in their window:
  aoni counts them from the ledger of the change, they start again with
  the direction of the human recorded in Stuck, and a run moving the
  change to AgentReview leaves them, as shampoo's do. aoni reads a rule's
  counts and exceptions with the rule, as shampoo does: a count that is
  not a table of "violations" and "runs" alone, both integers, a "runs"
  below 1, a "violations" above its "runs" or below 0 for a budget and 1
  for a stop, a transition the rule does not guard, an "exceptions" that
  is not a table or has no "file", a file that is empty, absolute or
  outside the repository, and a limit below 0 make the rule malformed,
  told to the human with exit 2, and the change stays in Editing.

  aoni guard edit runs the checks on every edit, as shampoo guard edit
  does, for the hook that runs after every tool call. In Editing it judges
  the rules whose transitions include edit and, with paths, only when one
  of them covers what changed, matched as aoni guard task matches them; a
  check that no rule points to does not run on an edit, unless a check
  that runs needs it. What changed is the working tree, untracked files
  included, against the tree of the last edit check that passed, or
  against the commit at HEAD before any passed: committed work is checked
  when the work is declared done. With nothing changed it runs no check. A
  tree unchanged since a failed edit check gets the same report again
  without running the check. It reports as aoni guard task does: exit 0
  on pass, 1 with the violation on stderr for the agent, and 2 when a
  check misbehaves, for the human; stdout is empty. An edit check is not
  counted among the failed runs, as shampoo charges the violations at edit
  only to the rules' budgets at edit.
  Outside Editing, and on a branch that holds no change, aoni guard edit
  runs no check, prints nothing and exits 0, since shampoo's edit hook
  never refuses a tool call for the phase of the work.
  aoni guard edit reaches no network, as docs/requirements.md asks of the
  edit hook: it runs no gh, whatever the state of the change, even on a
  branch with an open pull request, whose state aoni next reads with gh.

  aoni guard edit counts the budget and the stop of each rule it judges
  at edit, as aoni guard task counts them at task and as shampoo charges
  a rule at every transition it guards (#119: what shampoo has, aoni does
  the same way). A violation is a judgment of "task-failure" or "budget",
  counted in the latest runs of aoni guard edit in the change that judged
  the rule, apart from those of aoni guard task, as shampoo counts a
  rule's violations by transition: a violation at edit is feedback in the
  middle of the work, one at task work declared done that is not. aoni
  counts a rule at edit only when its budget or its stop gives a count
  for edit, one count for every transition it guards or one under edit,
  and the other then has shampoo's default at edit: a budget of 10 in the
  latest 20 and a stop of 8 in the latest 10. A rule that gives neither
  is not counted at edit, as at task. A violation that brings the count
  to the stop, or any violation under a budget of 0 violations, moves the
  change to Stuck, though an edit check otherwise moves nothing: aoni
  guard edit names the rule, its budget and Stuck on stderr, and exits 1,
  or 2 when a check misbehaved. shampoo's edit hook blocks the agent on
  the same stop and sends the work to harness repair, counted among the
  repairs of the task as a stop at task is; aoni has no state to repair
  the harness in, as for the stop at task, so a human decides
  (docs/design.md §4.3: "Editing --> Stuck: budget exceeded"), and no
  later edit is checked until then. A violation that brings the count to
  a budget above 0 names the rule and its budget on stderr and moves
  nothing. A tree unchanged since a failed edit check gets the same
  report without being counted again: its violations were counted once,
  by the run that checked it, as shampoo answers a tree it has judged
  from its last attempt without charging the rules again; the work has
  not changed since, and counting each tool call that changes nothing
  would reach the stop without any new violation. The counts at edit
  start again with the direction of the human recorded in Stuck, and a
  run of aoni guard task moving the change to AgentReview leaves them, as
  the counts at task.

  Once .shampoo/settings.toml has [workflow-failure], aoni guard edit
  counts the workflow failures of each rule it judges at edit, as aoni
  guard task counts them at task and as shampoo charges a rule's workflow
  failures at every transition (#119: what shampoo has, aoni does the
  same way): a misbehaving edit check is a workflow failure of its rule.
  [workflow-failure] is read, counted and reported as at task, its stop
  moving the change to Stuck with exit 2. A rule's workflow failures are
  counted in one window, its latest runs of aoni guard edit and aoni
  guard task together, as shampoo counts a rule's workflow failures at
  any transition though it counts its violations by transition: a
  violation is the work's, judged by what each transition asks of it,
  while a workflow failure is the harness's, the same broken check or
  judge whichever command runs it. Without [workflow-failure], a workflow
  failure at edit counts nowhere, as an edit check is not counted among
  the failed runs. A tree unchanged since a misbehaving edit check gets
  the same report, with exit 2, without running the check and without
  being counted again, as a tree unchanged since a failed one does and as
  shampoo answers a tree it has judged from its last attempt whatever it
  decided: aoni guard edit runs after every tool call, and counting each
  call that changes nothing would reach the stop of [workflow-failure]
  without any new run of the harness. The window starts again with the
  direction of the human recorded in Stuck, whichever of aoni guard edit
  and aoni guard task moved the change there, as a rule's other counts at
  task and at edit start again with it: the human has looked at the
  harness and directed the work, so the failures before the direction
  would send the change back to Stuck on its next workflow failure.

  aoni guard edit counts the exceptions of each rule it judges at edit,
  as aoni guard task counts them at task and as shampoo's judgment counts
  them at every transition (#119: what shampoo has, aoni does the same
  way). It removes the exceptions file before the check runs and counts
  its lines that are not empty after, so a file left from before is not
  counted. More exceptions than the limit move the change to Stuck,
  though an edit check otherwise moves nothing, naming the rule, its
  exceptions and Stuck on stderr: aoni guard edit exits 1, or 2 when a
  check misbehaved, as at the stop of a rule at edit. shampoo blocks the
  agent and sends the work to repair the harness, and aoni has no state
  for it, as at task. A file the check did not write makes the judgment
  of the rule a workflow failure, as at task: aoni guard edit names the
  rule and the file on stderr and exits 2, and once
  .shampoo/settings.toml has [workflow-failure], the failure is counted
  in its window, as any workflow failure of a rule at edit. An edit check
  that writes more exceptions than the limit does not pass, even when
  every check and judge passed: shampoo records no passed tree for a run
  over a limit, so the next edit is checked against the last edit check
  that passed, and exceptions still over the limit are counted again
  however little the edit touches. A tree unchanged since such an edit
  check gets the same report, the exceptions included, with the same
  exit, 1, or 2 when a check misbehaved, without running the check and
  without moving the change to Stuck again, as a tree unchanged since a
  failed or misbehaving edit check is answered and as shampoo answers a
  tree it has judged from its last attempt whatever it decided: aoni
  guard edit runs after every tool call, so once the human has directed
  the work, the first call that changes nothing would otherwise send the
  change back to Stuck before the agent could act on the direction.

  aoni guard edit counts the time budget of each check it runs, as aoni
  guard task counts it and as shampoo charges a check's time budget after
  every run of the check, at edit as at task (#119: what shampoo has,
  aoni does the same way). A run of aoni guard edit records, for each
  check with a size it ran, whether the check ran over the time of its
  size, in the same record of timed runs as aoni guard task, not in the
  record of its rules' judgments: a check runs once in a run however many
  rules point to it, and shampoo counts its time once in a run though it
  writes the time beside the judgment of each rule. A check's overruns
  are counted in one window, its latest runs of aoni guard edit and aoni
  guard task together, as shampoo counts a check's latest runs at any
  transition: the time of a check is the harness's, the same check
  whichever command runs it, as a rule's workflow failures are counted in
  one window. [test-sizes] and [time-budget] are read, counted and
  reported as at task, and the window starts again with the direction of
  the human recorded in Stuck, whichever of aoni guard edit and aoni
  guard task moved the change there. A run reaching the stop moves the
  change to Stuck, though an edit check otherwise moves nothing, naming
  the check, its time budget and Stuck on stderr: aoni guard edit exits
  1, or 2 when a check misbehaved, as at the stop of a rule at edit;
  shampoo blocks the agent and sends the work to repair the harness, and
  aoni has no state for it, as at task. A run reaching the budget names
  the check and its time budget on stderr and moves nothing. A tree
  unchanged since an edit check that did not pass runs no check, so it
  records no timed run, as it counts no rule again. The time of the
  checks enters no measure of the change, at edit as at task: the ledger
  keeps only whether a run of a check went over the time of its size,
  and shampoo, which adds the time of each check to the statistics of a
  merged task, reads none of it in its workflow review, so a measure of
  time would be one shampoo does not have.

  An edit check that reaches a stop, of a rule's violations, of
  [workflow-failure] or of a check's time budget, does not pass, even
  when every check and judge passed, as a judgment of "budget" sends
  nothing back: shampoo records no passed tree for a run that reaches a
  stop, as for a run over the limit of its exceptions (#119: what shampoo
  has, aoni does the same way), so the next edit is checked against the
  last edit check that passed. aoni records the tree as a failed edit
  check, or a misbehaving one when a check misbehaved, with the report of
  the run, the stops it reached included, as shampoo keeps the report of
  its last attempt with the stops in it; the report does not name Stuck,
  as the change is in Editing again before aoni guard edit gives it. A
  tree unchanged since such an edit check gets the same report, with the
  same exit, 1, or 2 when a check misbehaved, without running the check
  and without moving the change to Stuck again, as a tree unchanged since
  an edit check over the limit of its exceptions is answered: once the
  human has directed the work, the first tool call that changes nothing
  would otherwise pass a tree that reached a stop, or send the change
  back to Stuck before the agent could act on the direction.

  A check whose run reaches a stop, of a rule's violations, of
  [workflow-failure], of a rule's exceptions or of its own time budget,
  stops the checks after it, at task as at edit, as shampoo's guard stops
  once a check reaches a stop (#119: what shampoo has, aoni does the same
  way). shampoo's stop sends the work to repair the harness; aoni's moves
  the change to Stuck, as above, where a human decides before the work
  goes on, so the checks after it would decide nothing. Every rule that
  points to the check is judged and counted before the checks stop, so
  stderr names each of them that does not pass, as shampoo judges every
  rule on a check before it stops. A violation within its rule's budget
  and stop, or one that reaches only a budget above 0, is no stop: the
  checks that do not need the check still run.
  The checks that ran give the exit: 1, or 2 when one of them or its
  judge misbehaved. The limit of failed runs is no stop of a check: it counts
  whole runs once they end.

  A check that needs a failed check is skipped, at task as at edit,
  since its result would only repeat that failure, and so is a check
  that needs a skipped one; the checks that do not need the failed one
  still run. A check failed when a judgment of it sends the work back or
  is a workflow failure, so a run that skips a check never passes: a
  judgment of "budget" skips nothing, nor does a check that exits 1 when
  its judge command decides a pass. stderr names each skipped check with
  one failed check that skipped it, the first of them to run; every
  failed check has its own report. After a stop, the checks left are not
  run, and none is named as skipped. A skipped check does not run and
  its rules are not judged, so nothing of it is counted.

  A check that runs only because another needs it, its rules guarding
  other transitions or their paths missing the change, is judged by all
  its rules, since a rule states what the exits of its check mean. They
  are counted as every rule judged in the run is, their exceptions
  included, so a rule that gives no count for the transition of the run
  is not counted at it.

  A check that no rule points to is judged by its exit, at task and at
  edit when another check needs it: exit 1 sends the work back, and any
  code other than 0 and 1 is told to the human. When it fails, the report
  of the failure also warns that no rule is set for the check, as nothing
  states what its exits mean.

  @sha:d432682a392f
  Scenario: On the default branch there is no change to declare done
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:350c981c9a68
  Scenario: On a detached HEAD there is no change to declare done
    Given a git repository on a detached HEAD
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:1be3a3080ba2
  Scenario: Declaring done with no checks configured moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:f270ac369cd1
  Scenario: Declaring done after an approval voided by a commit moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And "farewell.txt" changed and committed on the branch
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:62378aa1cf51
  Scenario: Declaring done with every check passing moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a check "test" that exits 0
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:27778a4925ba
  Scenario: A failing check keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "lint"
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:d2a14600ba47
  Scenario: A failing check among passing ones keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a check "test" that prints "1 failed" and exits 1
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "test"
    And stderr contains "1 failed"
    And "aoni next" still reports the state "Editing"

  @sha:bc946c51b1f3
  Scenario Outline: A misbehaving check is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits <code>
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "lint"
    And "aoni next" still reports the state "Editing"

    Examples:
      | code |
      | 2    |
      | 3    |

  @sha:1b707f2c5038
  Scenario: Declaring done in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:b149c9958ec8
  Scenario: Declaring done in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:ce3ae15e3090
  Scenario: Declaring done again in AgentReview leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"

  @sha:a3495fab47df
  Scenario Outline: A malformed check configuration is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" whose configuration <malformation>
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "lint"
    And "aoni next" still reports the state "Editing"

    Examples:
      | malformation                    |
      | is not TOML                     |
      | has no command                  |
      | has an empty command            |
      | has a command of the wrong type |

  @sha:9d3882f39df6
  Scenario Outline: A check command runs through a shell with its arguments
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" whose command is "<command>"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "lint"
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

    Examples:
      | command                      |
      | echo found TODO; exit 1      |
      | echo 'found TODO' && false   |
      | echo found TODO >&2; exit 1  |

  @sha:5b7112bfba57
  Scenario Outline: A check whose command cannot be run is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" whose command <problem>
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "lint"
    And "aoni next" still reports the state "Editing"

    Examples:
      | problem           |
      | does not exist    |
      | is not executable |

  @sha:a84c281199c9
  Scenario: Declaring done from a subdirectory runs the checks from the root of the repository
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1 when run from the root of the repository
    When the agent runs "aoni guard task" from a subdirectory of the repository
    Then the exit code is 1
    And stdout is empty
    And stderr contains "lint"
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:3a3f31806929
  Scenario: A check exiting 1 for a review requirement rule that does not apply moves the change to AgentReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that does not apply committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:6ffe0f307ffe
  Scenario Outline: A misbehaving check of a review requirement rule is told to the human and keeps the change in Editing
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" whose check exits <code> committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "dependency-updates"
    And "aoni next" still reports the state "Editing"

    Examples:
      | code |
      | 2    |
      | 3    |

  @sha:6e23b8fc7e92
  Scenario: A check exiting 0 for a review requirement rule that applies moves the change to AgentReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:92438b2d490a
  Scenario: A rule guarding task whose check fails keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint"
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:d6f0960a7edc
  Scenario: The check of a rule guarding another transition does not run when the work is declared done
    Given a git repository on the branch "add-greeting"
    And a check "lint" that records that it ran
    And a rule "lint" guarding task with check "lint"
    And a check "commit-message" that records that it ran
    And a rule "commit-message" guarding pr with check "commit-message"
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And the check "lint" has run once
    And the check "commit-message" has not run

  @sha:d39a2d594242
  Scenario: The cost check does not run when the work is declared done
    Given a git repository on the branch "add-greeting"
    And a check "lint" that records that it ran
    And a check "costly" that records that it ran
    And a settings file committed on the branch with
      """
      [state-machine.workflow-review]
      cost-check = "costly"
      """
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And the check "lint" has run once
    And the check "costly" has not run

  @sha:6f7a75206d5c
  Scenario Outline: A cost check aoni cannot read is its own failure when the work is declared done
    Given a git repository on the branch "add-greeting"
    And a check "costly" that records that it ran
    And a settings file committed on the branch with the line <line>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "<said>"
    And "aoni next" still reports the state "Editing"

    Examples:
      | line                                                 | said            |
      | state-machine.workflow-review.cost-check = 1         | cost-check      |
      | state-machine.workflow-review.cost-check = ""        | cost-check      |
      | state-machine.workflow-review.cost-check = "missing" | cost-check      |
      | state-machine.workflow-review = 3                    | workflow-review |
      | [state-machine.workflow-review                       | settings.toml   |

  @sha:33631d2153dd
  Scenario: The check of a rule whose paths miss the change does not run when the work is declared done
    Given a git repository on the branch "add-greeting"
    And a check "lint" that records that it ran
    And a rule "lint" guarding task for paths "**.go" with check "lint"
    And a check "spelling" that records that it ran
    And a rule "spelling" guarding task for paths "**.md" with check "spelling"
    And "README.md" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And the check "spelling" has run once
    And the check "lint" has not run

  @sha:0bd21bd94590
  Scenario Outline: A rule whose paths cover the change is checked when the work is declared done
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "lint" guarding task for paths "**.go" with check "lint"
    And "<file>" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

    Examples:
      | file                    |
      | main.go                 |
      | internal/change/rule.go |

  @sha:963f7a2c68d2
  Scenario: The check of a rule whose paths cover a change committed on the branch runs when the work is declared done
    Given a git repository on the branch "add-greeting"
    And a check "lint" that records that it ran
    And a rule "lint" guarding task for paths "**.go" with check "lint"
    And a check "spelling" that records that it ran
    And a rule "spelling" guarding task for paths "**.md" with check "spelling"
    And "main.go" changed in the working tree
    And the working tree committed on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And the check "lint" has run once
    And the check "spelling" has not run

  @sha:94259a699bd1
  Scenario: The check of a rule whose single star path misses a change in a directory does not run when the work is declared done
    Given a git repository on the branch "add-greeting"
    And a check "lint" that records that it ran
    And a rule "lint" guarding task for paths "*.go" with check "lint"
    And a check "vet" that records that it ran
    And a rule "vet" guarding task for paths "**.go" with check "vet"
    And "internal/x.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And the check "vet" has run once
    And the check "lint" has not run

  @sha:8cba6a883fab
  Scenario: The check of a rule without paths runs when the work is declared done with a change
    Given a git repository with "README.md" committed on the branch "master"
    And a check "test" that records that it ran
    And a rule "regressions" guarding task with check "test"
    And the working tree committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And the check "test" has run once

  @sha:5b5c380670d5
  Scenario: The check of a rule without paths does not run when the work is declared done with nothing changed
    Given a git repository with "README.md" committed on the branch "master"
    And a check "test" that records that it ran
    And a rule "regressions" guarding task with check "test"
    And the working tree committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And the check "test" has not run

  @sha:7d55a25de9bf
  Scenario: A judge command deciding a task failure keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge prints "too low" and exits 1
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "too low"
    And "aoni next" still reports the state "Editing"

  @sha:bec39cfe339a
  Scenario: A judge command deciding a pass moves the change to AgentReview whatever its check exits
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 1
    And a rule "coverage" guarding task with check "test" whose judge prints "high enough" and exits 0
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:fe0e544d20d4
  Scenario Outline: A judge command exiting with a code that falls to a workflow failure is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge prints "cannot measure" and exits <code>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "cannot measure"
    And "aoni next" still reports the state "Editing"

    Examples:
      | code |
      | 2    |
      | 3    |

  @sha:bc6bb4512c70
  Scenario: A judge command printing to stderr and exiting with a code that falls to a workflow failure is told to the human with what it printed
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge prints "cannot measure" to stderr and exits 2
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "cannot measure"
    And "aoni next" still reports the state "Editing"

  @sha:9aa309d4e0de
  Scenario: A judge command exiting with a code mapped to a workflow failure is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge exits 3 mapped to "workflow-failure" while other codes are "task-failure"
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "coverage"
    And "aoni next" still reports the state "Editing"

  @sha:499cee9cb559
  Scenario Outline: A judge command that cannot be run is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge command <problem>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "coverage"
    And "aoni next" still reports the state "Editing"

    Examples:
      | problem           |
      | does not exist    |
      | is not executable |

  @sha:e838b1bcaeb7
  Scenario: A judge command killed by a signal is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge prints "cannot measure" and is killed by a signal
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "cannot measure"
    And "aoni next" still reports the state "Editing"

  @sha:92a9f10dd5a7
  Scenario: A check judged a charge to its rule's budget moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 3
    And a rule "coverage" guarding task with check "test" judging exit 3 as a charge to its budget
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:02a69cf4d847
  Scenario Outline: A rule's first violation at task moves the change to Stuck under a budget of none or a stop of one
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint" and <counts>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "found TODO"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | counts                                           |
      | budget = { violations = 0, runs = 1 }            |
      | budget = { task = { violations = 0, runs = 1 } } |
      | stop = { violations = 1, runs = 1 }              |
      | stop = { task = { violations = 1, runs = 1 } }   |

  @sha:e8be4c564640
  Scenario: A check that does not write the exceptions file of its rule is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint" and exceptions = { file = "out/exceptions/lint.txt", limit = 0 }
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "out/exceptions/lint.txt"
    And "aoni next" still reports the state "Editing"

  @sha:9e08805ceedc
  Scenario: A rule without a check runs nothing when the work is declared done
    Given a git repository on the branch "add-greeting"
    And a rule "black-box" without a check
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:42757a4b9d27
  Scenario: A check runs after the checks it needs
    Given a git repository on the branch "add-greeting"
    And a check "build" that records that it ran
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding task with check "acceptance"
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And the checks ran in the order "build", "acceptance"

  @sha:a98a602fb9e3
  Scenario: Rules pointing to the same check share one run
    Given a git repository on the branch "add-greeting"
    And a check "lint" that records that it ran
    And a rule "lint" guarding task with check "lint"
    And a rule "mocks" guarding task with check "lint"
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And the check "lint" has run once

  @skip
  @sha:ef37bc7143ea
  Scenario Outline: A violation within its budget does not stop the checks that do not need its check
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <transition> with check "build" and budget = { violations = 2, runs = 20 }
    And a check "lint" that records that it ran
    And a rule "no-todo" guarding <transition> with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And the check "lint" has run once
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:86719f5da700
  Scenario Outline: A violation exceeding a zero budget stops the checks after it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <transition> with check "build" and budget = { violations = 0, runs = 1 }
    And a check "lint" that records that it ran
    And a rule "no-todo" guarding <transition> with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And stderr contains "compiles"
    And stderr contains "Stuck"
    And the check "lint" has not run
    And "aoni next" reports the state "Stuck"

    Examples:
      | transition |
      | task       |
      | edit       |

  @sha:241dcde19cec
  Scenario Outline: Every rule on a check is judged before stopping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "exacting" guarding <transition> with check "lint" and budget = { violations = 0, runs = 1 }
    And a rule "lenient" guarding <transition> with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And stderr contains "exacting"
    And stderr contains "lenient"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:695b8843b855
  Scenario Outline: A check reaching a stop other than its rule's violations stops the checks after it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" whose run reaches the stop of <stop> under a rule "compiles" guarding <transition>
    And a check "lint" that records that it ran
    And a rule "no-todo" guarding <transition> with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is <exit>
    And stderr contains "<reported>"
    And stderr contains "Stuck"
    And the check "lint" has not run
    And "aoni next" reports the state "Stuck"

    Examples:
      | stop               | transition | exit | reported    |
      | [workflow-failure] | task       | 2    | compiles    |
      | [workflow-failure] | edit       | 2    | compiles    |
      | its exceptions     | task       | 1    | exceptions  |
      | its exceptions     | edit       | 1    | exceptions  |
      | its time budget    | task       | 1    | time budget |
      | its time budget    | edit       | 1    | time budget |

  @skip
  @sha:dc7e8973670c
  Scenario Outline: A violation reaching only a budget above 0 does not stop the checks that do not need its check
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <transition> with check "build" and budget = { violations = 1, runs = 20 }
    And a check "lint" that records that it ran
    And a rule "no-todo" guarding <transition> with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And stderr contains "compiles"
    And stderr contains "budget"
    And the check "lint" has run once
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:6af336b5b1a8
  Scenario: The limit of failed runs does not stop the checks
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding task with check "build"
    And "main.go" changed in the working tree
    And declaring done has failed 3 times
    And a check "lint" that records that it ran
    And a rule "no-todo" guarding task with check "lint"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stderr contains "Stuck"
    And the check "lint" has run once
    And "aoni next" reports the state "Stuck"

  @skip
  @sha:66e15893780d
  Scenario Outline: A check that would misbehave after a stop does not run
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <transition> with check "build" and budget = { violations = 0, runs = 1 }
    And a check "lint" that prints "cannot run" and exits 2
    And a rule "no-todo" guarding <transition> with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And stderr contains "compiles"
    And stderr contains "Stuck"
    And stderr does not contain "cannot run"
    And "aoni next" reports the state "Stuck"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:3f4adfa663b8
  Scenario Outline: A check is skipped when a check it needs fails
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits <exit>
    And a rule "compiles" guarding <transition> with check "build"
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is <code>
    And stdout is empty
    And the check "acceptance" has not run
    And stderr contains "the check "acceptance" is skipped: the check "build" failed"
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition | exit | code |
      | task       | 1    | 1    |
      | task       | 3    | 2    |
      | edit       | 1    | 1    |
      | edit       | 3    | 2    |

  @skip
  @sha:e5e68fabaad6
  Scenario Outline: A check that needs two failed checks is skipped for the first of them to run
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <transition> with check "build"
    And a check "lint" that exits 1
    And a rule "no-todo" guarding <transition> with check "lint"
    And a check "acceptance" that needs both "build" and "lint" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And the check "acceptance" has not run
    And stderr contains "the check "acceptance" is skipped: the check "build" failed"
    And stderr does not contain "is skipped: the check "lint" failed"
    And stderr contains "compiles"
    And stderr contains "no-todo"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:6770a71d915c
  Scenario Outline: A check that needs a passing check and a failed one is skipped for the failed one
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 0
    And a rule "compiles" guarding <transition> with check "build"
    And a check "lint" that exits 1
    And a rule "no-todo" guarding <transition> with check "lint"
    And a check "acceptance" that needs both "build" and "lint" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And the check "acceptance" has not run
    And stderr contains "the check "acceptance" is skipped: the check "lint" failed"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:2a1542e0bc88
  Scenario Outline: A check that needs a skipped check is skipped
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <transition> with check "build"
    And a check "image" that needs "build" and records that it ran
    And a check "acceptance" that needs "image" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And the check "image" has not run
    And the check "acceptance" has not run
    And stderr contains "the check "image" is skipped: the check "build" failed"
    And stderr contains "the check "acceptance" is skipped: the check "build" failed"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:a29e38d23880
  Scenario Outline: The rules of a skipped check are not judged
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <transition> with check "build"
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance" and exceptions = { file = "out/exceptions/acceptance.txt", limit = 0 }
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And the check "acceptance" has not run
    And stderr does not contain "regressions"
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:e14ab96904ff
  Scenario Outline: A failed check that runs only because another needs it is reported by its rules
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that prints "cannot compile" and exits <exit>
    And a rule "compiles" guarding <guarded> with check "build"
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is <code>
    And stdout is empty
    And the check "acceptance" has not run
    And stderr contains "the check "acceptance" is skipped: the check "build" failed"
    And stderr contains "compiles"
    And stderr contains "cannot compile"
    And stderr does not contain "no rule is set"
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition | guarded                | exit | code |
      | task       | edit                   | 1    | 1    |
      | task       | edit                   | 3    | 2    |
      | task       | task for paths "**.md" | 1    | 1    |
      | edit       | task                   | 1    | 1    |
      | edit       | task                   | 3    | 2    |
      | edit       | edit for paths "**.md" | 1    | 1    |

  @skip
  @sha:0e7d4d9f609d
  Scenario Outline: A check that runs only because another needs it does not skip that one when its rules send nothing back
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 3
    And a rule "compiles" guarding <guarded> with check "build" judging exit 3 as a charge to its budget
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 0
    And the check "acceptance" has run once

    Examples:
      | transition | guarded |
      | task       | edit    |
      | edit       | task    |

  @skip
  @sha:419c56bad84d
  Scenario Outline: A rule whose paths miss the change is counted when it judges a check that another needs
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <transition> for paths "**.md" with check "build" judging exit 1 as "task-failure", with budget = { violations = 0, runs = 1 }
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And stderr contains "compiles"
    And stderr contains "Stuck"
    And stderr does not contain "is skipped"
    And the check "acceptance" has not run
    And "aoni next" reports the state "Stuck"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:9fcaa29e02b0
  Scenario Outline: A rule guarding another transition is not counted when it judges a check that another needs
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <guarded> with check "build" and budget = { violations = 0, runs = 1 }
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And stderr contains "compiles"
    And the check "acceptance" has not run
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition | guarded |
      | task       | edit    |
      | edit       | task    |

  @skip
  @sha:05a75dacb55e
  Scenario Outline: A check that another needs is told to the human when it does not write the exceptions file of a rule whose paths miss the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 0
    And a rule "compiles" guarding <transition> for paths "**.md" with check "build" and exceptions = { file = "out/exceptions/build.txt" }
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 2
    And stderr contains "compiles"
    And stderr contains "out/exceptions/build.txt"
    And the check "acceptance" has not run
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:0e0adf16193a
  Scenario Outline: A failed check that no rule points to is reported with a warning that no rule is set for it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits <exit>
    When the agent runs "aoni guard task"
    Then the exit code is <code>
    And stdout is empty
    And stderr contains "found TODO"
    And stderr contains "warning: no rule is set for the check "lint""
    And "aoni next" still reports the state "Editing"

    Examples:
      | exit | code |
      | 1    | 1    |
      | 3    | 2    |

  @skip
  @sha:b208e79cef8f
  Scenario Outline: A failed check that no rule points to and another needs is reported with a warning that no rule is set for it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that prints "cannot compile" and exits <exit>
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is <code>
    And stdout is empty
    And the check "acceptance" has not run
    And stderr contains "the check "acceptance" is skipped: the check "build" failed"
    And stderr contains "cannot compile"
    And stderr contains "warning: no rule is set for the check "build""
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition | exit | code |
      | task       | 1    | 1    |
      | task       | 3    | 2    |
      | edit       | 1    | 1    |
      | edit       | 3    | 2    |

  @skip
  @sha:8c3f31fc7c8f
  Scenario Outline: A passing check that no rule points to gives no warning
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that records that it ran
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 0
    And stderr is empty
    And the checks ran in the order "build", "acceptance"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:3a65b2b7ae6a
  Scenario Outline: A check that exits 1 does not skip the checks that need it when its judge command decides a pass
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "coverage" guarding <transition> with check "build" whose judge prints "high enough" and exits 0
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 0
    And the check "acceptance" has run once

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:143a1514d50b
  Scenario Outline: A check charging its rule's budget does not skip the checks that need it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 3
    And a rule "compiles" guarding <transition> with check "build" judging exit 3 as a charge to its budget
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 0
    And the check "acceptance" has run once

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:18be17434db1
  Scenario Outline: A check is skipped when a judge command sends back a check it needs
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "test" that exits 0
    And a rule "coverage" guarding <transition> with check "test" whose judge prints "too low" and exits 1
    And a check "acceptance" that needs "test" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard <transition>"
    Then the exit code is 1
    And stderr contains "too low"
    And the check "acceptance" has not run
    And stderr contains "the check "acceptance" is skipped: the check "test" failed"
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition |
      | task       |
      | edit       |

  @sha:802f585bfc05
  Scenario Outline: A check's size with no [test-sizes] leaves the check to run as any other
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1 with size "<size>"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "lint"
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

    Examples:
      | size   |
      | small  |
      | medium |
      | large  |

  @sha:e6def872f2bd
  Scenario: Declaring done reads rules and checks in the shapes of aoni's own .shampoo/
    Given a git repository on the branch "add-greeting"
    And rules and checks in the shapes of aoni's own .shampoo/ whose checks and judges pass
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:3b6ba4d49ae0
  Scenario: A failed run within the budget of failed runs keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And declaring done has failed 2 times
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:acb1f30410fa
  Scenario: A failed run beyond the budget of failed runs moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And declaring done has failed 3 times
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:0bd8e69640a6
  Scenario: A misbehaving check counts as a failed run
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 2
    And declaring done has failed 3 times
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:4876e52e126e
  Scenario Outline: A judge sending the work back or misbehaving counts as a failed run
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge prints "<output>" and exits <judge>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    And declaring done has failed 3 times
    When the agent runs "aoni guard task"
    Then the exit code is <code>
    And stdout is empty
    And stderr contains "<output>"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | output         | judge | code |
      | too low        | 1     | 1    |
      | cannot measure | 2     | 2    |

  @sha:3f9bb4aaa661
  Scenario Outline: The budget of failed runs is 3 while the settings have no max-failed-attempts
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And declaring done has failed <failed> times
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" reports the state "<state>"

    Examples:
      | line                           | failed | state   |
      | [orchestrator]                 | 2      | Editing |
      | [orchestrator]                 | 3      | Stuck   |
      | [state-machine.harness-repair] | 2      | Editing |
      | [state-machine.harness-repair] | 3      | Stuck   |

  @sha:3fee18b0be4a
  Scenario: The budget of failed runs is read from the settings of shampoo
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      merge = "squash"

      [state-machine.harness-repair]
      max-failed-attempts = 1
      """
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And declaring done has failed 1 time
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:79a4e6d54e78
  Scenario Outline: The budget of failed runs is read from the settings in any shape of TOML
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And declaring done has failed 1 time
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | line                                                             |
      | state-machine.harness-repair.max-failed-attempts = 1             |
      | state-machine = { harness-repair = { max-failed-attempts = 1 } } |

  @sha:9b2e84053d56
  Scenario Outline: A budget of failed runs aoni cannot read is its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "harness-repair"
    And "aoni next" still reports the state "Editing"

    Examples:
      | line                                                    |
      | state-machine.harness-repair.max-failed-attempts = -1   |
      | state-machine.harness-repair.max-failed-attempts = 1.5  |
      | state-machine.harness-repair.max-failed-attempts = "3"  |
      | state-machine.harness-repair = 3                        |

  @sha:1f160e80c548
  Scenario: A settings file that is not TOML is aoni's own failure when a run fails
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.harness-repair
      max-failed-attempts = 1
      """
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:9aca4593e100
  Scenario: A run moving the change to AgentReview starts the count of failed runs again
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.harness-repair]
      max-failed-attempts = 1
      """
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And declaring done has failed 1 time
    And a check "lint" that exits 0
    And the work of the change has been declared done
    And the review has found a must finding
    And a check "lint" that prints "found TODO" and exits 1
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:739afae875cb
  Scenario: The direction of the human starts the count of failed runs again
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.harness-repair]
      max-failed-attempts = 1
      """
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And declaring done has failed 2 times
    And the direction of the human has been recorded
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:575df19da8a0
  Scenario: Declaring done in Stuck leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And a check "lint" that exits 0
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "Stuck"
    And "aoni next" still reports the state "Stuck"

  @sha:ec9e5f580f98
  Scenario Outline: A check over the time of its size twice in its latest five runs moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line test-sizes.<size>.max-seconds = 1
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "found TODO" and exits 1 with size "<size>"
    And declaring done has failed 1 time
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | size   |
      | small  |
      | medium |
      | large  |

  @sha:8d3e8f3c5468
  Scenario: A passing check over the stop of its time budget moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "lint"
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:f1719223e574
  Scenario: A check reaching the budget of its time budget is reported and moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      budget = { violations = 1, runs = 20 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And stderr contains "lint"
    And stderr contains "time budget"
    And "aoni next" reports the state "AgentReview"

  @sha:1f5786b2e091
  Scenario: Overruns count among the latest runs of a check whatever runs come between them
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 2, runs = 3 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "found TODO" and exits 1 with size "small"
    And declaring done has failed 1 time
    And a check "lint" that prints "found TODO" and exits 1 with size "small"
    And declaring done has failed 1 time
    And a check "lint" that sleeps 2 seconds, prints "found TODO" and exits 1 with size "small"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:7203aeb96362
  Scenario: The direction of the human starts the count of overruns again
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 2 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    And declaring done has failed 1 time
    And the direction of the human has been recorded
    And a check "lint" that prints "all clean" and exits 0 with size "small"
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:726fc682e78b
  Scenario: A run moving the change to AgentReview leaves the count of overruns
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 2, runs = 2 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    And the work of the change has been declared done
    And the review has found a must finding
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "lint"
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:6b790592ec83
  Scenario: A check without a size is not timed
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [test-sizes.medium]
      max-seconds = 1

      [test-sizes.large]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 1 }
      budget = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty
    And "aoni next" reports the state "AgentReview"

  @sha:92d795ced7fe
  Scenario: A misbehaving check reaching the stop of its time budget moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "cannot run" and exits 2 with size "small"
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:1defe036e73c
  Scenario: A misbehaving judge in a run reaching the stop of a time budget moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 1 }
      """
    And a check "test" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    And a rule "coverage" guarding task with check "test" whose judge prints "cannot measure" and exits 2
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "cannot measure"
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:d955505595ac
  Scenario Outline: A key a count of the time budget leaves out keeps the value it has while the count is absent
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = <count>
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    When the agent runs "aoni guard task"
    Then the exit code is <code>
    And stdout is empty
    And "aoni next" reports the state "<state>"

    Examples:
      | count              | code | state       |
      | { violations = 1 } | 1    | Stuck       |
      | { runs = 5 }       | 0    | AgentReview |

  @sha:2c843da3e428
  Scenario Outline: A check of a size aoni cannot time is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" whose configuration <malformation>
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "lint"
    And "aoni next" still reports the state "Editing"

    Examples:
      | malformation                                 |
      | has a size other than small, medium or large |
      | has a size of the wrong type                 |

  @sha:c79322c21acc
  Scenario Outline: A time budget aoni cannot read is its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And a check "lint" that prints "all clean" and exits 0 with size "small"
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "<table>"
    And "aoni next" still reports the state "Editing"

    Examples:
      | line                                               | table       |
      | test-sizes.small.max-seconds = 0                   | test-sizes  |
      | test-sizes.small.max-seconds = 1.5                 | test-sizes  |
      | test-sizes.tiny.max-seconds = 1                    | test-sizes  |
      | test-sizes = 3                                     | test-sizes  |
      | time-budget.stop = { violations = 0, runs = 5 }    | time-budget |
      | time-budget.stop = { violations = 6, runs = 5 }    | time-budget |
      | time-budget.budget = { violations = 1, runs = 0 }  | time-budget |
      | time-budget = 3                                    | time-budget |
      | time-budget.stop = 3                               | time-budget |
      | time-budget.stop = { violations = "1", runs = 5 }  | time-budget |
      | time-budget.stop = { runs = 1 }                    | time-budget |

  @sha:f359c6952e18
  Scenario: A rule that gives neither budget nor stop leaves its violations to the budget of failed runs
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint"
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    And declaring done has failed 2 times
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:ef5b09f2fe7d
  Scenario Outline: A rule that gives only its budget at task stops at 2 violations in its latest 5 runs
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint" and <counts>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    And declaring done has failed 1 time
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | counts                                            |
      | budget = { violations = 5, runs = 20 }            |
      | budget = { task = { violations = 5, runs = 20 } } |

  @sha:dcc2505f8675
  Scenario Outline: A rule that gives only its stop at task reports its budget at 2 violations in its latest 20 runs
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint" and <counts>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    And declaring done has failed 1 time
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "budget"
    And "aoni next" still reports the state "Editing"

    Examples:
      | counts                                          |
      | stop = { violations = 5, runs = 20 }            |
      | stop = { task = { violations = 5, runs = 20 } } |

  @sha:10c04fd59992
  Scenario: A rule whose counts are a table without task leaves its violations to the budget of failed runs
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task and pr with check "lint" and stop = { pr = { violations = 1, runs = 1 } }
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    And declaring done has failed 1 time
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:c6ba1e405989
  Scenario: A check judged a charge to its rule's budget reaching the budget is reported and moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 3
    And a rule "coverage" guarding task with check "test" judging exit 3 as a charge to its budget, with budget = { violations = 1, runs = 20 }
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "budget"
    And "aoni next" reports the state "AgentReview"

  @sha:17b7724c16a9
  Scenario: A check judged a charge to its rule's budget reaching the stop moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a check "test" that exits 3
    And a rule "coverage" guarding task with check "test" judging exit 3 as a charge to its budget, with stop = { violations = 1, runs = 1 }
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:d7db1440c522
  Scenario: A run moving the change to AgentReview leaves the count of a rule's violations
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint" and stop = { violations = 2, runs = 3 }
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    And declaring done has failed 1 time
    And a check "lint" that exits 0
    And the work of the change has been declared done
    And the review has found a must finding
    And a check "lint" that prints "found TODO" and exits 1
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:95a28e7e432c
  Scenario: The direction of the human starts the count of a rule's violations again
    Given a git repository on the branch "add-greeting"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task with check "lint" and stop = { violations = 2, runs = 5 }
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    And declaring done has failed 2 times
    And the direction of the human has been recorded
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "found TODO"
    And "aoni next" reports the state "Editing"

  @sha:ce1d9bfe4d14
  Scenario: A rule's workflow failure reaching the stop of [workflow-failure] moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 1, runs = 1 }
      """
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge prints "cannot measure" and exits 2
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "cannot measure"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:5a62c842e643
  Scenario: A rule's workflow failure reaching the budget of [workflow-failure] is reported and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      budget = { violations = 1, runs = 20 }
      """
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge prints "cannot measure" and exits 2
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "budget"
    And "aoni next" still reports the state "Editing"

  @sha:60e6992ec0d8
  Scenario Outline: A [workflow-failure] that leaves out its stop stops a rule at 2 workflow failures in its latest 5 runs
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge prints "cannot measure" and exits 2
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    And declaring done has failed 1 time
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | line                                                    |
      | [workflow-failure]                                      |
      | workflow-failure.budget = { violations = 5, runs = 20 } |
      | workflow-failure.stop = { runs = 5 }                    |

  @sha:2abc42df7999
  Scenario Outline: A [workflow-failure] aoni cannot read is its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And a check "test" that exits 0
    And a rule "coverage" guarding task with check "test" whose judge prints "cannot measure" and exits 2
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "[workflow-failure]"
    And "aoni next" still reports the state "Editing"

    Examples:
      | line                                                    |
      | workflow-failure = 3                                    |
      | workflow-failure.stop = 3                               |
      | workflow-failure.stop = { violations = 0, runs = 5 }    |
      | workflow-failure.stop = { violations = 6, runs = 5 }    |
      | workflow-failure.budget = { violations = 1, runs = 0 }  |
      | workflow-failure.stop = { violations = "1", runs = 5 }  |
      | workflow-failure.stop = { runs = 1 }                    |

  @sha:63d6f6c9695a
  Scenario Outline: A check writing more exceptions than its rule's limit moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a check "lint" that writes <lines> lines to "out/exceptions/lint.txt" and exits 0
    And a rule "linter" guarding task with check "lint" and <exceptions>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "linter"
    And stderr contains "exceptions"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | lines | exceptions                                                   |
      | 4     | exceptions = { file = "out/exceptions/lint.txt" }            |
      | 1     | exceptions = { file = "out/exceptions/lint.txt", limit = 0 } |

  @sha:7ae4b4389269
  Scenario Outline: A check writing exceptions within its rule's limit moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And a check "lint" that writes <lines> lines to "out/exceptions/lint.txt" and exits 0
    And a rule "linter" guarding task with check "lint" and <exceptions>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

    Examples:
      | lines | exceptions                                                   |
      | 3     | exceptions = { file = "out/exceptions/lint.txt" }            |
      | 0     | exceptions = { file = "out/exceptions/lint.txt", limit = 0 } |

  @sha:0f21fae628cc
  Scenario: The empty lines of an exceptions file are not counted
    Given a git repository on the branch "add-greeting"
    And a check "lint" that writes 3 lines and 2 empty lines to "out/exceptions/lint.txt" and exits 0
    And a rule "linter" guarding task with check "lint" and exceptions = { file = "out/exceptions/lint.txt" }
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @sha:26b8c22fcbaa
  Scenario: An exceptions file left from before the check is not counted for it
    Given a git repository on the branch "add-greeting"
    And a check "lint" that exits 0
    And a rule "linter" guarding task with check "lint" and exceptions = { file = "out/exceptions/lint.txt" }
    And "out/exceptions/lint.txt" holds 1 line in the working tree
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "linter"
    And stderr contains "out/exceptions/lint.txt"
    And "aoni next" still reports the state "Editing"

  @sha:92dabf2b94a7
  Scenario Outline: A rule's counts or exceptions aoni cannot read are told to the human and keep the change in Editing
    Given a git repository on the branch "add-greeting"
    And a check "lint" that exits 0
    And a rule "no-todo" guarding task with check "lint" and <counts>
    And "main.go" changed in the working tree
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "no-todo"
    And "aoni next" still reports the state "Editing"

    Examples:
      | counts                                                        |
      | budget = 3                                                    |
      | budget = { violations = -1, runs = 20 }                       |
      | budget = { violations = 21, runs = 20 }                       |
      | budget = { violations = 1 }                                   |
      | budget = { violations = 1, runs = 20, window = 5 }            |
      | stop = { violations = 0, runs = 5 }                           |
      | stop = { violations = 1, runs = 0 }                           |
      | stop = { violations = "1", runs = 5 }                         |
      | stop = { task = 3 }                                           |
      | stop = { edit = { violations = 1, runs = 1 } }                |
      | exceptions = 3                                                |
      | exceptions = { limit = 3 }                                    |
      | exceptions = { file = "" }                                    |
      | exceptions = { file = "/tmp/lint.txt" }                       |
      | exceptions = { file = "../lint.txt" }                         |
      | exceptions = { file = "out/exceptions/lint.txt", limit = -1 } |

  @sha:0761fb29150d
  Scenario: Only the checks of rules guarding edit run on an edit
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And a check "test" that records that it ran
    And a rule "test" guarding task with check "test"
    And a check "format" that records that it ran
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And the check "lint" has run once
    And "aoni next" still reports the state "Editing"

  @sha:cb5bd07e0515
  Scenario: The check of a rule whose paths miss the edit does not run
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit for paths "**.go" with check "lint"
    And a check "spelling" that records that it ran
    And a rule "spelling" guarding edit for paths "**.md" with check "spelling"
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And the check "spelling" has run once

  @sha:d4d9ceb816f1
  Scenario: A failing edit check sends the work back to the agent
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:38a9af088cac
  Scenario Outline: A failing or misbehaving edit check is not counted as a failed run
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits <exit>
    And a rule "lint" guarding edit with check "lint"
    And a check "test" that prints "1 failed" and exits 1
    And declaring done has failed 3 times
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is <code>
    And stdout is empty
    And stderr contains "lint"
    And "aoni next" still reports the state "Editing"

    Examples:
      | exit | code |
      | 1    | 1    |
      | 2    | 2    |

  @sha:3886c8b4fac6
  Scenario: An edit is checked on what changed since the last edit check that passed
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit for paths "**.go" with check "lint"
    And "main.go" changed in the working tree
    And the edit checks have passed
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And the check "lint" has run once

  @sha:fc1e5b1026c3
  Scenario: A change committed before any edit check passed is not checked on an edit
    Given a git repository with "README.md" committed on the branch "master"
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And the working tree committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "main.go" changed and committed on the branch
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And the check "lint" has not run

  @sha:1ec220b05e42
  Scenario: A tree unchanged since a failed edit check gets the same report without running the check
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that records that it ran, prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    And the edit checks have failed
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And the check "lint" has run once

  @sha:1ab052c002d7
  Scenario: An edit in PR runs no check without running gh
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty
    And the check "lint" has not run
    And aoni has run no "gh"

  @sha:2605717b4367
  Scenario: An edit in Editing with an open pull request is checked without running gh
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "farewell.txt" changed and committed on the branch
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And the check "lint" has run once
    And aoni has run no "gh"

  @sha:935ec9a60845
  Scenario Outline: A rule's first violation at edit moves the change to Stuck under a budget of none or a stop of one
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and <counts>
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "found TODO"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | counts                                           |
      | budget = { violations = 0, runs = 1 }            |
      | budget = { edit = { violations = 0, runs = 1 } } |
      | stop = { violations = 1, runs = 1 }              |
      | stop = { edit = { violations = 1, runs = 1 } }   |

  @sha:9da0254f1858
  Scenario: A rule's violation at edit reaching its budget is reported and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and budget = { violations = 1, runs = 20 }
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "found TODO"
    And stderr contains "budget"
    And "aoni next" still reports the state "Editing"

  @sha:d52c8c87d258
  Scenario Outline: A rule that gives only its budget at edit stops at 8 violations in its latest 10 runs
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and <counts>
    And the edit checks have failed on 7 edits
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | counts                                             |
      | budget = { violations = 10, runs = 20 }            |
      | budget = { edit = { violations = 10, runs = 20 } } |

  @sha:c835608a596b
  Scenario Outline: A rule that gives only its stop at edit reports its budget at 10 violations in its latest 20 runs
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and <counts>
    And the edit checks have failed on 9 edits
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "budget"
    And "aoni next" still reports the state "Editing"

    Examples:
      | counts                                           |
      | stop = { violations = 20, runs = 20 }            |
      | stop = { edit = { violations = 20, runs = 20 } } |

  @sha:5d424b489a10
  Scenario: An edit check judged a charge to its rule's budget reaching the stop moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "coverage" guarding edit with check "test" judging exit 3 as a charge to its budget, with stop = { violations = 1, runs = 1 }
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:4afaf7476e22
  Scenario: A tree unchanged since a failed edit check is not counted again
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and stop = { violations = 2, runs = 5 }
    And "main.go" changed in the working tree
    And the edit checks have failed
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:1cfdfbcfb8e9
  Scenario: The violations of a rule at task are not counted at edit
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task and edit with check "lint" and stop = { violations = 2, runs = 5 }
    And "main.go" changed in the working tree
    And declaring done has failed 1 time
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:4a2c83c3a090
  Scenario: The violations of a rule at edit are not counted at task
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task and edit with check "lint" and stop = { violations = 2, runs = 5 }
    And "main.go" changed in the working tree
    And the edit checks have failed
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:c7d5d0bcd726
  Scenario: The direction of the human starts the count of a rule's violations at edit again
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and stop = { violations = 2, runs = 5 }
    And the edit checks have failed on 2 edits
    And the direction of the human has been recorded
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" reports the state "Editing"

  @sha:81590f109543
  Scenario: A rule guarding task and edit whose counts give none for edit is not counted at edit
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding task and edit with check "lint" and stop = { task = { violations = 8, runs = 10 } }
    And the edit checks have failed on 7 edits
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:acfbd8850b5e
  Scenario: A rule that gives neither a budget nor a stop is not counted at edit
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint"
    And the edit checks have failed on 7 edits
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And "aoni next" still reports the state "Editing"

  @sha:7e13d7667948
  Scenario: A run moving the change to AgentReview leaves the count of a rule's violations at edit
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and stop = { violations = 2, runs = 5 }
    And the edit checks have failed on 1 edit
    And a check "lint" that exits 0
    And the work of the change has been declared done
    And the review has found a must finding
    And a check "lint" that prints "found TODO" and exits 1
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @skip
  @sha:4089af020965
  Scenario: A rule's stop reached at edit in a run where an edit check misbehaved moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 3
    And a rule "compiles" guarding edit with check "build"
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and stop = { violations = 1, runs = 1 }
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "no-todo"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:4444fc20482b
  Scenario: An edit check's workflow failure reaching the stop of [workflow-failure] moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding edit with check "test"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "tests"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:49cd2d2864f2
  Scenario: An edit check's workflow failure reaching the budget of [workflow-failure] is reported and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      budget = { violations = 1, runs = 20 }
      """
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding edit with check "test"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "tests"
    And stderr contains "budget"
    And "aoni next" still reports the state "Editing"

  @sha:982c1b4e1bac
  Scenario: A [workflow-failure] that leaves out its stop stops a rule at edit at 2 workflow failures in its latest 5 runs
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line [workflow-failure]
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding edit with check "test"
    And the edit checks have misbehaved on 1 edit
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "tests"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:4efd5cc444ae
  Scenario Outline: A [workflow-failure] aoni cannot read is its own failure at edit
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding edit with check "test"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "[workflow-failure]"
    And "aoni next" still reports the state "Editing"

    Examples:
      | line                                                    |
      | workflow-failure = 3                                    |
      | workflow-failure.stop = 3                               |
      | workflow-failure.stop = { violations = 0, runs = 5 }    |
      | workflow-failure.stop = { violations = 6, runs = 5 }    |
      | workflow-failure.budget = { violations = 1, runs = 0 }  |
      | workflow-failure.stop = { violations = "1", runs = 5 }  |
      | workflow-failure.stop = { runs = 1 }                    |

  @sha:7c8c93707102
  Scenario: The workflow failures of a rule at edit are not counted without [workflow-failure]
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding edit with check "test"
    And the edit checks have misbehaved on 2 edits
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "tests"
    And "aoni next" still reports the state "Editing"

  @sha:1dcce47fdc49
  Scenario: A rule's workflow failures at task are counted with those at edit
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 2, runs = 5 }
      """
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding task and edit with check "test"
    And "main.go" changed in the working tree
    And declaring done has failed 1 time
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "tests"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:edcd362c5be2
  Scenario: A rule's workflow failures at edit are counted with those at task
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 2, runs = 5 }
      """
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding task and edit with check "test"
    And "main.go" changed in the working tree
    And the edit checks have misbehaved
    When the agent runs "aoni guard task"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "tests"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:dec9fa1aa7a0
  Scenario: The direction of the human starts the count of a rule's workflow failures at edit again
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 2, runs = 5 }
      """
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding edit with check "test"
    And the edit checks have misbehaved on 2 edits
    And the direction of the human has been recorded
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "tests"
    And "aoni next" reports the state "Editing"

  @sha:41c8ce7f7311
  Scenario: The direction of the human after aoni guard task reaches the stop of [workflow-failure] starts the count at edit again
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 2, runs = 5 }
      """
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding task and edit with check "test"
    And "main.go" changed in the working tree
    And declaring done has failed 2 times
    And the direction of the human has been recorded
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "tests"
    And "aoni next" reports the state "Editing"

  @sha:081e446327ef
  Scenario: A tree unchanged since a misbehaving edit check gets the same report without running the check
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "measure" that records that it ran, prints "cannot measure" and exits 3
    And a rule "coverage" guarding edit with check "measure"
    And "main.go" changed in the working tree
    And the edit checks have misbehaved
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "cannot measure"
    And the check "measure" has run once

  @sha:4c7958f5edbd
  Scenario: A tree unchanged since a misbehaving edit check is not counted again
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 2, runs = 5 }
      """
    And the scope of the change has been agreed
    And a check "test" that exits 3
    And a rule "tests" guarding edit with check "test"
    And "main.go" changed in the working tree
    And the edit checks have misbehaved
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "tests"
    And "aoni next" still reports the state "Editing"

  @sha:b0ee520cf0dc
  Scenario Outline: An edit check reaching a stop does not pass
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "test" that exits <exit>
    And a rule "coverage" guarding edit for paths "**.go" with check "test" judging exit <exit> as "<judgment>", with stop = { violations = 1, runs = 1 }
    And "main.go" changed in the working tree
    And the edit checks have reached a stop
    And the direction of the human has been recorded
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is <code>
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | exit | judgment         | code |
      | 3    | budget           | 1    |
      | 1    | task-failure     | 1    |
      | 3    | workflow-failure | 2    |

  @sha:d66e82537e36
  Scenario Outline: A tree unchanged since an edit check reaching a stop gets the same report without moving the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "test" that records that it ran, prints "lines uncovered" and exits <exit>
    And a rule "coverage" guarding edit with check "test" judging exit <exit> as "<judgment>", with stop = { violations = 1, runs = 1 }
    And "main.go" changed in the working tree
    And the edit checks have reached a stop
    And the direction of the human has been recorded
    When the agent runs "aoni guard edit"
    Then the exit code is <code>
    And stdout is empty
    And stderr contains "coverage"
    And stderr contains "stop"
    And stderr does not contain "Stuck"
    And the check "test" has run once
    And "aoni next" reports the state "Editing"

    Examples:
      | exit | judgment         | code |
      | 3    | budget           | 1    |
      | 1    | task-failure     | 1    |
      | 3    | workflow-failure | 2    |

  @sha:75c144d5406b
  Scenario Outline: An edit check writing more exceptions than its rule's limit moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that writes <lines> lines to "out/exceptions/lint.txt" and exits 0
    And a rule "linter" guarding edit with check "lint" and <exceptions>
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "linter"
    And stderr contains "exceptions"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

    Examples:
      | lines | exceptions                                                   |
      | 4     | exceptions = { file = "out/exceptions/lint.txt" }            |
      | 1     | exceptions = { file = "out/exceptions/lint.txt", limit = 0 } |

  @sha:f0cf33a94861
  Scenario Outline: An edit check writing exceptions within its rule's limit passes
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that writes <lines> lines to "out/exceptions/lint.txt" and exits 0
    And a rule "linter" guarding edit with check "lint" and <exceptions>
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "Editing"

    Examples:
      | lines | exceptions                                                   |
      | 3     | exceptions = { file = "out/exceptions/lint.txt" }            |
      | 0     | exceptions = { file = "out/exceptions/lint.txt", limit = 0 } |

  @sha:45f3bf79b6d0
  Scenario: The empty lines of an exceptions file are not counted at edit
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that writes 3 lines and 2 empty lines to "out/exceptions/lint.txt" and exits 0
    And a rule "linter" guarding edit with check "lint" and exceptions = { file = "out/exceptions/lint.txt" }
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "Editing"

  @sha:d4a9b2432a52
  Scenario: An exceptions file left from before an edit check is not counted for it
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a rule "linter" guarding edit with check "lint" and exceptions = { file = "out/exceptions/lint.txt" }
    And "out/exceptions/lint.txt" holds 1 line in the working tree
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "linter"
    And stderr contains "out/exceptions/lint.txt"
    And "aoni next" still reports the state "Editing"

  @sha:482ae6ad859b
  Scenario: An edit check that does not write the exceptions file of its rule is told to the human and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a rule "linter" guarding edit with check "lint" and exceptions = { file = "out/exceptions/lint.txt", limit = 0 }
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "linter"
    And stderr contains "out/exceptions/lint.txt"
    And "aoni next" still reports the state "Editing"

  @sha:c60ed2371c42
  Scenario: An edit check not writing the exceptions file of its rule reaching the stop of [workflow-failure] moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [workflow-failure]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a rule "linter" guarding edit with check "lint" and exceptions = { file = "out/exceptions/lint.txt" }
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "linter"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:f380931c0fab
  Scenario: A misbehaving edit check writing more exceptions than its rule's limit moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that writes 4 lines to "out/exceptions/lint.txt" and exits 2
    And a rule "linter" guarding edit with check "lint" and exceptions = { file = "out/exceptions/lint.txt" }
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "linter"
    And stderr contains "exceptions"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:859e50be2c54
  Scenario: An edit check writing more exceptions than its rule's limit does not pass
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that writes 4 lines to "out/exceptions/lint.txt" and exits 0
    And a rule "linter" guarding edit for paths "**.go" with check "lint" and exceptions = { file = "out/exceptions/lint.txt" }
    And "main.go" changed in the working tree
    And the edit checks have written more exceptions than the limit
    And the direction of the human has been recorded
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "linter"
    And stderr contains "exceptions"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:7f9c68f44d7e
  Scenario Outline: A tree unchanged since an edit check over the limit of its exceptions gets the same report without moving the change to Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And git ignores "out/"
    And a check "lint" that records that it ran, writes 4 lines to "out/exceptions/lint.txt" and exits <exit>
    And a rule "linter" guarding edit with check "lint" and exceptions = { file = "out/exceptions/lint.txt" }
    And "main.go" changed in the working tree
    And the edit checks have written more exceptions than the limit
    And the direction of the human has been recorded
    When the agent runs "aoni guard edit"
    Then the exit code is <code>
    And stdout is empty
    And stderr contains "linter"
    And stderr contains "exceptions"
    And the check "lint" has run once
    And "aoni next" reports the state "Editing"

    Examples:
      | exit | code |
      | 0    | 1    |
      | 2    | 2    |

  @sha:27b166022019
  Scenario: An edit check over the time of its size twice in its latest five runs moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line test-sizes.small.max-seconds = 1
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "found TODO" and exits 1 with size "small"
    And a rule "no-todo" guarding edit with check "lint"
    And the edit checks have failed on 1 edit
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "found TODO"
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:f82c3357bb5e
  Scenario: A passing edit check over the stop of its time budget moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "lint"
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:36bf32646a34
  Scenario: An edit check reaching the budget of its time budget is reported and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      budget = { violations = 1, runs = 20 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And stderr contains "lint"
    And stderr contains "time budget"
    And "aoni next" still reports the state "Editing"

  @sha:1f9ef6a26774
  Scenario: The overruns of a check at edit are counted with those at task
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line test-sizes.small.max-seconds = 1
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "found TODO" and exits 1 with size "small"
    And a rule "no-todo" guarding task and edit with check "lint"
    And "main.go" changed in the working tree
    And the edit checks have failed
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:c59436dfd829
  Scenario: The overruns of a check at task are counted with those at edit
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line test-sizes.small.max-seconds = 1
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "found TODO" and exits 1 with size "small"
    And a rule "no-todo" guarding task and edit with check "lint"
    And "main.go" changed in the working tree
    And declaring done has failed 1 time
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:b04618df5528
  Scenario: An edit check reaching the stop of its time budget does not pass
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    And a rule "no-todo" guarding edit for paths "**.go" with check "lint"
    And "main.go" changed in the working tree
    And the edit checks have reached a stop
    And the direction of the human has been recorded
    And "README.md" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:347fa1e4179b
  Scenario: A tree unchanged since an edit check reaching the stop of its time budget gets the same report without moving the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    And the edit checks have reached a stop
    And the direction of the human has been recorded
    When the agent runs "aoni guard edit"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "time budget"
    And stderr does not contain "Stuck"
    And "aoni next" reports the state "Editing"

  @sha:f5ff0a2644cc
  Scenario: A misbehaving edit check reaching the stop of its time budget moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "cannot run" and exits 2 with size "small"
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "time budget"
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:6c9e7a911b29
  Scenario: The direction of the human after aoni guard task starts the count of overruns at edit again
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 2 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0 with size "small"
    And a rule "no-todo" guarding task and edit with check "lint"
    And "main.go" changed in the working tree
    And declaring done has failed 1 time
    And the direction of the human has been recorded
    And a check "lint" that prints "all clean" and exits 0 with size "small"
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:f66f09ca96e5
  Scenario: An edit check without a size is not timed
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [test-sizes.small]
      max-seconds = 1

      [test-sizes.medium]
      max-seconds = 1

      [test-sizes.large]
      max-seconds = 1

      [time-budget]
      stop = { violations = 1, runs = 1 }
      budget = { violations = 1, runs = 1 }
      """
    And the scope of the change has been agreed
    And a check "lint" that sleeps 2 seconds, prints "all clean" and exits 0
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty
    And "aoni next" reports the state "Editing"

  @sha:754a4eaf2c52
  Scenario Outline: A time budget aoni cannot read is its own failure at edit
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And a check "lint" that prints "all clean" and exits 0 with size "small"
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "<table>"
    And "aoni next" still reports the state "Editing"

    Examples:
      | line                                               | table       |
      | test-sizes.small.max-seconds = 0                   | test-sizes  |
      | test-sizes.small.max-seconds = 1.5                 | test-sizes  |
      | test-sizes.tiny.max-seconds = 1                    | test-sizes  |
      | test-sizes = 3                                     | test-sizes  |
      | time-budget.stop = { violations = 0, runs = 5 }    | time-budget |
      | time-budget.stop = { violations = 6, runs = 5 }    | time-budget |
      | time-budget.budget = { violations = 1, runs = 0 }  | time-budget |
      | time-budget = 3                                    | time-budget |
      | time-budget.stop = 3                               | time-budget |
      | time-budget.stop = { violations = "1", runs = 5 }  | time-budget |
      | time-budget.stop = { runs = 1 }                    | time-budget |

  @sha:ef36bd402511
  Scenario: An edit in Scoping runs no check
    Given a git repository on the branch "add-greeting"
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty
    And the check "lint" has not run
    And "aoni next" still reports the state "Scoping"

  @sha:1f9e32489ea6
  Scenario: An edit in AgentReview runs no check
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And the work of the change has been declared done
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty
    And the check "lint" has not run
    And "aoni next" still reports the state "AgentReview"

  @sha:dc63c2d24e02
  Scenario: An edit in Stuck runs no check
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And a check "vet" that records that it ran
    And a rule "vet" guarding edit with check "vet"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty
    And the check "vet" has not run
    And "aoni next" still reports the state "Stuck"

  @sha:8af040428ad1
  Scenario: An edit on the default branch runs no check
    Given a clone of a repository whose default branch is "trunk"
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni guard edit"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty
    And the check "lint" has not run
