Feature: Recording the approval of the change
  Once the human approves the change in HumanReview in the conversation,
  aoni approve records the approval for the change on the current branch
  and moves it to Committing. The approval is the hash of the tree of the
  working tree, untracked files included and .gitignore followed, which
  aoni computes in an index of its own, touching neither the index nor
  the history. Files already tracked stay in the approval even when they
  match .gitignore. In Committing, aoni next reports it under "approval".

  @sha:da3ccee155b6
  Scenario: On the default branch there is no change to approve
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:016a525d07e6
  Scenario: On a detached HEAD there is no change to approve
    Given a git repository on a detached HEAD
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:6d0cf3465961
  Scenario: Approving in HumanReview moves the change to Committing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Committing"

  @sha:09569bed2750
  Scenario: The approval is the tree of the working tree with its untracked files
    Given a git repository on the branch "add-greeting"
    And a file "greeting.txt" staged and then changed in the working tree
    And an untracked file "notes.txt"
    And a file "build.log" ignored by .gitignore
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And "aoni next" reports as "approval" the tree of the working tree
    And the index still stages "greeting.txt" as it was staged
    And "notes.txt" is still untracked
    And the branch "add-greeting" still points at the commit it was created from

  @sha:0c48cf90ddcc
  Scenario: A tracked file matching .gitignore stays in the approval
    Given a git repository on the branch "add-greeting"
    And a file "vendor.lock" matching .gitignore committed with "git add -f" and then changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And the approval holds "vendor.lock" as it is in the working tree

  @skip
  @sha:338e754dcdcb
  Scenario: A staged file matching .gitignore is in the approval
    Given a git repository on the branch "add-greeting"
    And a file "vendor.lock" matching .gitignore staged with "git add -f" and then changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And the approval holds "vendor.lock" as it is in the working tree

  @skip
  @sha:e0e2a17f7de8
  Scenario: A file matching .gitignore untracked with "git rm --cached" is not in the approval
    Given a git repository on the branch "add-greeting"
    And a file "vendor.lock" matching .gitignore committed with "git add -f" and then untracked with "git rm --cached"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And the approval does not hold "vendor.lock"

  @sha:5ae993c5d9ea
  Scenario: Approving in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:8260581725e8
  Scenario: Approving in Editing leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:16146f988539
  Scenario: Approving in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:ad7d9eff6f6f
  Scenario: Approving in AgentReview leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"

  @sha:e29b29d9054a
  Scenario: Approving again in Committing leaves the change in Committing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Committing"
