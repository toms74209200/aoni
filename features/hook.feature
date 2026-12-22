Feature: Answering the hooks of the agent
  aoni hook edit and aoni hook task run aoni guard edit and aoni guard task
  for the hooks of Claude Code: aoni hook edit for its PostToolUse hook,
  after every tool call, and aoni hook task for its Stop hook, when the
  agent stops (docs/design.md 4.1: the CLI enforces the checks through
  hooks). aoni guard prints nothing on stdout and gives its report on
  stderr with exit 1 or 2, and Claude Code reads the answer of a hook as
  JSON on stdout only when the hook exits 0, so a violation told by aoni
  guard never reaches the agent. shampoo answers this with
  `shampoo hook <transition>`, and aoni does the same (#119: what shampoo
  has, aoni does the same way; docs/requirements.md: results the agent
  reads go to stdout as JSON).

  aoni hook runs the guard of its transition as aoni guard runs it, with
  the same checks, judges, budgets, stops and records in the ledger of the
  change, and only presents what the guard decided. So a run of aoni hook
  task is a run of aoni guard task: its failure counts among the failed
  runs of aoni guard task, and a tree aoni guard edit has judged gets from
  aoni hook edit the report it got, without running the check again. The
  two commands differ only in how they answer, as shampoo's guard and
  hook do.

  aoni hook exits 0 and prints one JSON object on stdout, as shampoo's
  hook does, since Claude Code reads it only when the hook exits 0. The
  object always has "code", the exit code aoni guard would have had, and
  "report", what aoni guard would have printed on stderr, as in shampoo.
  It has the fields Claude Code reads, under shampoo's names:
  - "decision" "block" with "reason", the report, when the guard sends
    the work back to the agent: a violation that keeps the change in
    Editing, the rule and what its check printed in the report. Claude
    Code gives the reason to the agent after the tool call, and keeps the
    agent from stopping at its stop, as shampoo blocks on a task failure
  - "systemMessage", the report, when the guard does not send the work
    back and the human is to see why: a check or a judge that
    misbehaved, aoni's own failure, and a run that moves the change to
    Stuck, as shampoo shows the human a workflow failure and repairs
    beyond their limit. These do not block: a workflow failure is the
    harness's and the agent cannot fix it, and in Stuck a human directs
    the work, so blocking would only hold the agent where it cannot act
  - none of these on a pass of aoni hook edit, as in shampoo
  It also has the fields the other agents shampoo supports read, Codex
  CLI, Gemini CLI and Cursor, so one command answers the hooks of every
  agent the aoni-init skill wires and the hook passes stdout through
  unchanged, as shampoo's does (docs/requirements.md: supporting other
  agents needs a layer that absorbs the differences in hook input and
  output; this object is that layer for the output). Codex CLI and
  Gemini CLI read "decision", "reason" and "systemMessage" as Claude Code
  does. Cursor reads "followup_message" at its stop and
  "additional_context" after a tool call, so wherever "decision" is
  "block", "followup_message" and "additional_context" are there too and
  hold the "reason", as shampoo 0.0.9 gives them; where it does not
  block, neither is there, as in shampoo, so a message for the human is
  not sent to the agent of Cursor as work. shampoo's "outcome" is left
  out: no agent reads it, and aoni names no outcome of a run beyond its
  exit code.

  aoni hook task blocks the stop on a violation, and also on a pass: a
  pass moves the change from Editing to AgentReview, where the agent goes
  on without a human (docs/design.md 4.4: humans stop work in four places
  only), so the "reason" tells the agent to run aoni next, which tells it
  what to do in AgentReview. shampoo lets the agent stop on a pass, since
  its skill drives the loop; aoni drives nothing from task to task
  (docs/design.md 3.2), but within a change the agent learns the next
  step from aoni next. Where aoni guard task runs no check, outside
  Editing or on a branch that holds no change, aoni hook task lets the
  agent stop and shows the human why in "systemMessage", as aoni guard
  task gives it on stderr: in Scoping, Asking, Stuck and HumanReview the
  agent waits for a human, and blocking there would loop.

  The loop of the Stop hook is bounded by the guard alone. A blocked stop
  on a violation is a failed run of aoni guard task, and a failed run
  beyond the budget of failed runs moves the change to Stuck, which lets
  the agent stop; a blocked stop on a pass leaves the change in
  AgentReview, where the next stop runs no check and is let through. So
  aoni hook task reads the input of the hook on stdin only for the
  transcript it names, whose tokens it records (token-usage.feature), and
  not for "stop_hook_active", which Claude Code sets when a stop follows
  a blocked one: no behaviour here needs it, and trusting it would let a
  violation through without a human.

  aoni hook edit answers outside Editing and on a branch that holds no
  change as a pass, as aoni guard edit runs no check there, prints
  nothing and exits 0: a message after every tool call would bury the
  human. The policies that shampoo gives at the start of a session are
  given by aoni policies --json, which answers the SessionStart hook
  (policies.feature).

  aoni hook edit reaches no network, as docs/requirements.md asks of the
  edit hook: it runs no gh, whatever the state of the change, even on a
  branch with an open pull request, whose state aoni next reads with gh.

  @sha:c3554bec5d1c
  Scenario: A passing edit answers the hook in JSON that lets the agent go on
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON without "decision"
    And stdout is JSON without "systemMessage"
    And "aoni next" still reports the state "Editing"

  @sha:923db4404a03
  Scenario: A failing edit check answers the hook in JSON that sends the agent back
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "reason" contains "no-todo"
    And stdout is JSON whose "reason" contains "found TODO"
    And stdout is JSON whose "report" contains "found TODO"
    And stdout is JSON without "systemMessage"
    And "aoni next" still reports the state "Editing"

  @sha:5f22a0d83f7b
  Scenario: A misbehaving edit check answers the hook in JSON that shows it to the human
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 2
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 2
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "lint"
    And "aoni next" still reports the state "Editing"

  @sha:18432041de62
  Scenario: An edit check moving the change to Stuck answers the hook in JSON that shows it to the human
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and stop = { violations = 1, runs = 1 }
    And "main.go" changed in the working tree
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:ecfd8154d0b1
  Scenario: An edit outside Editing answers the hook as a pass
    Given a git repository on the branch "add-greeting"
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON without "decision"
    And stdout is JSON without "systemMessage"
    And the check "lint" has not run

  @sha:c042510e82ce
  Scenario: An edit on the default branch answers the hook as a pass
    Given a clone of a repository whose default branch is "trunk"
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON without "decision"
    And stdout is JSON without "systemMessage"
    And the check "lint" has not run

  @sha:6371b934a324
  Scenario: An edit in PR answers the hook as a pass without running gh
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
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON without "decision"
    And stdout is JSON without "systemMessage"
    And the check "lint" has not run
    And aoni has run no "gh"

  @sha:2c982b146f20
  Scenario: An edit in Editing with an open pull request answers the hook without running gh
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
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON without "decision"
    And the check "lint" has run once
    And aoni has run no "gh"

  @sha:99421d2dee8d
  Scenario: A tree aoni guard edit has failed answers the hook with the same report without running the check
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that records that it ran, prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    And the edit checks have failed
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "reason" contains "found TODO"
    And the check "lint" has run once

  @sha:69da907565d7
  Scenario: A stop with every check passing sends the agent on to aoni next
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 0
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "reason" contains "aoni next"
    And stdout is JSON without "systemMessage"
    And "aoni next" reports the state "AgentReview"

  @sha:7336f45034be
  Scenario: A failing check answers the stop in JSON that sends the agent back
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "reason" contains "lint"
    And stdout is JSON whose "reason" contains "found TODO"
    And stdout is JSON whose "report" contains "found TODO"
    And stdout is JSON without "systemMessage"
    And "aoni next" still reports the state "Editing"

  @sha:5b57a0f571b4
  Scenario: A misbehaving check answers the stop in JSON that shows it to the human
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 2
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 2
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "lint"
    And "aoni next" still reports the state "Editing"

  @sha:e964fbacced1
  Scenario: A stop after the failed runs of aoni guard task moving the change to Stuck lets the agent stop
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And declaring done has failed 3 times
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @skip
  @sha:0c63c06e80c4
  Scenario Outline: A check skipped for a failed one is named in the reason that sends the agent back
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a rule "compiles" guarding <transition> with check "build"
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni hook <transition>"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "reason" contains "the check "acceptance" is skipped: the check "build" failed"
    And the check "acceptance" has not run
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition |
      | task       |
      | edit       |

  @skip
  @sha:75d3b0c32c5e
  Scenario Outline: The warning that no rule is set for a failed check is in the reason that sends the agent back
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "build" that exits 1
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "regressions" guarding <transition> with check "acceptance"
    And "main.go" changed in the working tree
    When the agent runs "aoni hook <transition>"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "reason" contains "warning: no rule is set for the check "build""
    And "aoni next" still reports the state "Editing"

    Examples:
      | transition |
      | task       |
      | edit       |

  @sha:b6b5306231c3
  Scenario: A stop sent back by aoni hook task counts among the failed runs of aoni guard task
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And the stop has been sent back by aoni hook task 3 times
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:8207c050ee92
  Scenario: A stop the hook has already blocked is sent back again on a violation
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    When the agent runs "aoni hook task" with the input of a stop following a blocked one
    Then the exit code is 0
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "reason" contains "found TODO"

  @sha:e63972a8e17b
  Scenario: A stop in Scoping lets the agent stop and shows the human why
    Given a git repository on the branch "add-greeting"
    And a check "lint" that records that it ran
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "scope"
    And the check "lint" has not run
    And "aoni next" still reports the state "Scoping"

  @sha:af00c1f4afa8
  Scenario: A stop in Asking lets the agent stop and shows the human why
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "aoni answer"
    And "aoni next" still reports the state "Asking"

  @sha:45d1cce1ecbd
  Scenario: A stop in AgentReview lets the agent stop and shows the human why
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "AgentReview"
    And "aoni next" still reports the state "AgentReview"

  @sha:ffb454a1c245
  Scenario: A stop in Stuck lets the agent stop and shows the human why
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "Stuck"
    And "aoni next" still reports the state "Stuck"

  @sha:c1d68c52a3da
  Scenario: A stop in HumanReview lets the agent stop and shows the human why
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "HumanReview"
    And "aoni next" still reports the state "HumanReview"

  @sha:65d4cd179477
  Scenario: A stop on the default branch lets the agent stop
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "trunk"

  @sha:01cca6c18598
  Scenario: A stop on a detached HEAD lets the agent stop
    Given a git repository on a detached HEAD
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "code" is 1
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" contains "detached"

  @sha:f2b1113392ed
  Scenario: A failing edit check sends the agents other than Claude Code back with the reason
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "followup_message" is its "reason"
    And stdout is JSON whose "additional_context" is its "reason"

  @sha:58856c73337f
  Scenario: A failing check sends the agents other than Claude Code back from the stop with the reason
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that prints "found TODO" and exits 1
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "followup_message" is its "reason"
    And stdout is JSON whose "additional_context" is its "reason"

  @sha:d70685997f60
  Scenario: A stop with every check passing sends the agents other than Claude Code on to aoni next
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "decision" is "block"
    And stdout is JSON whose "followup_message" is its "reason"
    And stdout is JSON whose "additional_context" is its "reason"

  @sha:32a25872f793
  Scenario: A passing edit gives the agents other than Claude Code nothing to act on
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a rule "lint" guarding edit with check "lint"
    And "main.go" changed in the working tree
    When the agent runs "aoni hook edit"
    Then the exit code is 0
    And stdout is JSON without "followup_message"
    And stdout is JSON without "additional_context"

  @sha:b2a39e051077
  Scenario: A misbehaving check gives the agents other than Claude Code nothing to act on
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 2
    When the agent runs "aoni hook task"
    Then the exit code is 0
    And stdout is JSON whose "systemMessage" contains "lint"
    And stdout is JSON without "followup_message"
    And stdout is JSON without "additional_context"
