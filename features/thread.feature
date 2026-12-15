Feature: Discussing the change in threads in HumanReview
  In HumanReview the human and the authoring agent discuss the diff line by
  line in threads (docs/design.md 4.5). Until a review screen exists, the
  human comments, answers and resolves in the conversation, and the agent
  relays what the human said to aoni, as it relays an approval with aoni
  approve. aoni cannot tell who runs a command, so it does as aoni approve
  does: the command says whose words it records, and the agent runs a
  command of the human only once the human has said so in the conversation.

  The human's words go through aoni answer, which already records them in
  Asking, Stuck and HumanReview; no command is added for them. In
  HumanReview it reads, beside the "answer" that holds the human's words:
  an "at" to open a thread with a comment on lines of the diff; a "thread"
  to answer in an open thread; a "thread" with the "choice" "resolve" to
  resolve it; or the "choice" "abandon", as before. The "at" is the
  position the review screen gives (docs/design.md 4.6),
  {"file", "side", "start", "end"}: "side" is "old" or "new", and "start"
  and "end" are the first and last lines of the range, from 1, with "end"
  no smaller than "start"; a comment on one line has "start" equal to
  "end". An answer with none of these, or with "at" and "thread" together,
  is rejected.

  The agent's words go through aoni review, as its settlement of a finding
  of AgentReview does: aoni review --reply <thread> reads
  {"stance", "grounds"} from stdin. The "stance" is one of "agree",
  "push-back" and "ask", and the "grounds" are not empty. A reply has no
  way to resolve: only aoni answer resolves a thread, so only the human's
  words do.

  Input that is not valid is rejected as aoni answer rejects it: an
  unknown key, a missing key, an empty string, a value of the wrong type,
  and input that is not one JSON object exit 1 with nothing on stdout and
  the reason on stderr, and the ledger stays as it was. So do a thread that
  is not open, as one resolved or never opened, and a stance other than the
  three. Once resolved, a thread takes no more entries; the human opens a
  new one instead.

  Outside HumanReview there is no thread. aoni review --reply is refused in
  every other state, as Scoping, Asking, Stuck, Editing, AgentReview and
  PR, even when the change was sent back to Editing from a thread. In Asking and Stuck aoni answer
  reads the answer to the question and the direction of the human, which
  hold no "at" and no "thread": an answer with either is rejected. Both
  refuse as the commands refuse outside their states: they exit 1 with
  nothing on stdout and the reason on stderr, and the ledger stays as it
  was.

  The threads belong to the round of HumanReview, the review the change
  entered it from, and are numbered from 1 in the order they were opened,
  as the findings of a review are. In HumanReview aoni next lists under
  "threads" the open threads of the round, each with its "id", its "at"
  and its "entries" in order: the human's words as {"answer"} and the
  agent's replies as {"stance", "grounds"}, as each was recorded. An open
  thread whose last entry is the human's awaits the agent's reply. As in
  AgentReview while findings await settlement, there is no "action".

  aoni approve is refused while a thread of the round is open: it exits 1
  with nothing on stdout, and the change stays in HumanReview. A thread is
  to be fixed when the last reply of the agent in it takes the stance
  "agree": the agent has said what it will fix, and the human resolved the
  thread after it. Once every thread of the round is resolved and one of
  them is to be fixed, the change returns to Editing. Otherwise it stays
  in HumanReview until aoni approve moves it on. The threads stay in the
  ledger: when the change comes back to HumanReview from a new review, a
  new round starts with no thread, and the threads of an earlier round
  neither hold back the approval nor send the change back to Editing
  again.

  @sha:f0188577ed4c
  Scenario: A comment of the human on lines of the diff opens a thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni answer" with the human's comment on a line
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment alone

  @sha:ba2c492b3abd
  Scenario Outline: A comment of the human that is not valid opens no thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni answer" with the human's comment but <flaw>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no open thread

    Examples:
      | flaw                             |
      | no file                          |
      | no side                          |
      | a side other than old and new    |
      | a first line of 0                |
      | a last line before the first     |
      | an unknown key in its position   |
      | an empty answer                  |

  @sha:19e48c1acc38
  Scenario: A comment of the human with a position in an open thread is rejected
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni answer" with the human's comment but thread 1 beside its position
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment alone

  @sha:46e0327c2b50
  Scenario Outline: A reply of the agent with one stance and grounds is added to the thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni review --reply 1" with a reply that takes the stance <stance>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment and the reply that takes the stance <stance>

    Examples:
      | stance    |
      | agree     |
      | push-back |
      | ask       |

  @sha:e0aa1884065c
  Scenario Outline: A reply of the agent that is not valid leaves the thread as it was
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni review --reply 1" with a reply but <flaw>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment alone

    Examples:
      | flaw                      |
      | no stance                 |
      | no grounds                |
      | empty grounds             |
      | the stance understood     |
      | the stance resolve        |
      | a choice to resolve       |
      | input that is not JSON    |

  @sha:56449d3faa5f
  Scenario Outline: A thread never opened takes no entry
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni <command>" with <input>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" lists thread 1 open with the human's comment alone

    Examples:
      | command          | input                                 |
      | review --reply 2 | a reply that takes the stance agree   |
      | answer           | the human's answer in thread 2        |
      | answer           | the human's resolution of thread 2    |

  @sha:33f2749842b1
  Scenario: The human's answer is added to the thread after the reply
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    When the agent runs "aoni answer" with the human's answer in thread 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment, the reply that takes the stance push-back and the human's answer

  @sha:4df508be4e33
  Scenario: Approving while a thread is open leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment and the reply that takes the stance push-back

  @sha:40f92d52b3a0
  Scenario Outline: Resolving the last thread with no agreeing reply leaves the change in HumanReview for approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance <stance> has been recorded
    When the agent runs "aoni answer" with the human's resolution of thread 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no open thread

    Examples:
      | stance    |
      | push-back |
      | ask       |

  @sha:66e9ee0dec73
  Scenario: Resolving the last thread after an agreeing reply returns the change to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    When the agent runs "aoni answer" with the human's resolution of thread 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:60a5d5ae99f5
  Scenario: A thread whose last reply pushes back after an agreement is not to be fixed
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the human's answer in thread 1 has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"

  @sha:cd79487e3ac7
  Scenario: Resolving a thread to be fixed while another is open keeps the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the human's comment on another line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    When the agent runs "aoni answer" with the human's resolution of thread 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 2 open with the human's comment on another line alone

  @sha:89d02397f0dc
  Scenario Outline: A resolved thread takes no more entries
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni <command>" with <input>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no open thread

    Examples:
      | command          | input                                 |
      | review --reply 1 | a reply that takes the stance agree   |
      | answer           | the human's answer in thread 1        |
      | answer           | the human's resolution of thread 1    |

  @sha:0670d239e052
  Scenario: Back in HumanReview after the fix, a new round starts with no thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the human's resolution of thread 1 has been recorded
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And "aoni next" lists no open thread

  @sha:65d0ea95ffe8
  Scenario: The resolved threads of an earlier round do not hold back the approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the human's resolution of thread 1 has been recorded
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"

  @skip
  @sha:12cc83af31b6
  Scenario: Replying in a thread in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni review --reply 1" with a reply that takes the stance agree
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @skip
  @sha:59c55fd2571c
  Scenario: Replying in a thread in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni review --reply 1" with a reply that takes the stance agree
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @skip
  @sha:62d839bee76b
  Scenario: Replying in a thread in Stuck leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni review --reply 1" with a reply that takes the stance agree
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Stuck"

  @skip
  @sha:1cc177bc5c0c
  Scenario: Replying in a thread in Editing leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni review --reply 1" with a reply that takes the stance agree
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @skip
  @sha:284ed02b7950
  Scenario: Replying in a thread that sent the change back to Editing leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni review --reply 1" with a reply that takes the stance push-back
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @skip
  @sha:5c4e44106bc9
  Scenario: Replying in a thread in AgentReview leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review --reply 1" with a reply that takes the stance agree
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"

  @skip
  @sha:381e756df4ca
  Scenario: Replying in a thread in PR leaves the change in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    When the agent runs "aoni review --reply 1" with a reply that takes the stance agree
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "PR"

  @skip
  @sha:6e871829477a
  Scenario Outline: An answer with a position or a thread in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni answer" with <input>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

    Examples:
      | input                              |
      | the human's comment on a line      |
      | the human's answer in thread 1     |
      | the human's resolution of thread 1 |

  @skip
  @sha:45b7b3d467fd
  Scenario Outline: An answer with a position or a thread in Stuck leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni answer" with <input>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Stuck"

    Examples:
      | input                              |
      | the human's comment on a line      |
      | the human's answer in thread 1     |
      | the human's resolution of thread 1 |
