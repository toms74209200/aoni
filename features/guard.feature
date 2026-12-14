Feature: Declaring the work of the change done
  aoni guard task runs every check configured in .aoni/checks/<name>.toml,
  each with its command run through a shell from the root of the
  repository, and moves the change on the current branch from Editing to
  AgentReview when they all pass. A check that exits 1 sends the work back
  to the agent; a check that exits with any other code, such as a command
  the shell cannot find or run, misbehaved and is told to the human.

  @skip
  @sha:d432682a392f
  Scenario: On the default branch there is no change to declare done
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  @sha:350c981c9a68
  Scenario: On a detached HEAD there is no change to declare done
    Given a git repository on a detached HEAD
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  @sha:1be3a3080ba2
  Scenario: Declaring done with no checks configured moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
  @sha:1b707f2c5038
  Scenario: Declaring done in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni guard task"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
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

  @skip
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
