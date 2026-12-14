Feature: Asking a human a question the agent cannot settle
  aoni ask reads an open question from stdin and moves the change on the
  current branch to Asking. aoni answer reads the human's answer from stdin
  and returns the change to the state the question was asked from.

  @skip
  Scenario: On the default branch there is no change to ask about
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni ask" with a question
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  Scenario: On a detached HEAD there is no change to ask about
    Given a git repository on a detached HEAD
    When the agent runs "aoni ask" with a question
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  Scenario: On the default branch there is no question to answer
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni answer" with an answer
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  Scenario: On a detached HEAD there is no question to answer
    Given a git repository on a detached HEAD
    When the agent runs "aoni answer" with an answer
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @skip
  Scenario: Asking a question in Scoping moves the change to Asking
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with a question
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Asking"

  @skip
  Scenario: Asking a question in Editing moves the change to Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni ask" with a question
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Asking"

  @skip
  Scenario: Answering a question asked in Scoping returns the change to Scoping
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with an answer
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Scoping"

  @skip
  Scenario: Answering a question asked in Editing returns the change to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni answer" with an answer
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @skip
  Scenario: Asking with no input leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @skip
  Scenario Outline: Asking without one part of the question leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with a question but no <key>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key          |
      | decision     |
      | alternatives |
      | tradeoffs    |

  @skip
  Scenario: Answering with no input leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @skip
  Scenario: Answering with no open question leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni answer" with an answer
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @skip
  Scenario: Asking again while a question is open leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni ask" with a question
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"
