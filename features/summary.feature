Feature: Summarizing the change for its pull request
  In PR, while the branch head is not pushed, aoni next gives the "action"
  "open-pr" and the agent opens the pull request (next.feature). Beside it
  aoni next gives the "summary", a text the agent puts in the body of the
  pull request, so that what the change rests on outlives the ledger. The
  ledger is kept under .git and is lost with the clone, while the pull
  request stays on GitHub with the diff. This answers docs/design.md §6,
  where the decisions of a change whose HumanReview was skipped are to be
  shown for a later audit: the pull request is the one page every change
  leaves behind anyway, so it needs no page of aoni's own
  (docs/design.md 3.2, #119).

  aoni gives the "summary" with every "open-pr", whoever approved the
  change. A change a human reviewed loses its decisions and its threads
  with the clone too, and a summary given on a skip alone would leave the
  reader of a pull request to infer a skip from an absence; the approver
  in the summary tells the two apart. An "open-pr" given while a pull
  request is already open, as when the branch head is not among its
  commits, gives the "summary" as well. With any other "action", and in
  any other state, aoni next gives no "summary": the pull request is
  opened on "open-pr" alone.

  aoni neither opens nor edits the pull request, as it is no agent runner
  (docs/design.md 3.2) and sends no review content off the machine itself
  (thread.feature). The agent opens the pull request as before and writes
  its body, with the "summary" in it unchanged beside what the agent
  writes itself.

  The "summary" is a JSON string, as all of stdout is JSON, and holds
  Markdown, as GitHub reads the body of a pull request: one fenced code
  block of notes, and nothing else. The notes are those of the review
  screen (screen.feature), in the same form, so one rendering serves both:
  a note opens with a line that says what it is, followed by one line
  "<key>: <value>" for each field the ledger holds and one for each item
  of a field that is a list, the keys written as aoni reads them (#368).
  The notes are separated by an empty line. A code block shows its lines
  as they are written, so Markdown in the words of the human or of the
  agent is not rendered, and each "<key>: <value>" stays on its own line,
  where plain lines would run together into one paragraph. Headings and
  lists of Markdown would be a second rendering beside the notes, and a
  JSON object of the fields would leave each agent to render it in its own
  way. The fence is a run of backticks one longer than the longest run of
  backticks in the notes, and at least three: a fence is closed only by a
  run at least as long as the one that opened it, so no line of the notes
  ends the block early. The "summary" is the opening fence, a line break,
  the notes, a line break and the closing fence.

  The notes come in this order:
  - The decisions, as the review screen shows them: the note "Scoping" of
    the decisions aoni agree recorded last, with "skip_human_review" only
    when it is true, then a note "Asking" for each question the human has
    answered, in the order they were asked. The directions of Stuck are
    left out, as the screen leaves them out.
  - The findings of the approved round, as the review screen shows them:
    those of the review whose tree the approval binds, the latest review,
    each in a note that opens with "AgentReview <severity>, <resolution>",
    in the order of their ids. The findings of earlier reviews are
    superseded (review.feature), and concern trees that are not merged.
  - The threads of the approved round of HumanReview, those of the review
    the round entered HumanReview from, in the order of their ids. The
    note of a thread opens with "HumanReview" and holds the "file",
    "side", "start" and "end" of its "at", then each entry in the order it
    was recorded, with its fields: the human's words as "answer", followed
    by "choice" when they resolve the thread, and the agent's replies as
    "stance" and "grounds"; each entry is followed by its "severity" and
    its "shift-right" when it gives them. The latest of each is what the
    thread concluded, as thread.feature reads them. Every thread of the
    approved round is resolved, since aoni approve is refused while one is
    open. The threads of earlier rounds are left out, as the findings of
    earlier reviews are: they concern trees changed since, while the
    threads of the approved round are what the human said of the tree
    that is merged.
  - The note "Approval", with the "tree" the approval binds, its "by",
    "human" or "rule", and, for an approval by the rules, a line "rules"
    for each rule it names, as the ledger records them. An approval recorded
    before aoni recorded who gave it has no "by" (thread.feature), and its
    note has no line "by", as a note has a line only for a field the ledger
    holds: the missing "by" is how an unknown approver reads.

  A part with nothing in it shows no note: a change with no question
  answered has no note "Asking", one whose approved review found nothing
  has no note "AgentReview", and one that skipped HumanReview, or whose
  approved round had no thread, has no note "HumanReview". A line saying
  that a part is empty would be a wording of aoni's own, in one language,
  for what the absence of the note already says. A change in PR always has
  its decisions of Scoping, as no change leaves Scoping without them, and
  its approval.

  The "summary" is read from the ledger alone, as the notes are: it holds
  no time, no count and nothing read from GitHub, so two aoni next in the
  same state give the same "summary".

  The approval by the rules names the rules that let the change skip
  HumanReview, so that the pull request, and any later audit, tells which
  rules they were (#414). aoni review records them with the approval, as
  {"tree", "by": "rule", "rules": [...]}, and the note "Approval" shows
  them as it shows any list: "by: rule", then one line "rules: <name>" for
  each name, in the order the ledger records them.
  - A rule is named by the stem of its file under .shampoo/rules/, as
    "dependency-updates" for .shampoo/rules/dependency-updates.toml: the
    name aoni already reads the rules by, in their order, and names in its
    errors, the name shampoo gives them, and the one docs/design.md 4.7
    puts in the trailer "Aoni-Human-Review: skipped (dependency-updates)".
    The field "rule" in the file is a sentence that states the rule, not
    a name, and a field of aoni's own would be a second name to keep in
    step with the first, in a configuration aoni shares with shampoo
    (#72).
  - The rules named are every rule that applies, as review.feature reads
    "applies", and concerns a file the change changed, in the order of
    their names, as aoni reads them. With the change moved to PR, each of
    them is "never", or "agreed" under the agreement, so each one let some
    file skip HumanReview: naming only one would choose among them by a
    rule of its own, and the reader would not see that taking away the
    one named still leaves the change to the others. A rule that does not
    apply, and a rule whose paths no changed file falls under, let
    nothing skip and is not named.
  - A skip by an agreement at G1 is an approval by the rules as well: the
    agreement lowers "agreed" to "never" and nothing else, and a file no
    applying rule concerns still counts as "always", so no change skips
    HumanReview by the agreement alone. Its "by" stays "rule", and the
    rules it names include the "agreed" ones the agreement lowered. The
    agreement itself is told by the line "skip_human_review: true" of the
    note "Scoping", from the decisions where the ledger already records
    it, not by a second record of it in the approval.
  - An approval by the rules recorded before aoni named them has no
    "rules". It still reads, as an approval without "by" reads (#357): it
    approves its tree by the rules, and its note "Approval" has the line
    "by: rule" and no line "rules", as a note has a line only for a field
    the ledger holds. aoni does not look the names up again: the rules
    applied to the tree when the change left AgentReview, and the rules of
    the merged tree may differ. An approval by the human names no rule.

  @sha:b3594b59be99
  Scenario: A change approved by the human gives the summary of its decisions and its approval to open the PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping and of the approval by the human

  @sha:5b0d0ed6192d
  Scenario: An open-pr given while the pull request is open gives the summary as well
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with the commit before the branch head as its last
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping and of the approval by the human

  # The two scenarios below pass before aoni gives any "summary": they guard
  # that it is given with "open-pr" alone.
  @sha:80de1aca89ae
  Scenario: A change in a state other than PR gives no summary
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And stdout is JSON without "summary"

  @sha:0ffb397fdabf
  Scenario: A change in PR given an action other than open-pr gives no summary
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And stdout is JSON without "summary"

  @sha:15a19f3def01
  Scenario: The summary holds each question answered in Asking after the decisions of Scoping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    And the question has been answered
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping, of the answered question and of the approval by the human

  @sha:ecfe65fd5292
  Scenario: The summary holds the findings of the approved review and how each was settled
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as declined
    And the finding 2 has been settled as accepted
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping, of the imo finding declined, of the nit finding accepted and of the approval by the human

  @sha:e5774592f7f9
  Scenario: The summary leaves out the findings of a review before the approved one
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping, of the nit finding accepted and of the approval by the human

  @sha:ed2ffa0213f1
  Scenario: The summary holds the threads of the approved round of HumanReview with what each concluded
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as imo has been recorded
    And the human's resolution of thread 1 has been recorded
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping, of thread 1 read as imo and of the approval by the human

  # Its "approval by the rule" names the one rule the scenario commits,
  # "dependency-updates", now that the approval names its rules.
  @sha:96eab1cc264b @skip
  Scenario: A change that skipped HumanReview by an agreement gives the summary of the skip and of the approval by the rule
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "agreed" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the branch "update-dependencies" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping with the skip and of the approval by the rule

  @skip
  @sha:1ab87f9260b0
  Scenario: A change that skipped HumanReview by a rule gives the summary of the approval naming the rule
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the branch "update-dependencies" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping and of the approval by the rule "dependency-updates"

  @skip
  @sha:1249694441a4
  Scenario: The summary names every rule that let the change skip HumanReview in the order of their names
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "lock-files" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the branch "update-dependencies" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping and of the approval by the rules "dependency-updates" and "lock-files"

  @skip
  @sha:9bdd287b206c
  Scenario: The summary names no rule that does not apply
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "lock-files" with human review "never" on "go.sum" that does not apply committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the branch "update-dependencies" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping and of the approval by the rule "dependency-updates"

  @skip
  @sha:c6c8e29f8719
  Scenario: The summary names no rule whose paths the change left unchanged
    Given a git repository with "go.sum" and "go.mod" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "go-modules" with human review "never" on "go.mod" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the branch "update-dependencies" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping and of the approval by the rule "dependency-updates"

  @skip
  @sha:15787dbd869f
  Scenario: The summary of a change that skipped HumanReview by an agreement names the agreed rule beside a never rule
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "agreed" on "go.sum" that applies committed on the branch "master"
    And a rule "lock-files" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the branch "update-dependencies" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping with the skip and of the approval by the rules "dependency-updates" and "lock-files"

  @skip
  @sha:47a39ab6ac1e
  Scenario: The summary of an approval by the rules recorded without "rules" names no rule
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the ledger holds the approval by the rules without "rules"
    And the branch "update-dependencies" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping and of the approval by the rules with no rule named

  @sha:a32e0975d16a
  Scenario: The summary of a change approved without "by" in the ledger names no approver
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the ledger holds the approval without "by"
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block of the notes of the decisions of Scoping and of the approval with no approver

  @sha:35707038aaac
  Scenario Outline: The code block of the summary is fenced by a run longer than any run of backticks in its notes, and at least three
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed with a run of <run> backticks in its scope
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And the "summary" on stdout is a code block fenced by <fence> backticks of the notes of the decisions of Scoping with a run of <run> backticks and of the approval by the human

    Examples:
      | run | fence |
      | 0   | 3     |
      | 2   | 3     |
      | 3   | 4     |
      | 4   | 5     |

  @sha:e7b76deb5c41
  Scenario: Two aoni next in the same state give the same summary
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    And the question has been answered
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as declined
    And the finding 2 has been settled as accepted
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And "aoni next" gives the same "summary" again
