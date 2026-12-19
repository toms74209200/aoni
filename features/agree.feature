Feature: Recording the agreed scope of the change
  aoni agree reads the decisions agreed with a human in Scoping from stdin,
  and records them in the ledger for the change on the current branch.

  It takes six decisions: "scope", "done_when" (the Definition of Done),
  "approach", "commit_plan", "why" and "why_not" (#668, #683). "why" says
  why this scope and approach, and "why_not" says what else was
  considered and why not, as a question of Asking holds its
  "alternatives" and "tradeoffs". They are the design history the pull
  request carries (summary.feature), so no agreement is made without
  them. Each is read as "scope" and "approach" are: a string, rejected
  when it is missing, empty, made only of white space or of another type,
  null among them, and the change stays in Scoping.

  aoni agree took "why" and "why_not" as optional before it required them
  (#685), and took neither before that. The agreements recorded then hold
  neither or one of them, and must still read: a reader shows a field the
  ledger holds and nothing for one it does not (next.feature,
  screen.feature, summary.feature). Requiring them is a rule of aoni
  agree, for what it records from now on, not of the ledger.

  Besides them, it takes the optional "skip_human_review", a
  boolean that records whether skipping human review was agreed at G1, as
  in docs/design.md 4.7: true records the skip; false, like its absence,
  records none. Any value but true and false, null among them, is rejected
  with the key named on stderr, and the change stays in Scoping.

  A change that a human rescoped in Stuck is in Scoping again. aoni agree
  then records the new decisions, which take the place of those agreed
  before, why, why_not and skip_human_review among them, for everything
  that reads them, and moves the change to Editing, as it does with the
  first scope. The new decisions are read as the first are, "why" and
  "why_not" required among them: a rescope is the moment the design
  changes, and its why is the one the pull request is to carry. The
  earlier decisions stay in the ledger.

  A decision, or an item of a list, made only of white space is rejected
  as an empty one is, as thread.feature states for every word of the human
  or the agent, and the change stays in Scoping.

  @sha:a4453324fdca
  Scenario: On the default branch there is no change whose scope to agree
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:7dd6ba62af6a
  Scenario: On a detached HEAD there is no change whose scope to agree
    Given a git repository on a detached HEAD
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:b2a706e23f86
  Scenario: Agreeing with no input leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @skip
  @sha:7336e34a0371
  Scenario Outline: Agreeing without one of the decisions leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions but no <key>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key         |
      | scope       |
      | done_when   |
      | approach    |
      | commit_plan |
      | why         |
      | why_not     |

  @sha:4bb2da49376d
  Scenario Outline: Agreeing with an empty decision leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions but an empty <key>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key         |
      | scope       |
      | done_when   |
      | approach    |
      | commit_plan |
      | why         |
      | why_not     |

  @sha:67741699fc88
  Scenario Outline: Agreeing with a decision of only white space leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions but <key> of only white space
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key      |
      | scope    |
      | approach |
      | why      |
      | why_not  |

  @sha:9ef9652f5f6d
  Scenario: Agreeing with input that is not JSON leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with input that is not JSON
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:d4a5fb790b5c
  Scenario: Agreeing with JSON that is not an object leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions inside a JSON array
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:7f15bd608780
  Scenario Outline: Agreeing with a decision of the wrong type leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions but <key> as <shape>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key         | shape    |
      | scope       | a list   |
      | done_when   | a string |
      | approach    | a list   |
      | commit_plan | a string |
      | why         | a list   |
      | why_not     | a list   |
      | why         | null     |
      | why_not     | null     |

  @sha:e50296a02619
  Scenario Outline: Agreeing with an empty item in a list leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions but <key> holding an empty item
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key         |
      | done_when   |
      | commit_plan |

  @sha:1dfaf3bd139a
  Scenario Outline: Agreeing with an item of only white space in a list leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions but an item of only white space in <key>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key         |
      | done_when   |
      | commit_plan |

  @sha:24a687eb6f0f
  Scenario: Agreeing again on a change already in Editing leaves it in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:e1e977efec21
  Scenario: Agreeing on a change in Asking leaves it in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:52b1ade0c13f
  Scenario: Agreeing on a branch created again under the name of an agreed change records its scope
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the branch "add-greeting" has been deleted and created again from the same commit a day later
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:65ea83be114d
  Scenario: A branch with its reflog disabled has no change whose scope to agree
    Given a git repository with the reflog disabled on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  @sha:8a73348bf733
  Scenario: Agreeing on the decisions with their reasons records the scope
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:baca8b0a81aa
  Scenario Outline: Agreeing with skip_human_review records the scope
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions and skip_human_review <value>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | value |
      | true  |
      | false |

  @sha:f6d22af67dec
  Scenario Outline: Agreeing with skip_human_review that is not a boolean leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with the agreed decisions and skip_human_review <value>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "skip_human_review"
    And "aoni next" still reports the state "Scoping"

    Examples:
      | value  |
      | "true" |
      | 1      |
      | null   |
      | [true] |

  @sha:9f2d0c3293b5
  Scenario: Agreeing on a change in Stuck leaves it in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 1
    And stdout is empty
    And stderr contains "Stuck"
    And "aoni next" still reports the state "Stuck"

  @sha:0f9b8dce84b6
  Scenario: Agreeing on the new scope after a rescope moves the change to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the human's choice to rescope has been recorded
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @skip
  @sha:0c3c728b200b
  Scenario Outline: Agreeing on the new scope after a rescope without one of the reasons leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the human's choice to rescope has been recorded
    When the agent runs "aoni agree" with the agreed decisions but no <key>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key     |
      | why     |
      | why_not |
