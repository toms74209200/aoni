Feature: Answering from the telemetry with the queries of the skill
  The skill skills/aoni-telemetry/SKILL.md gives an agent a jq query for each
  question a human asks of the telemetry (telemetry.feature). When a record
  has another name for a field than a query reads, jq prints null or 0 and
  does not fail, so the answer would be wrong and nobody would see it. The
  scenarios below therefore run every query as it stands in the skill, in a
  shell and with the aoni under test on the PATH, on the records aoni made of
  changes taken through it, and compare what it prints with what was done to
  these changes.

  A query is named by the heading of its section and its place among the
  queries there, so a scenario fails when its query is moved or removed. What
  the skill tells the agent to fill in is filled in: "<file>" with the file
  named, and "<day>" with the day. The second query of section 5 reads the
  rows of the second query of section 3 for the file named, as the skill says.

  What a query prints is given as JSON, whole and in its order. Time passes
  while a scenario runs, so some values are given in words:
  - "during the scenario" is a time while it ran, and "9 days ago" one that
    many days before that
  - "before the time noted" and "after the time noted" are times while it ran,
    before and after the step that notes the time
  - "72 to 72.5" is a number no less than the first and no more than the
    second

  The queries need jq. Without it every scenario here fails and says so.

  @skip
  @sha:63a403cb5fde
  Scenario: With no record only the query on the policies prints, a row of totals that are 0
    Given a git repository on the branch "add-greeting"
    When the agent runs each query of the skill
    Then the query 1 of "1. Where the policies have holes" prints
      """
      {"reviews": 0, "changes_reviewed": 0, "changes_seen_by_human": 0, "threads": 0, "shift_right": 0, "questions": 0}
      """
    And every other query prints nothing

  @skip
  @sha:b2a21858b306
  Scenario: The reviews, the disputes and the threads of a change are counted by policy
    Given a git repository on the branch "add-greeting"
    And a policy "errors" for review
    And a policy "functions" for review
    And a policy "scope" for review
    And a policy "naming"
    And the scope of the change has been agreed
    And a question has been asked
    And the telemetry has been lost
    And the agent has run "aoni next"
    And the question has been answered
    And the work of the change has been declared done
    And the review has found must findings of the policies "functions", "functions" and "errors"
    And the finding 1 has been disputed because "It is called twice"
    And the work of the change has been declared done
    And the review has found the must finding 1 of the policy "functions" unfixed
    And the work of the change has been declared done
    And the review has found the must finding 1 of the policy "functions" unfixed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    And the finding 2 has been settled as declined
    And the human has resolved a thread with {"severity": "must"} that the agent answered with {"severity": "nit"}
    And the human has resolved a thread with {"severity": "nit"} that the agent answered with {"severity": "must", "policy": "scope"}
    And the human has resolved a thread with {} that the agent answered with {"severity": "must", "policy": "no-such-policy"}
    And the human has resolved a thread with {} that the agent agreed to with {"severity": "must", "policy": "naming"}
    And the work of the change has been declared done
    And the review has found no findings
    And the human has resolved a thread with {} that the agent answered with {"shift-right": true}
    And the human has resolved a thread with {"shift-right": false} that the agent answered with {"shift-right": true}
    And a policy "scope" that is not TOML
    And the human has resolved a thread with {} that the agent answered with {"severity": "must", "policy": "errors"}
    And the human's comment on a line has been recorded
    When the agent runs the query 1 of "1. Where the policies have holes"
    Then it prints
      """
      {"policy": "(none named)", "reviews": 0, "found": 0, "disputed": 0, "kept": 0, "missed": 1}
      {"policy": "(not in the project)", "reviews": 0, "found": 0, "disputed": 0, "kept": 0, "missed": 1}
      {"policy": "(policies not readable)", "reviews": 0, "found": 0, "disputed": 0, "kept": 0, "missed": 1}
      {"policy": "errors", "reviews": 5, "found": 1, "disputed": 0, "kept": 0, "missed": 0}
      {"policy": "functions", "reviews": 5, "found": 2, "disputed": 1, "kept": 1, "missed": 0}
      {"policy": "naming", "reviews": 0, "found": 0, "disputed": 0, "kept": 0, "missed": 1}
      {"policy": "scope", "reviews": 5, "found": 0, "disputed": 0, "kept": 0, "missed": 0}
      {"reviews": 5, "changes_reviewed": 1, "changes_seen_by_human": 1, "threads": 7, "shift_right": 1, "questions": 1}
      """

  @skip
  @sha:ffa49bbdd8c7
  Scenario: The reviews and the threads of two changes that have the same numbers are counted apart
    Given a git repository with "greeting" committed on the branch "master"
    And a policy "functions" for review
    And a policy "scope"
    And the branch "add-greeting" created from "master" 3 days ago
    And "greeting" changed and committed on the branch
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding of the policy "functions"
    And the finding 1 has been disputed because "It is called twice"
    And the branch "add-farewell" created from "master" 2 days ago
    And "greeting" changed and committed on the branch
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding of the policy "functions"
    And a question has been asked
    And the agent has run "git switch add-greeting"
    And a question has been asked
    And the question has been answered
    And the work of the change has been declared done
    And a policy "scope" that is not TOML
    And the review has found no findings
    And a policy "scope"
    And the human has resolved a thread with {} that the agent answered with {"severity": "must", "policy": "scope"}
    And the agent has run "git switch add-farewell"
    And the question has been answered
    And the work of the change has been declared done
    And the review has found no findings
    And the human has resolved a thread with {} that the agent answered with {"severity": "must", "policy": "scope"}
    And the branch "add-question" created from "master" 1 days ago
    And the scope of the change has been agreed
    When the agent runs the query 1 of "1. Where the policies have holes"
    Then it prints
      """
      {"policy": "functions", "reviews": 3, "found": 2, "disputed": 1, "kept": 0, "missed": 0}
      {"policy": "scope", "reviews": 0, "found": 0, "disputed": 0, "kept": 0, "missed": 2}
      {"reviews": 4, "changes_reviewed": 2, "changes_seen_by_human": 2, "threads": 2, "shift_right": 0, "questions": 2}
      """

  @skip
  @sha:ebb178719598
  Scenario: The records of the changes are counted, and where the changes waited is told
    Given a git repository with "greeting" committed on the branch "master"
    And a check "lint" that exits 0
    And a policy "functions" for review
    And the branch "add-greeting" created from "master" 5 days ago
    And a workflow "build" on pull requests committed on the branch
    And a workflow "test" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting" changed and committed on the branch
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the review has found a must finding of the policy "functions"
    And the finding 1 has been disputed because "It is called twice"
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    And the human has resolved a thread with {} that the agent answered with {"severity": "nit"}
    And the change has been approved
    And the pull request 1 has been open for 3 days
    And the pull request has the runs
      | run | workflow | event        | started  | ended    | conclusion |
      | 11  | build    | pull_request | 01:00:00 | 01:04:00 | failure    |
      | 12  | test     | pull_request | 01:00:00 | 01:01:30 | skipped    |
    And the agent has run "aoni next"
    And the pull request has the runs
      | run | workflow | event        | started  | ended    | conclusion |
      | 11  | build    | pull_request | 02:00:00 | 02:06:00 | success    |
      | 12  | test     | pull_request | 01:00:00 | 01:01:30 | skipped    |
    And "alice" has approved the pull request 90 minutes after it was opened
    And the agent has run "aoni next"
    And the time has been noted
    And the branch "add-farewell" created from "master" 3 days ago
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as declined
    And the change has been approved
    And the pull request 2 has been open for 2 days
    And the pull request has the runs
      | run | workflow | event        | started  | ended    | conclusion |
      | 13  | build    | pull_request | 03:00:00 | 03:05:00 | neutral    |
      | 14  | build    | push         | 03:00:00 | 03:07:00 | success    |
    And "bob" has approved the pull request 30 minutes after it was opened
    And "alice" has approved the pull request 45 minutes after it was opened
    And the agent has run "aoni next"
    And the branch "add-question" created from "master" 2 days ago
    And the scope of the change has been agreed
    And "question" changed and committed on the branch
    And the change has been merged as the pull request 3 with nothing more found
    And the branch "add-answer" created from "master" 1 days ago
    And the scope of the change has been agreed
    When the agent runs the query 1 of "What there is"
    Then it prints
      """
      {"type": "agent-review", "records": 4, "changes": 3, "first": "before the time noted", "last": "after the time noted"}
      {"type": "change-merge", "records": 3, "changes": 3, "first": "before the time noted", "last": "after the time noted"}
      {"type": "check-run", "records": 4, "changes": 3, "first": "before the time noted", "last": "after the time noted"}
      {"type": "finding-dispute", "records": 1, "changes": 1, "first": "before the time noted", "last": "before the time noted"}
      {"type": "finding-settlement", "records": 2, "changes": 2, "first": "before the time noted", "last": "after the time noted"}
      {"type": "process-version", "records": 4, "changes": 4, "first": "before the time noted", "last": "after the time noted"}
      {"type": "state-entry", "records": 24, "changes": 4, "first": "before the time noted", "last": "after the time noted"}
      {"type": "thread-entry", "records": 3, "changes": 1, "first": "before the time noted", "last": "before the time noted"}
      {"type": "token-usage", "records": 1, "changes": 1, "first": "before the time noted", "last": "before the time noted"}
      {"type": "workflow-run", "records": 5, "changes": 2, "first": "before the time noted", "last": "after the time noted"}
      """
    And the query 1 of "2. Where work waits" prints
      """
      {"state": "AgentReview", "entries": 4, "changes": 3, "hours": "0 to 0.5", "median_hours": "0 to 0.5", "inexact": 0, "last": 0}
      {"state": "Editing", "entries": 6, "changes": 4, "hours": "0 to 0.5", "median_hours": "0 to 0.5", "inexact": 1, "last": 1}
      {"state": "HumanReview", "entries": 3, "changes": 3, "hours": "0 to 0.5", "median_hours": "0 to 0.5", "inexact": 0, "last": 0}
      {"state": "Merged", "entries": 3, "changes": 3, "hours": null, "median_hours": null, "inexact": 0, "last": 3}
      {"state": "PR", "entries": 4, "changes": 3, "hours": "0 to 0.5", "median_hours": "0 to 0.5", "inexact": 2, "last": 0}
      {"state": "Scoping", "entries": 4, "changes": 4, "hours": "264 to 265", "median_hours": "48 to 48.5", "inexact": 0, "last": 0}
      """
    And the query 2 of "2. Where work waits" prints
      """
      {"workflow": "build", "event": "pull_request", "attempts": 3, "changes": 2, "failed": 1, "median_minutes": 5}
      {"workflow": "build", "event": "push", "attempts": 1, "changes": 1, "failed": 0, "median_minutes": 7}
      {"workflow": "test", "event": "pull_request", "attempts": 1, "changes": 1, "failed": 0, "median_minutes": 1.5}
      {"reviewers_on_github": 3, "changes": 2, "median_hours_from_opened_to_approved": 0.75}
      """

  @skip
  @sha:c2c500503d99
  Scenario: The tokens, the size and the checks of the changes are told
    Given a git repository with "greeting" committed on the branch "master"
    And a policy "functions" for review
    And the branch "add-greeting" created from "master" 3 days ago
    And the scope of the change has been agreed
    And "greeting" changed and committed on the branch
    And a rule "lint" guarding edit with check "lint"
    And a rule "lint-done" guarding task with check "lint"
    And a check "lint" whose command is "sleep 1; exit 1"
    And the agent has run "aoni guard edit"
    And a check "lint" whose command is "sleep 0.7; exit 1"
    And the agent has run "aoni guard edit"
    And a check "lint" whose command is "sleep 0.35; exit 1"
    And the agent has run "aoni guard edit"
    And a check "lint" that exits 0
    And the agent has run "aoni guard edit"
    And a check "test" whose command is "kill -9 $$"
    And the agent has run "aoni guard task"
    And a check "test" that exits 0
    And a transcript with a message using 1 input, 20 cache creation, 300 cache read and 4000 output tokens
    And the transcript has a message with no time using 5 input, 60 cache creation, 700 cache read and 8000 output tokens
    And the transcript has a message of the model "claude-haiku-4-5" using 2 input, 3 cache creation, 4 cache read and 5 output tokens
    And a subagent transcript with a message using 9 input, 10 cache creation, 11 cache read and 12 output tokens
    And the agent has stopped with the transcript
    And the review has found must findings of the policies "functions" and "functions"
    And the transcript adds a message using 10 input, 10 cache creation, 10 cache read and 10 output tokens
    And the agent has stopped with the transcript
    And the review has found the must finding 1 of the policy "functions" unfixed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    And the finding 2 has been settled as declined
    And the human has resolved a thread with {} that the agent agreed to with {"severity": "must", "policy": "functions"}
    And the work of the change has been declared done
    And the review has found no findings
    And the human has resolved a thread with {} that the agent answered with {"severity": "must"}
    And the human has resolved a thread with {"severity": "nit"} that the agent answered with {"severity": "must"}
    And the change has been approved
    And the pull request 1 has been open for 1 days
    And "alice" has requested changes on the branch head on the pull request
    And the agent has run "aoni next"
    And "greeting.txt" changed and committed on the branch
    And the change has been merged as the pull request 1 with nothing more found
    And the branch "add-farewell" created from "master" 2 days ago
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    When the agent runs the query 1 of "3. Where tokens go"
    Then it prints
      """
      {"state": "not known", "used_by": "agent", "model": "claude-opus-4-5", "changes": 1, "input": 5, "cache_creation": 60, "cache_read": 700, "output": 8000}
      {"state": "Editing", "used_by": "agent", "model": "claude-haiku-4-5", "changes": 1, "input": 2, "cache_creation": 3, "cache_read": 4, "output": 5}
      {"state": "Editing", "used_by": "agent", "model": "claude-opus-4-5", "changes": 2, "input": 12, "cache_creation": 32, "cache_read": 313, "output": 4014}
      {"state": "Editing", "used_by": "subagent", "model": "claude-opus-4-5", "changes": 1, "input": 9, "cache_creation": 10, "cache_read": 11, "output": 12}
      """
    And the query 2 of "3. Where tokens go" for the file "aoni" prints
      """
      {"pull_request": 1, "branch": "add-greeting", "version": "dev", "began": "3 days ago", "merged": "during the scenario",
       "hours": "72 to 72.5", "lines": 3, "check_minutes": "0.03 to 0.1", "reviews": 5, "musts": 2, "missed": 2,
       "policy_musts": null, "policy_missed": null, "sent_back": 4,
       "input": 27, "cache-creation": 103, "cache-read": 1025, "output": 12027}
      """
    And the query 1 of "4. Which checks earn their cost" prints
      """
      {"check": "lint", "transition": "edit", "runs": 4, "changes": 1, "minutes": "0.03 to 0.1", "median_seconds": "0.35 to 0.65",
       "outcomes": [{"exit": 0, "runs": 1, "changes": 1}, {"exit": 1, "runs": 3, "changes": 1}]}
      {"check": "lint", "transition": "task", "runs": 7, "changes": 2, "minutes": "0 to 0.1", "median_seconds": "0 to 0.3",
       "outcomes": [{"exit": 0, "runs": 7, "changes": 2}]}
      {"check": "test", "transition": "task", "runs": 7, "changes": 2, "minutes": "0 to 0.1", "median_seconds": "0 to 0.3",
       "outcomes": [{"exit": 0, "runs": 6, "changes": 2}, {"signal": 9, "runs": 1, "changes": 1}]}
      """

  @skip
  @sha:04209b0570c3
  Scenario: The changes before and after the process changed are told apart
    Given a git repository with "greeting" committed on the branch "master"
    And a rule "farewells" with human review "never" on "farewell" that applies committed on the branch "master"
    And a policy "errors" for review
    And a policy "functions" for review
    And the branch "add-greeting" created from "master" 9 days ago
    And the scope of the change has been agreed
    And "greeting" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found must findings of the policies "functions", "functions" and "errors"
    And the work of the change has been declared done
    And the review has found the must finding 1 of the policy "functions" unfixed
    And the work of the change has been declared done
    And the review has found no findings
    And the human has resolved a thread with {} that the agent answered with {"severity": "must", "policy": "errors"}
    And the human has resolved a thread with {} that the agent agreed to with {"severity": "must", "policy": "functions"}
    And the change has been merged as the pull request 1 with nothing more found
    And the time has been noted
    And the branch "clarify-functions" created from "master" 6 days ago
    And the scope of the change has been agreed
    And a policy "functions" for review that is clearer
    And a check "lint" that exits 0
    And a rule "lint" guarding edit with check "lint"
    And the agent has run "aoni next"
    And the agent has run "git clean -q -f .shampoo/rules"
    And "clearer" changed and committed on the branch
    And the change has been merged as the pull request 2 with nothing more found
    And the branch "add-farewell" created from "master" 3 days ago
    And the scope of the change has been agreed
    And "farewell" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the pull request 3 has been open for 1 days
    And the agent has run "aoni next"
    When the agent runs the query 1 of "5. Whether a change to the process helped"
    Then it prints
      """
      {"file": "checks/lint", "version": "none", "changes": 2, "first": "before the time noted", "last": "after the time noted"}
      {"file": "checks/lint", "version": "a0ecafc8e8592820", "changes": 2, "first": "after the time noted", "last": "after the time noted"}
      {"file": "policies/functions", "version": "32d417cea3c690ee", "changes": 2, "first": "before the time noted", "last": "after the time noted"}
      {"file": "policies/functions", "version": "a5fccaf366ab9c59", "changes": 2, "first": "after the time noted", "last": "after the time noted"}
      {"file": "rules/lint", "version": "none", "changes": 3, "first": "before the time noted", "last": "after the time noted"}
      {"file": "rules/lint", "version": "1aadebe594ccc880", "changes": 1, "first": "after the time noted", "last": "after the time noted"}
      """
    And the query 2 of "3. Where tokens go" for the file "policies/functions" prints
      """
      {"pull_request": 1, "branch": "add-greeting", "version": "32d417cea3c690ee", "began": "9 days ago", "merged": "before the time noted",
       "hours": "216 to 216.5", "lines": 2, "check_minutes": null, "reviews": 4, "musts": 3, "missed": 2,
       "policy_musts": 2, "policy_missed": 1, "sent_back": 3}
      {"pull_request": 2, "branch": "clarify-functions", "version": "several", "began": "6 days ago", "merged": "after the time noted",
       "hours": "144 to 144.5", "lines": 1, "check_minutes": "0 to 0.1", "reviews": 1, "musts": 0, "missed": 0,
       "policy_musts": 0, "policy_missed": 0, "sent_back": 0}
      {"pull_request": 3, "branch": "add-farewell", "version": "a5fccaf366ab9c59", "began": "3 days ago", "merged": "after the time noted",
       "hours": "72 to 72.5", "lines": 1, "check_minutes": "0 to 0.1", "reviews": 1, "musts": 0, "missed": null,
       "policy_musts": 0, "policy_missed": null, "sent_back": 0}
      """
    And the query 2 of "5. Whether a change to the process helped" on the rows of the file "policies/functions" prints
      """
      {"version": "32d417cea3c690ee", "merged_changes": 1, "first_merged": "before the time noted", "last_merged": "before the time noted",
       "hours": {"total": "216 to 216.5", "median": "216 to 216.5", "changes": 1},
       "lines": {"total": 2, "median": 2, "changes": 1},
       "reviews": {"total": 4, "median": 4, "changes": 1},
       "musts": {"total": 3, "median": 3, "changes": 1},
       "missed": {"total": 2, "median": 2, "changes": 1},
       "policy_musts": {"total": 2, "median": 2, "changes": 1},
       "policy_missed": {"total": 1, "median": 1, "changes": 1},
       "sent_back": {"total": 3, "median": 3, "changes": 1}}
      {"version": "a5fccaf366ab9c59", "merged_changes": 1, "first_merged": "after the time noted", "last_merged": "after the time noted",
       "hours": {"total": "72 to 72.5", "median": "72 to 72.5", "changes": 1},
       "lines": {"total": 1, "median": 1, "changes": 1},
       "check_minutes": {"total": "0 to 0.1", "median": "0 to 0.1", "changes": 1},
       "reviews": {"total": 1, "median": 1, "changes": 1},
       "musts": {"total": 0, "median": 0, "changes": 1},
       "policy_musts": {"total": 0, "median": 0, "changes": 1},
       "sent_back": {"total": 0, "median": 0, "changes": 1}}
      {"version": "several", "merged_changes": 1, "first_merged": "after the time noted", "last_merged": "after the time noted",
       "hours": {"total": "144 to 144.5", "median": "144 to 144.5", "changes": 1},
       "lines": {"total": 1, "median": 1, "changes": 1},
       "check_minutes": {"total": "0 to 0.1", "median": "0 to 0.1", "changes": 1},
       "reviews": {"total": 1, "median": 1, "changes": 1},
       "musts": {"total": 0, "median": 0, "changes": 1},
       "missed": {"total": 0, "median": 0, "changes": 1},
       "policy_musts": {"total": 0, "median": 0, "changes": 1},
       "policy_missed": {"total": 0, "median": 0, "changes": 1},
       "sent_back": {"total": 0, "median": 0, "changes": 1}}
      """
    And the query 2 of "5. Whether a change to the process helped" on the rows of the file "aoni" prints
      """
      {"version": "dev", "merged_changes": 3, "first_merged": "before the time noted", "last_merged": "after the time noted",
       "hours": {"total": "432 to 433.5", "median": "144 to 144.5", "changes": 3},
       "lines": {"total": 4, "median": 1, "changes": 3},
       "check_minutes": {"total": "0 to 0.2", "median": "0 to 0.1", "changes": 2},
       "reviews": {"total": 6, "median": 1, "changes": 3},
       "musts": {"total": 3, "median": 0, "changes": 3},
       "missed": {"total": 2, "median": 0, "changes": 2},
       "sent_back": {"total": 3, "median": 0, "changes": 3}}
      """
    And the query 2 of "5. Whether a change to the process helped" on the rows of the file "aoni", told apart by the day 5 days ago, prints
      """
      {"version": "after", "merged_changes": 1, "first_merged": "after the time noted", "last_merged": "after the time noted",
       "hours": {"total": "72 to 72.5", "median": "72 to 72.5", "changes": 1},
       "lines": {"total": 1, "median": 1, "changes": 1},
       "check_minutes": {"total": "0 to 0.1", "median": "0 to 0.1", "changes": 1},
       "reviews": {"total": 1, "median": 1, "changes": 1},
       "musts": {"total": 0, "median": 0, "changes": 1},
       "sent_back": {"total": 0, "median": 0, "changes": 1}}
      {"version": "before", "merged_changes": 2, "first_merged": "before the time noted", "last_merged": "after the time noted",
       "hours": {"total": "360 to 361", "median": "144 to 144.5", "changes": 2},
       "lines": {"total": 3, "median": 1, "changes": 2},
       "check_minutes": {"total": "0 to 0.1", "median": "0 to 0.1", "changes": 1},
       "reviews": {"total": 5, "median": 1, "changes": 2},
       "musts": {"total": 3, "median": 0, "changes": 2},
       "missed": {"total": 2, "median": 0, "changes": 2},
       "sent_back": {"total": 3, "median": 0, "changes": 2}}
      """

  @skip
  @sha:4a04df8f1292
  Scenario Outline: A file of the process that is not there, or that aoni cannot read, has the version "none"
    Given a git repository with "greeting" committed on the branch "master"
    And a policy "naming"
    And a settings file committed on the branch with the line max-reviews = 3
    And the branch "add-greeting" created from "master" 3 days ago
    And the scope of the change has been agreed
    And "greeting" changed and committed on the branch
    And the change has been merged as the pull request 1 with nothing more found
    And <process>
    And the branch "add-farewell" created from "master" 2 days ago
    And the scope of the change has been agreed
    And "farewell" changed and committed on the branch
    And the change has been merged as the pull request 2 with nothing more found
    When the agent runs the query 1 of "5. Whether a change to the process helped"
    Then it prints
      """
      {"file": "<file>", "version": "<version>", "changes": 1, "first": "during the scenario", "last": "during the scenario"}
      {"file": "<file>", "version": "none", "changes": 1, "first": "during the scenario", "last": "during the scenario"}
      """
    And the query 2 of "3. Where tokens go" for the file "<file>" prints the versions
      | branch       | version   |
      | add-greeting | <version> |
      | add-farewell | none      |

    Examples:
      | process                                         | file            | version          |
      | the policy "naming" is a directory              | policies/naming | 3218acf57e578d8a |
      | the directory of the policies is a file         | policies/naming | 3218acf57e578d8a |
      | the settings file deleted from the working tree | settings        | 50b3895f78eebdeb |

  @skip
  @sha:6f115a805357
  Scenario: What two clones each recorded of one change under an id of its own is counted once
    Given a git repository with "greeting" committed on the branch "master"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the branch "add-greeting" created from "master" 3 days ago
    And a workflow "build" on pull requests committed on the branch
    And another clone of the remote "origin"
    And the other clone has the commits of the branch "add-greeting" on a branch it created 3 days ago
    And in both clones the scope of the change has been agreed
    And in both clones the work of the change has been declared done
    And in both clones the review has found no findings
    And in both clones the change has been approved
    And the pull request 1 has been open for 2 days
    And the pull request has the runs
      | run | workflow | event        | started  | ended    | conclusion |
      | 11  | build    | pull_request | 01:00:00 | 01:04:00 | failure    |
    And the agent has run "aoni next"
    And the other clone has run "aoni next"
    And the pull request has the runs
      | run | workflow | event        | started  | ended    | conclusion |
      | 11  | build    | pull_request | 02:00:00 | 02:06:00 | success    |
    And "alice" has approved the pull request 90 minutes after it was opened
    And the agent has run "aoni next", which merged the pull request, and the other clone found it merged before that ended
    And the other clone has run "aoni telemetry sync", which passed
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs the query 2 of "2. Where work waits"
    Then it prints
      """
      {"workflow": "build", "event": "pull_request", "attempts": 2, "changes": 1, "failed": 1, "median_minutes": 4}
      {"reviewers_on_github": 1, "changes": 1, "median_hours_from_opened_to_approved": 1.5}
      """

  @skip
  @sha:720f81c599b5
  Scenario: What a clone and its copy each recorded of one change under one id is told as one
    Given a git repository with "greeting" committed on the branch "master"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the branch "add-greeting" created from "master" 3 days ago
    And "greeting" changed and committed on the branch
    And the scope of the change has been agreed
    And another clone, copied from this one with its change under way
    And in both clones a question has been asked
    And in both clones the question has been answered
    And in both clones the work of the change has been declared done
    And in both clones the review has found no findings
    And in both clones the change has been approved
    And the pull request 1 has been open for 2 days
    And the agent has run "aoni next", which merged the pull request, and the other clone found it merged before that ended
    And the other clone has run "aoni telemetry sync", which passed
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs the query 2 of "3. Where tokens go" for the file "aoni"
    Then it prints
      """
      {"pull_request": 1, "branch": "add-greeting", "version": "dev", "began": "3 days ago", "merged": "during the scenario",
       "hours": "72 to 72.5", "lines": 2, "check_minutes": null, "reviews": 2, "musts": 0, "missed": 0,
       "policy_musts": null, "policy_missed": null, "sent_back": 0}
      """
    And its "merged" is the "seen-at" of the change-merge record with "reviewers"
    And the query 1 of "2. Where work waits" prints
      """
      {"state": "AgentReview", "entries": 1, "changes": 1, "hours": "0 to 0.5", "median_hours": "0 to 0.5", "inexact": 0, "last": 0}
      {"state": "Asking", "entries": 1, "changes": 1, "hours": "0 to 0.5", "median_hours": "0 to 0.5", "inexact": 0, "last": 0}
      {"state": "Editing", "entries": 2, "changes": 1, "hours": "0 to 0.5", "median_hours": "0 to 0.5", "inexact": 0, "last": 0}
      {"state": "HumanReview", "entries": 1, "changes": 1, "hours": "0 to 0.5", "median_hours": "0 to 0.5", "inexact": 0, "last": 0}
      {"state": "Merged", "entries": 1, "changes": 1, "hours": null, "median_hours": null, "inexact": 0, "last": 1}
      {"state": "PR", "entries": 1, "changes": 1, "hours": "0 to 0.5", "median_hours": "0 to 0.5", "inexact": 1, "last": 0}
      {"state": "Scoping", "entries": 1, "changes": 1, "hours": "72 to 72.5", "median_hours": "72 to 72.5", "inexact": 0, "last": 0}
      """
    And the query 1 of "1. Where the policies have holes" prints
      """
      {"policy": "functions", "reviews": 2, "found": 0, "disputed": 0, "kept": 0, "missed": 0}
      {"reviews": 2, "changes_reviewed": 1, "changes_seen_by_human": 1, "threads": 0, "shift_right": 0, "questions": 1}
      """

  @skip
  @sha:254b57a1e184
  Scenario: What was not recorded of a merged change is not made up
    Given a git repository with "greeting" committed on the branch "master"
    And a policy "functions" for review
    And the branch "add-greeting" created from "master" 3 days ago
    And "greeting" changed and committed on the branch
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the telemetry has been lost
    And the pull request 1 has been open for 1 days
    And the agent has run "aoni next"
    And the branch "add-farewell" created from "master" 2 days ago
    And "farewell" changed and committed on the branch
    And the telemetry can no longer be read or written
    And the scope of the change has been agreed
    And a check "lint" that makes the telemetry readable and writable again
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent has run "aoni review --reply 1" with the input {"stance": "push-back", "grounds": "The scope says so", "severity": "must", "policy": "functions"}
    And the telemetry can no longer be read or written
    And the human's resolution of thread 1 has been recorded
    And the telemetry can be read and written again
    And the change has been approved
    And the pull request 2 has been open for 1 days
    And the agent has run "aoni next"
    When the agent runs the query 2 of "3. Where tokens go" for the file "policies/functions"
    Then it prints
      """
      {"pull_request": 1, "branch": "add-greeting", "version": "32d417cea3c690ee", "began": null, "merged": "during the scenario",
       "hours": null, "lines": 2, "check_minutes": null, "reviews": null, "musts": null, "missed": null,
       "policy_musts": null, "policy_missed": null, "sent_back": 0}
      {"pull_request": 2, "branch": "add-farewell", "version": "32d417cea3c690ee", "began": null, "merged": "during the scenario",
       "hours": null, "lines": 1, "check_minutes": "0 to 0.1", "reviews": 1, "musts": 0, "missed": 0,
       "policy_musts": 0, "policy_missed": 0, "sent_back": 0}
      """
