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
  object a line, and exits 0. The records belong to the repository, not to
  a change or a working tree, so it prints the same ones on any branch, on
  the default branch and on a detached HEAD, in any state and in every
  worktree. They come oldest first, by when what they state happened, and
  those of the same time in the order they were recorded. With no record
  it prints nothing and exits 0: nothing measured is no failure. When the
  records cannot be read it exits 2 with nothing on stdout and the reason
  on stderr, as any failure of aoni itself (docs/requirements.md). It
  takes no argument, changes nothing, and reaches no network.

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

  The "id" of a change is the name aoni gives it in its refs,
  refs/aoni/changes/<branch>/<change>/ (docs/requirements.md), and tells
  apart the changes that took the same branch name one after another. It
  comes from the creation of the branch in the local repository, so
  another clone does not know it. The "branch" is what another clone and
  GitHub know the change by, and the time of a record tells which change
  of that name it was, so the records about a change can be put together
  wherever each was made.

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

  Telemetry stays on the machine: nothing here sends it anywhere.

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
  @sha:692ce11b32b1
  Scenario: A record names its change as the refs of aoni do
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the agent has run "aoni guard task"
    And the review has found no findings
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout holds 1 telemetry record
    And the telemetry record 1 names the change of the refs of aoni on the branch "add-greeting"

  @skip
  @sha:f1411dac9c13
  Scenario: A repository with no record prints nothing
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty

  @skip
  @sha:1244eb131e2b
  Scenario: A guard that runs no check leaves no record
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a rule "lint" guarding edit with check "lint"
    And the agent has run "aoni guard task"
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty

  @skip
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

  @skip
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

  @skip
  @sha:3892dea5ae34
  Scenario: The cost check, which aoni next runs, leaves no record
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
    And stdout is empty
    And the check "costly" has run once

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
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
