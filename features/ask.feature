Feature: Asking a human a question the agent cannot settle
  aoni ask reads an open question from stdin and moves the change on the
  current branch to Asking. aoni answer reads the human's answer from stdin
  and returns the change to the state the question was asked from.

  In Stuck, a human decides how the change goes on. aoni answer reads the
  direction the human gives, in the shape of an answer, records it as a
  decision, and returns the change to Editing, where the count of failed
  runs of aoni guard task starts again. aoni ask in Stuck asks nothing: it
  exits 1, names Stuck on stderr, and the change stays in Stuck.

  The human may instead rescope the change, as docs/design.md 4.3 has it.
  The agent records which way the human decided in the optional "choice"
  beside the "answer", which is still the human's own words: with no
  "choice" the change returns to Editing, as above, and with "rescope" it
  returns to Scoping, where aoni agree records the new scope. Any other
  "choice", null and a value that is not a string among them, is rejected
  with "choice" named on stderr, and the change stays in Stuck. A rescope
  starts the counts of failed runs and of reviews again, as any direction
  does. It removes nothing: the commits of the branch stay as they are,
  for the agent to rework in Editing under the new commit plan, since an
  approval binds a tree and not commits; and the ledger keeps what it
  recorded before, the earlier decisions among them, and the measures of
  the change, once it is merged, count its questions, reviews, failed
  runs and stops from both sides of the rescope.

  The human may also abandon the change, in Stuck and in HumanReview, and
  the agent records it with the "choice" "abandon". The change then ends:
  aoni next reports the state "Abandoned", with no "action" and without
  reading the pull request, so aoni merges nothing of it, and every other
  command exits 1, names Abandoned on stderr and records nothing. aoni
  closes nothing and removes nothing but the refs that keep the trees of
  the change, which every aoni next in Abandoned deletes, as many as are
  left (review.feature): the branch and its commits, a pull request left open
  and the ledger stay as they are, for the human to remove as they see
  fit. In HumanReview, aoni answer takes the "choice"
  "abandon", and the human's comments, answers and resolutions of the
  threads (thread.feature); an answer with none of them, or with
  "rescope", exits 1, and the change stays in HumanReview, which
  docs/design.md 4.3 leaves only through its threads, an approval or an
  abandon.

  A part of the question, or an "answer", made only of white space is
  rejected as an empty one is, as thread.feature states for every word of
  the human or the agent, and the change stays where it was.

  @sha:bfab28d10b33
  Scenario: On the default branch there is no change to ask about
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni ask" with a question
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:18568b3ccf31
  Scenario: On a detached HEAD there is no change to ask about
    Given a git repository on a detached HEAD
    When the agent runs "aoni ask" with a question
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:b630cec9d8b3
  Scenario: On the default branch there is no question to answer
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni answer" with an answer
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:8fa4902dd5e5
  Scenario: On a detached HEAD there is no question to answer
    Given a git repository on a detached HEAD
    When the agent runs "aoni answer" with an answer
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:3d715954e7f1
  Scenario: Asking a question in Scoping moves the change to Asking
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with a question
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Asking"

  @sha:03e78100d4c3
  Scenario: Asking a question in Editing moves the change to Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni ask" with a question
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Asking"

  @sha:05b886fb05ba
  Scenario: Asking a question after an approval voided by a commit moves the change to Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And "farewell.txt" changed and committed on the branch
    When the agent runs "aoni ask" with a question
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Asking"

  @sha:b912a8bcdfdf
  Scenario: Resetting the branch head to the approved commit after a void and a question keeps the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the approved commit has been recorded
    And "farewell.txt" changed and committed on the branch
    When the agent runs "aoni ask" with a question
    And the branch head is reset to the approved commit
    Then the exit code is 0
    And "aoni next" reports the state "Asking"

  @sha:acc18ce301c3
  Scenario: Answering a question asked in Scoping returns the change to Scoping
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with an answer
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Scoping"

  @sha:c3289fd7564f
  Scenario: Answering a question asked in Editing returns the change to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni answer" with an answer
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:ff339cc72a39
  Scenario: Asking with no input leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:abfb22741812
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

  @sha:1137007bc010
  Scenario: Answering with no input leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:5cffb679c8e1
  Scenario: Answering with no open question leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni answer" with an answer
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:4bc7dc1d23ef
  Scenario: Asking again while a question is open leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni ask" with a question
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:8ebae0adefd6
  Scenario Outline: Asking with an empty part of the question leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with a question but an empty <key>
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
  @sha:a8cc543484df
  Scenario Outline: Asking with a part of the question of only white space leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with a question but <key> of only white space
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key          |
      | decision     |
      | alternatives |
      | tradeoffs    |

  @sha:73f243e4282c
  Scenario: Answering with an empty answer leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with an empty answer
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:d7ce3af5a4e9
  Scenario: Answering with an empty JSON object leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with an empty JSON object
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @skip
  @sha:1c6635fe3128
  Scenario: Answering with an answer of only white space leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with an answer of only white space
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:317eb29e9dbf
  Scenario: Answering in Editing with no open question leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni answer" with an answer
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:1d6aae099c59
  Scenario: Asking with input that is not JSON leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with a question that is not JSON
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:6dfec6317ef6
  Scenario: Answering with input that is not JSON leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with an answer that is not JSON
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:c42ec4dd816a
  Scenario: Asking with JSON that is not an object leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with a question inside a JSON array
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:ea8564e80d20
  Scenario: Answering with JSON that is not an object leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with an answer inside a JSON array
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:e791f9449f13
  Scenario Outline: Asking with a part of the question of the wrong type leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni ask" with a question but <key> of the wrong type
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

    Examples:
      | key          |
      | decision     |
      | alternatives |
      | tradeoffs    |

  @sha:7d924d9bf919
  Scenario: Answering with an answer of the wrong type leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni answer" with an answer of the wrong type
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:61cd645a5020
  Scenario: Answering in Stuck with the direction of the human returns the change to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni answer" with an answer
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:eac4b7d2fc94
  Scenario Outline: Answering in Stuck with input that is not a valid answer leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni answer" with <input>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Stuck"

    Examples:
      | input                         |
      | no input                      |
      | an empty answer               |
      | an empty JSON object          |
      | an answer that is not JSON    |
      | an answer inside a JSON array |
      | an answer of the wrong type   |

  @skip
  @sha:118b9fe4d492
  Scenario: Answering in Stuck with an answer of only white space leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni answer" with an answer of only white space
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Stuck"

  @sha:b73a010293d9
  Scenario: Asking a question in Stuck leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni ask" with a question
    Then the exit code is 1
    And stdout is empty
    And stderr contains "Stuck"
    And "aoni next" still reports the state "Stuck"

  @sha:b44ef2862174
  Scenario: Answering in Stuck with an answer to rescope returns the change to Scoping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni answer" with an answer to rescope
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Scoping"

  @sha:60e2817b2b31
  Scenario Outline: Answering in Stuck with a choice that is not valid leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni answer" with an answer with <choice>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "choice"
    And "aoni next" still reports the state "Stuck"

    Examples:
      | choice                     |
      | an unknown choice          |
      | a null choice              |
      | a choice of the wrong type |

  @sha:ce95fdc5839c
  Scenario: Answering in Stuck with an answer to abandon ends the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni answer" with an answer to abandon
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Abandoned"

  @sha:044dc479fff9
  Scenario: Answering in HumanReview with an answer to abandon ends the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni answer" with an answer to abandon
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Abandoned"

  @sha:464cdf51d7b4
  Scenario: Answering in HumanReview with an answer to rescope leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni answer" with an answer to rescope
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"

  @sha:4a4dab74b0d8
  Scenario: Answering in HumanReview with an answer without a choice leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni answer" with an answer
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"

  @sha:de80088318f5
  Scenario Outline: A command on an abandoned change leaves it abandoned
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the human's choice to abandon has been recorded
    When the agent runs "aoni <command>" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr contains "Abandoned"
    And "aoni next" still reports the state "Abandoned"

    Examples:
      | command                     |
      | agree                       |
      | ask                         |
      | answer                      |
      | guard task                  |
      | review                      |
      | review --resolve 1 accepted |
      | approve                     |
