Feature: Recording the approval of the change
  Once the human approves the change in HumanReview in the conversation,
  aoni approve records the approval for the change on the current branch
  and moves it to Committing. The approval is the hash of the tree of the
  branch head, HEAD^{tree}: the change as committed on the branch, which
  the human reviewed. A change in the index or the working tree that is
  not committed is not in it, and aoni touches neither the index nor the
  history. In Committing, aoni next reports it under "approval". A change
  to the tree of the branch head after the approval voids it and sends the
  change back to Editing, while a rewrite of history that keeps the tree,
  such as an autosquash, keeps the approval.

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

  @skip
  @sha:84ab89d7592a
  Scenario: A change not committed on the branch is not in the approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And a file "notes.txt" staged and then changed in the working tree
    And an untracked file "draft.txt"
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And "aoni next" reports as "approval" the tree of the branch head
    And the index still stages "notes.txt" as it was staged
    And "draft.txt" is still untracked

  @skip
  @sha:2ae22bf13852
  Scenario: Approving leaves the branch at the commit it pointed at
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the commit the branch points at is recorded
    When the agent runs "aoni approve"
    Then the exit code is 0
    And the branch still points at the recorded commit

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

  @skip
  @sha:1135250fb16e
  Scenario: A commit that changes the tree after the approval sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And "farewell.txt" changed and committed on the branch
    When the agent runs "aoni next"
    Then the exit code is 0
    And "aoni next" reports the state "Editing"

  @skip
  @sha:90ca530ca180
  Scenario: A squash that keeps the tree after the approval keeps the approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the last two commits on the branch have been squashed into one
    When the agent runs "aoni next"
    Then the exit code is 0
    And "aoni next" still reports the state "Committing"
    And "aoni next" reports as "approval" the tree of the branch head
