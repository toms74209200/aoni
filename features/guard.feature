Feature: Declaring the work of the change done
  aoni guard task runs every check configured in .aoni/checks/<name>.toml,
  each with its command, and moves the change on the current branch from
  Editing to AgentReview when they all pass. A check that exits 1 sends the
  work back to the agent; a check that exits with any other code misbehaved
  and is told to the human.

  @skip
  Scenario: On the default branch there is no change to declare done
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  Scenario: On a detached HEAD there is no change to declare done
    Given a git repository on a detached HEAD
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  Scenario: Declaring done with no checks configured moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @skip
  Scenario: Declaring done with every check passing moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And a check "test" that exits 0
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @skip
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

  @skip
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

  @skip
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

  @skip
  Scenario: Declaring done in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @skip
  Scenario: Declaring done in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @skip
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
