Feature: Giving the decisions of the change for its pull request
  In PR, while the branch head is not pushed, aoni next gives the "action"
  "open-pr" and the agent opens the pull request (next.feature). Beside it
  aoni next gives the "decisions" of the change and a "prompt", which
  tells the agent to write them into the body of the pull request, so that
  what the change rests on outlives the ledger. The ledger is kept under
  .git and is lost with the clone, while the pull request stays on GitHub
  with the diff. The decisions of a change whose HumanReview was skipped
  are shown there for a later audit (docs/design.md 4.7): the pull
  request is the one page every change leaves behind anyway, so it needs
  no page of aoni's own (docs/design.md 3.2, #119).

  aoni gives the "decisions" and the "prompt" with every "open-pr",
  whoever approved the change. A change a human reviewed loses its
  decisions with the clone too, and decisions given on a skip alone would
  leave the reader of a pull request to infer a skip from an absence; the
  approver tells the two apart. An "open-pr" given while a pull request is
  already open, as when the branch head is not among its commits, gives
  them as well. With any other "action" in PR, aoni next gives neither:
  the pull request is opened on "open-pr" alone.

  aoni neither opens nor edits the pull request, as it is no agent runner
  (docs/design.md 3.2) and sends no review content off the machine itself
  (thread.feature). The agent opens the pull request as before and writes
  its body, the decisions among what it writes.

  aoni gives no text for the body (#739). A block of raw notes is hard to
  read for whoever reads the pull request, and it quotes the human's
  answers word for word, so the words said in the session would go public
  with the pull request. The agent writes the decisions in prose for the
  reader of the pull request, and the ledger keeps the raw records.

  The "decisions" are given in the shape aoni next gives them in Editing
  and HumanReview (next.feature), the keys the ledger keeps them under
  (#368): "scope", "done_when", "approach", "commit_plan", "why" and
  "why_not" of the decisions aoni agree recorded last, "why" and "why_not"
  when the ledger holds them, "skip_human_review", true or false, and
  "answers", every question the human has answered in Asking, in the
  order they were asked, each with its "decision", "alternatives",
  "tradeoffs" and "answer". The agent reads the decisions under one name
  and in one shape wherever aoni gives them; a name of its own here would
  give the agent the same decisions in two shapes.
  - In place of the "directions" of Editing and HumanReview, they hold the
    "approval", "decisions"."approval": who approved the change, in the
    shape the measures of the merged change record it (measure.feature):
    {"by": "human"} for an approval by the human, and
    {"by": "rule", "rules": [...]} for one by the rules that let the
    change skip HumanReview. Its tree is not among them, as it tells which
    tree was approved, not who approved it, and aoni next in PR gives it
    already as the "approval" beside the "decisions" (approve.feature). An
    approval recorded before aoni recorded who gave it has no "by"
    (thread.feature) and is {}: the missing "by" is how an unknown
    approver reads.
  - The directions of Stuck are left out: they are the human's own words,
    which the agent works from, not decisions of the design (next.feature).
    A rescope's new scope is in the decisions agreed after it.

  The "decisions" carry the design history of the change: each decision
  with its why and its why not, not the history of its reviews (#668).
  The findings of AgentReview and the threads of HumanReview are left out,
  though the human sees the findings in HumanReview (docs/design.md
  4.5): they are the history of the reviews, how the tree came to be
  approved, and what they settled is in the diff and the approval. A
  decision a review changed is recorded again where decisions are, in a
  question answered in Asking or in a new scope agreed after a rescope.

  The "prompt" tells the agent to write, in the body of the pull request
  and in its own words, for a reader of the pull request who was not in
  the session, what was decided, why, and why not the alternatives: the
  agreed decisions with their "why" and "why_not", and each of "answers"
  with its "alternatives" and "tradeoffs". It tells the agent to state
  who approved the change as "decisions"."approval" tells it by its "by",
  and, for an approval by the rules, the rules its "rules" names. It
  names that "approval" as "decisions"."approval", as the "approval"
  beside the "decisions" is the approved tree, which tells no approver.
  It tells the agent to quote no words of the human, the "answer" of a
  question among them, but to state what was decided, and to include
  nothing only the session should see. As the prompt of HumanReview does,
  it refers to the "decisions" rather than restating them: the agent
  reads them from the same JSON, and the prompt carrying them as well
  would give the agent the same data in two shapes.

  The "decisions" and the "prompt" are read from the ledger alone: they
  hold no time, no count and nothing read from GitHub, so two aoni next in
  the same state give the same "decisions" and the same "prompt".

  The approval by the rules names the rules that let the change skip
  HumanReview, so that the pull request, and any later audit, tells which
  rules they were (#414). aoni review records them with the approval, as
  {"tree", "by": "rule", "rules": [...]}, and the "approval" of the
  "decisions" gives them in the order the ledger records them.
  - A rule is named by the stem of its file under .shampoo/rules/, as
    "dependency-updates" for .shampoo/rules/dependency-updates.toml: the
    name aoni already reads the rules by, in their order, and names in its
    errors, the name shampoo gives them, and the one the measures of the
    merged change record (measure.feature).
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
    agreement itself is told by "skip_human_review": true, from the
    decisions where the ledger already records it, not by a second record
    of it in the approval.
  - An approval by the rules recorded before aoni named them has no
    "rules". It still reads, as an approval without "by" reads (#357): it
    approves its tree by the rules, and its "approval" is {"by": "rule"}.
    aoni does not look the names up again: the rules applied to the tree
    when the change left AgentReview, and the rules of the merged tree may
    differ. An approval by the human names no rule.

  @skip
  @sha:528a2eae7ebe
  Scenario: A change approved by the human gives the decisions of Scoping and its approval by the human to open the PR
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "human"}
      }
      """
    And stdout is JSON without "summary"

  @skip
  @sha:e27f98c617ac
  Scenario: An open-pr given while the pull request is open gives the decisions as well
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "human"}
      }
      """

  @skip
  @sha:00d85809edd1
  Scenario: A change in PR given an action other than open-pr gives no decisions and no prompt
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
    And stdout is JSON without "decisions"
    And stdout is JSON without "prompt"

  @skip
  @sha:ff3ce773f003
  Scenario: The decisions of an agreement recorded before aoni agree took why and why_not hold no key for them
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the ledger holds the last agreement without "why" and "why_not"
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "open-pr"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "human"}
      }
      """

  @skip
  @sha:d8b060041856
  Scenario: The decisions hold each question answered in Asking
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [
          {
            "decision": "Greet the user in English",
            "alternatives": "Greet the user in the language of the locale",
            "tradeoffs": "English needs no locale lookup; the locale fits users who do not read English",
            "answer": "Greet the user in English"
          }
        ],
        "approval": {"by": "human"}
      }
      """

  @skip
  @sha:ec536917fafa
  Scenario: The decisions leave out the findings of the approved review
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "human"}
      }
      """

  @skip
  @sha:601fed105035
  Scenario: The decisions leave out the threads of the approved round of HumanReview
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "human"}
      }
      """

  @skip
  @sha:fef20c9a4182
  Scenario: A change that skipped HumanReview by an agreement gives the decisions with the skip and the approval by the rule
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": true,
        "answers": [],
        "approval": {"by": "rule", "rules": ["dependency-updates"]}
      }
      """

  @skip
  @sha:53e6bccab3d2
  Scenario: A change that skipped HumanReview by a rule gives the approval naming the rule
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "rule", "rules": ["dependency-updates"]}
      }
      """

  @skip
  @sha:a2c615210044
  Scenario: The approval names every rule that let the change skip HumanReview in the order of their names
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "rule", "rules": ["dependency-updates", "lock-files"]}
      }
      """

  @skip
  @sha:79769408c1bc
  Scenario: The approval names no rule that does not apply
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "rule", "rules": ["dependency-updates"]}
      }
      """

  @skip
  @sha:f884b1e610ec
  Scenario: The approval names no rule whose paths the change left unchanged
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "rule", "rules": ["dependency-updates"]}
      }
      """

  @skip
  @sha:2e3fbbcbe58a
  Scenario: The approval of a change that skipped HumanReview by an agreement names the agreed rule beside a never rule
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": true,
        "answers": [],
        "approval": {"by": "rule", "rules": ["dependency-updates", "lock-files"]}
      }
      """

  @skip
  @sha:4923aaaa443e
  Scenario: The approval by the rules recorded without "rules" names no rule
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {"by": "rule"}
      }
      """

  @skip
  @sha:ff27d812c194
  Scenario: The approval of a change approved without "by" in the ledger names no approver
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
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "approval": {}
      }
      """

  @skip
  @sha:618ff1965756
  Scenario: The prompt of open-pr tells the agent to write the decisions and the approval in the body of the pull request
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
    And the "prompt" on stdout contains "decisions"
    And the "prompt" on stdout contains "why_not"
    And the "prompt" on stdout contains "answers"
    And the "prompt" on stdout contains ""decisions"."approval""

  @skip
  @sha:998f0a666a4c
  Scenario: The prompt of open-pr refers to the decisions without restating them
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
    And the "prompt" on stdout does not contain "Greet the user by name"
    And the "prompt" on stdout does not contain "The login name needs no argument"
    And the "prompt" on stdout does not contain "Greet the user in English"

  @skip
  @sha:c6433e3074d1
  Scenario: Two aoni next in the same state give the same decisions and the same prompt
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
    And "aoni next" gives the same "decisions" again
    And "aoni next" gives the same "prompt" again
