Feature: Recording the approval of the change
  Once the human approves the change in HumanReview in the conversation,
  aoni approve records the approval for the change on the current branch
  and moves it to PR. The approval is the hash of the tree of the
  branch head, HEAD^{tree}: the change as committed on the branch, which
  the human reviewed. A change in the index or the working tree that is
  not committed is not in it, and aoni touches neither the index nor the
  history. In PR, aoni next reports it under "approval". A change
  to the tree of the branch head after the approval voids it and sends the
  change back to Editing, while a rewrite of history that keeps the tree,
  such as an autosquash or a rebase that changes nothing, keeps the
  approval: the same tree needs no new review. While a thread of the round
  of HumanReview is open, aoni approve is refused (thread.feature).

  The same holds before the approval. HumanReview shows the tree that the
  review of the round recorded, the tree AgentReview reviewed. A commit
  that changes the tree of the branch head away from it in HumanReview,
  such as a fix the agent made early, ends the round once no thread of it
  is open: aoni next reports Editing, as after a change to an approved
  tree, and aoni approve is refused there. The agent declares the work
  done and AgentReview reviews the new tree, so no tree that no agent
  reviewed is approved. A rewrite of history that keeps the tree, such as
  a rebase that changes nothing, keeps the change in HumanReview, and the
  approval goes through. The state is read from the tree of the branch head
  each time: a commit reverted back to the reviewed tree leaves the change
  in HumanReview as if nothing had moved.

  The PR shows no commit of a fix made during review. A commit on the
  branch since its creation whose subject starts with "fixup!" or
  "squash!" refuses the approval, until git rebase --autosquash squashes
  it: aoni approve exits 1 with nothing on stdout, names the commit on
  stderr, and the change stays in HumanReview. A subject that has the
  word elsewhere, and a commit made before the branch was created, do not
  refuse it.

  aoni approve keeps the approved tree reachable as aoni review keeps the
  tree it reviewed (review.feature): it points the ref
  refs/aoni/changes/<branch>/<change>/approvals/<review> at the commit of
  the branch head it approved, beside the record of the approval, so that
  the tree outlives the autosquash before the push, and a later round of
  HumanReview can run from it (thread.feature).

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

  @sha:b7552cda5374
  Scenario: Approving in HumanReview moves the change to PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"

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

  @sha:7a6cbddc2204
  Scenario: Approving again in PR leaves the change in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "PR"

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

  @sha:41e55d6db61b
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
    And "aoni next" still reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @skip
  @sha:320b86b98bd0
  Scenario: Approving keeps the approved tree under a ref of aoni's own
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And the ref "approvals/0" of the change points at a commit whose tree is the tree of the commit "Change greeting.txt"

  @skip
  @sha:06909d92daab
  Scenario: A rebase that keeps the tree after the approval keeps the approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch has been rebased onto "master" with every commit rewritten
    When the agent runs "aoni next"
    Then the exit code is 0
    And "aoni next" still reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @skip
  @sha:5253a1cb4023
  Scenario: A commit that changes the tree in HumanReview sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And "farewell.txt" changed and committed on the branch
    When the agent runs "aoni next"
    Then the exit code is 0
    And "aoni next" reports the state "Editing"

  @skip
  @sha:bdee1c98aba3
  Scenario: Approving after a commit that changes the tree in HumanReview leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And "farewell.txt" changed and committed on the branch
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @skip
  @sha:d894b7cb9ba2
  Scenario: Declaring done after a commit that changes the tree in HumanReview moves the change to AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And "aoni next" reports the state "AgentReview"

  @skip
  @sha:e8e5547e7503
  Scenario: A rebase that keeps the tree in HumanReview lets the approval through
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the branch has been rebased onto "master" with every commit rewritten
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @skip
  @sha:6030b54a2c47
  Scenario: A commit reverted back to the reviewed tree in HumanReview keeps the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And "farewell.txt" changed and committed on the branch
    And the last commit on the branch has been reverted
    When the agent runs "aoni next"
    Then the exit code is 0
    And "aoni next" reports the state "HumanReview"

  @skip
  @sha:4d0b3fc86be9
  Scenario: A commit reverted back to the reviewed tree in HumanReview lets the approval through
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And "farewell.txt" changed and committed on the branch
    And the last commit on the branch has been reverted
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:7833a1c8526a
  Scenario Outline: A fixup commit on the branch refuses the approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And "farewell.txt" changed and committed on the branch as "<subject>"
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr names the commit "<subject>"
    And "aoni next" still reports the state "HumanReview"

    Examples:
      | subject                     |
      | fixup! Change greeting.txt  |
      | squash! Change greeting.txt |

  @sha:93d768cd4dd8
  Scenario Outline: A subject with the word after its start does not refuse the approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch as "<subject>"
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"

    Examples:
      | subject                          |
      | Refuse fixup! commits before PR  |
      | Refuse squash! commits before PR |

  @sha:f9e9fd8a9270
  Scenario: A fixup commit made before the branch was created does not refuse the approval
    Given a git repository with "greeting.txt" committed on the branch "master"
    And "greeting.txt" changed and committed on the branch as "fixup! Initial commit"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"

  @sha:8abfe6fc60d1
  Scenario: An autosquash of the fixup commit lets the approval through
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And "farewell.txt" changed and committed on the branch as "fixup! Change greeting.txt"
    And the work of the change has been declared done
    And the review has found no findings
    And the fixup commits have been squashed with git rebase --autosquash
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:9a9dca415efc
  Scenario: Approving in Stuck leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "Stuck"
    And "aoni next" still reports the state "Stuck"
