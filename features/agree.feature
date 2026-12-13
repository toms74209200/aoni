Feature: Recording the agreed scope of the change
  aoni agree reads the decisions agreed with a human in Scoping from stdin,
  and records them in the ledger for the change on the current branch.

  @skip
  Scenario: On the default branch there is no change whose scope to agree
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  Scenario: On a detached HEAD there is no change whose scope to agree
    Given a git repository on a detached HEAD
    When the agent runs "aoni agree" with the agreed decisions
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  Scenario: Agreeing with no input leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni agree" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @skip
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

  @skip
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
