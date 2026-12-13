Feature: Telling the agent the state of the change
  aoni next reads the ledger and git, and tells the agent which state the
  change on the current branch is in.

  @sha:89ac1aed95bb
  Scenario: A branch with no recorded change is in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:721ac7b7ffdb
  Scenario: Outside a git repository the command reports its own failure
    Given a directory that is not a git repository
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @skip
  @sha:f3b6fd763bda
  Scenario: On the default branch there is no change to tell
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  @sha:a983b94208dc
  Scenario: On a detached HEAD there is no change to tell
    Given a git repository on a detached HEAD
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
