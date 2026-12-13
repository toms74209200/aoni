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

  @sha:f3b6fd763bda
  Scenario: On the default branch there is no change to tell
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:a983b94208dc
  Scenario: On a detached HEAD there is no change to tell
    Given a git repository on a detached HEAD
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:936c2b9570f5
  Scenario: Without a remote every branch is a change branch
    Given a git repository with no remote whose only branch is "master"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:c2528315a425
  Scenario: The default branch comes from the remote, not from its name
    Given a clone of a repository whose default branch is "trunk"
    And the agent has switched to a new branch "master"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:95d8386344c8
  Scenario: A clone with no ref to the remote HEAD has no default branch
    Given a clone of a repository whose default branch is "trunk"
    And the clone has no ref to the remote HEAD
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:8f3476e14633
  Scenario: The default branch is read from a remote not named origin
    Given a clone of a repository whose default branch is "trunk", with the remote named "upstream"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:afeac21cd7e2
  Scenario: The default branch is read from a remote whose name holds a slash
    Given a clone of a repository whose default branch is "trunk", with the remote named "foo/bar"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:e8c933b2e5bb
  Scenario: When remote HEADs disagree, the default branch of origin holds no change
    Given a clone of a repository whose default branch is "trunk"
    And a remote "upstream" whose default branch is "main"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:a7b6506a412b
  Scenario: When remote HEADs disagree, the default branch of upstream holds no change
    Given a clone of a repository whose default branch is "trunk"
    And a remote "upstream" whose default branch is "main"
    And the agent has switched to the branch "main" of the remote "upstream"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:7dcf110398e7
  Scenario: A clone whose only remote is not origin and has no remote HEAD has no default branch
    Given a clone of a repository whose default branch is "trunk", with the remote named "upstream"
    And the clone has no ref to the remote HEAD
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @skip
  Scenario: A change whose scope has been agreed is in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"

  @skip
  Scenario: A scope agreed on one branch leaves another branch in Scoping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the agent has switched to a new branch "add-farewell"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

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
