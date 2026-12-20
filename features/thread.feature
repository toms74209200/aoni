Feature: Discussing the change in threads in HumanReview
  In HumanReview the human and the authoring agent discuss the diff line
  by line in threads (docs/design.md 4.5). The human comments, answers and
  resolves in the form of HumanReview the project chooses, which the agent
  makes and opens (docs/design.md 4.6), or in the conversation; whatever
  the form, the agent relays what the human said to aoni, as it relays an
  approval with aoni approve. aoni cannot tell who runs a command, so it
  does as aoni approve does: the command says whose words it records, and
  the agent runs a command of the human only once the human has said so in
  the conversation.

  The human's words go through aoni answer, which already records them in
  Asking, Stuck and HumanReview; no command is added for them. In
  HumanReview it reads, beside the "answer" that holds the human's words:
  an "at" to open a thread with a comment on lines of the diff; a "thread"
  to answer in an open thread; a "thread" with the "choice" "resolve" to
  resolve it; or the "choice" "abandon", as before. The "at" names lines
  of the diff, as a diff viewer gives them,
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

  Words made only of white space say nothing, and are rejected as empty
  words are: the "grounds" of a reply, and the "answer" of a comment, of an
  answer in a thread and of a resolution. White space is what Unicode
  counts as white space, the ideographic space of a Japanese keyboard
  among it. This one rule holds wherever aoni rejects empty words of the
  human or the agent: the "answer" of aoni answer in Asking and Stuck and
  the parts of the question of aoni ask (ask.feature), the decisions of
  aoni agree and the items of their lists (agree.feature), and the fields
  of the findings of aoni review and the items of "cases"
  (review.feature). shampoo already rejects a question and the reason of a
  dispute made only of white space, and what shampoo has, aoni does the
  same way (#119). Names are not words: a file, a stance, a choice or a
  severity is read as it is.

  Grounds that only acknowledge, such as "understood", "OK.", "Noted!" or
  "will do", are taken as any other grounds: aoni keeps no list of them.
  docs/design.md 4.5 makes a reply that only says "understood" impossible
  by asking for a stance beside the grounds, and the stance says what the
  reply does: it agrees, pushes back or asks, and "understood" is no
  stance. A fixed list would be dodged by the next wording not on it, as
  "understood, will fix"; it would hard-code values for a case, against
  the overfitting policy; it would be a wording of aoni's own in one
  language (summary.feature); and shampoo has none (#119). Grounds that
  say little are left to the human, who reads them in the thread, answers
  them, and alone resolves it.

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
  thread whose last entry is the human's awaits the agent's reply. Once a
  thread of the round has been opened there is no "action" (next.feature),
  as in AgentReview while findings await settlement.

  aoni approve is refused while a thread of the round is open: it exits 1
  with nothing on stdout, and the change stays in HumanReview. A thread is
  to be fixed when the last reply of the agent in it takes the stance
  "agree": the agent has said what it will fix, and the human resolved the
  thread after it. Once every thread of the round is resolved and one of
  them is to be fixed, the change returns to Editing, once its tasks to
  file are filed too (below). Otherwise it stays
  in HumanReview until aoni approve moves it on. The threads stay in the
  ledger: when the change comes back to HumanReview from a new review, a
  new round starts with no thread, and the threads of an earlier round
  neither hold back the approval nor send the change back to Editing
  again.

  The agent fixes after the human resolves the threads. When a commit
  changes the tree of the branch head before then, away from the tree the
  review of the round recorded, the round goes on while a thread of it is
  open: only the human resolves a thread, so the change stays in
  HumanReview, its open threads are listed as before, and the "change"
  still runs to the reviewed tree. Once every thread of the round is
  resolved, and its tasks to file are filed (below), the change returns to
  Editing whether or not one of them is to be fixed, as a commit that
  changes the tree in HumanReview with no open
  thread does (approve.feature): AgentReview reviews the new tree before
  any human approves it.

  In HumanReview aoni next also gives the "change", {"from", "to"}, two
  trees for "git diff", as it does in AgentReview (next.feature), for the
  form of HumanReview to show (docs/design.md 4.5, 4.6). "to" is the tree
  recorded by the review the round entered HumanReview from, the tree
  AgentReview reviewed: code that no agent has reviewed is never shown to
  a human. "from" is the tree of the round before it, as the ledger
  records it: the latest earlier review that ended in an approval or in
  threads. When that review was approved, and a later change to the tree
  voided the approval, as a fix of CI or of a conflict does, "from" is the
  tree of the approval: the last approved tree. An approval that aoni
  review recorded under a "never" rule is passed over: no human saw that
  tree, so the human sees what no human has reviewed. Otherwise the
  threads of that review sent the change back to Editing, and "from" is
  the tree that review recorded: the tree the human last reviewed. While
  no earlier review ended so, the round is the first of HumanReview, and
  "from" is the tree of the commit the branch was created from: the human
  sees the whole change. A review that sent the change back with a must
  finding, or that a new review superseded in AgentReview, never reached a
  human, and is passed over.

  An approval recorded before aoni recorded who gave it has no "by", and
  nothing else in the ledger tells whether a human gave it or aoni review
  did under a "never" rule (#357). It is read as unknown, and "from" passes
  over it as it passes over an approval of a "never" rule: the human then
  sees more, never less. An approval whose "by" is "human" is taken as
  before. Read so, an approval without "by" still parses: it still approves
  its tree, and a change it approves is in PR (next.feature).

  The agent classifies what each thread concludes (docs/design.md 4.5), as
  the reviewer gives each finding its severity: a reply may carry, beside
  its stance and grounds, a "severity", one of "must", "imo", "nit" and
  "task", and a "shift-right", true when the thread started a design
  discussion that the recorded decisions do not cover. The agent reads the
  decisions, so the agent marks it. The human corrects either through aoni
  answer: an answer in a thread, or the resolution of one, may carry a
  "severity" or a "shift-right" too. A thread is classified by the latest
  "severity" given in it, and marked by the latest "shift-right", whoever
  gave it; only the human resolves, so the human has the last word. A
  severity other than the four, a "shift-right" that is not true or false,
  and either of them on a comment that opens a thread are rejected as
  input that is not valid. The four hold whatever the severities in use
  (review.feature): shampoo uses those only to narrow what its reviewing
  agent may find and has no thread of a human for them to narrow (#119),
  and a thread records what a human caught that AgentReview missed
  (measure.feature), which a setting for the reviewer does not bound. In
  HumanReview aoni next lists, on each open thread, its "severity" once
  one is given and its "shift-right" once one is given, as the human sees
  "read as must" (docs/design.md 4.5). Neither is required:
  a thread the human resolves before any reply has no one else to classify
  it, and the human is not asked to, so it counts as neither. A thread
  classified "task" becomes an issue as an accepted task finding does: the
  agent adds it to the task source. aoni opens no issue, as it sends no
  review content off the machine.

  A thread classified "must" is a must finding that AgentReview missed and
  only a human caught (measure.feature), a candidate for a new check or
  policy (docs/design.md 4.5). An entry that gives the "severity" "must",
  a reply of the agent or an answer or resolution of the human, may name
  beside it the "policy" the thread finds broken, in the key and the shape
  a must finding of aoni review names its policy (review.feature): the
  same thread then reads as the same finding, and shampoo records each
  must finding with its policy so that a policy often broken shows as a
  candidate (#119). The human may name it, and the agent relays it in
  the answer or the resolution, as it relays the "severity"; the human may
  also say only "must", and no policy is asked for. aoni does not check
  that a policy of that name exists: a thread may find broken a policy the
  project does not have yet, which is what it is a candidate for. A
  "policy" is a name, read as it is, and an empty one is rejected as any
  empty string is. A "policy" on an entry that gives no "severity" or a
  "severity" other than "must", as on a comment that opens a thread, is
  rejected as input that is not valid, as aoni review rejects a field not
  of its severity. The policy of a thread is the "policy" of the entry
  that gave its latest "severity", none when that entry named none: the
  policy goes with the classification it was given with, so a human who
  corrects a thread to "must" without naming a policy leaves it with
  none, whatever an earlier entry named. In HumanReview aoni next lists,
  on each open thread, its "policy" once it has one.

  A thread classified "task" when the human resolves it is a task to
  file. What counts is its classification then: the latest "severity"
  given in it, the one the resolution carries among them, as a resolved
  thread takes no more entries. So the human, who alone resolves, has the
  last word: a thread the agent read as "task" and the human resolved as
  "nit" is no task to file, and one the agent read as "imo" and the human
  resolved as "task" is one. An open thread is not one yet, as its
  discussion may still change its classification. In HumanReview aoni
  next lists under "tasks" the tasks to file of the round that are not
  filed yet, each as an open thread is listed under "threads", with its
  "id", its "at" and its "entries", so that the agent writes the task
  from the discussion.

  The agent files it as it settles an accepted task finding of
  AgentReview, as shampoo next asks of a task finding (#119): it adds the
  task to the task source first, then runs
  aoni review --resolve <thread> accepted, which marks the thread filed.
  aoni next then lists it no more, so the agent is told of it once. No
  command is added: in HumanReview no finding of AgentReview is left to
  settle, so --resolve there names a thread of the round, as --reply
  does. It resolves no thread, as only the human resolves one: it settles
  what the human resolved. "declined" is refused for a thread, as the
  human gave the classification the last word; an agent that reads the
  thread otherwise says so in the thread before the human resolves it.
  So are a thread still open, a thread that is not a task to file, a
  thread already filed and a thread the round does not hold: aoni review
  exits 1 with nothing on stdout and the reason on stderr, and the ledger
  stays as it was.

  A task not filed holds the change in HumanReview, as a finding left to
  settle holds it in AgentReview (review.feature) and as shampoo opens no
  pull request before every task finding is settled. aoni approve is
  refused while one is not filed: it exits 1 with nothing on stdout, and
  the change stays in HumanReview. The round ends once every thread of it
  is resolved and every task to file of it is filed: only then does the
  change return to Editing, when a thread of it is to be fixed or a commit
  changed the tree, as above. So the agent is told of a task to file in
  HumanReview alone: the change never reaches Editing or PR with one not
  filed, and the threads of a later round, numbered from 1 again, never
  meet one of an earlier round.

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

  @sha:5544cb8d1781
  Scenario: A comment of the human of only white space opens no thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni answer" with the human's comment but an answer of only white space
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no open thread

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

  @sha:9d414c50e33e
  Scenario Outline: Words of only white space in a thread leave the thread as it was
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
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment alone

    Examples:
      | command          | input                                                                |
      | review --reply 1 | a reply but grounds of only white space                              |
      | answer           | the human's answer in thread 1 but an answer of only white space     |
      | answer           | the human's resolution of thread 1 but an answer of only white space |

  @sha:348dcb6e2910
  Scenario Outline: A reply of the agent that agrees on grounds that only acknowledge is added to the thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni review --reply 1" with a reply that agrees on the grounds "<grounds>"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment and the reply that agrees on the grounds "<grounds>"

    Examples:
      | grounds    |
      | understood |
      | OK.        |
      | Noted!     |
      | will do    |
      | Done       |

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

  @sha:c433b51a2ce5
  Scenario: A commit that changes the tree while a thread is open keeps the round of HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And "farewell.txt" changed and committed on the branch
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs to the tree of the commit "Change greeting.txt"
    And "aoni next" lists thread 1 open with the human's comment and the reply that takes the stance agree

  @sha:eabc88b02a5a
  Scenario: Resolving the last thread with no agreeing reply after a commit that changes the tree returns the change to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And "farewell.txt" changed and committed on the branch
    When the agent runs "aoni answer" with the human's resolution of thread 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:01036e5a4aa1
  Scenario: The change of the first round of HumanReview runs from the commit the branch was created from
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs from the tree of the commit "Initial commit"
    And the "change" on stdout runs to the tree of the branch head

  @sha:9af09799c071
  Scenario: The change of a later round of HumanReview runs from the tree the human last reviewed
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
    And the review has found a must finding
    And "notes.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs from the tree of the commit "Change greeting.txt"
    And the "change" on stdout runs to the tree of the branch head

  @sha:9d6342fb07e0
  Scenario: The change of HumanReview passes over an approval no human gave
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And "main.go" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs from the tree of the commit "Add the rule dependency-updates"
    And the "change" on stdout runs to the tree of the branch head

  @sha:b9a9aed3e946
  Scenario: The change of HumanReview passes over a review superseded in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found an imo finding
    And "farewell.txt" changed and committed on the branch
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs from the tree of the commit "Initial commit"
    And the "change" on stdout runs to the tree of the branch head

  @sha:b3b81664c5a3
  Scenario: The change of HumanReview after an approval voided by a later commit runs from the approved tree
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And "notes.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs from the tree of the commit "Change greeting.txt"
    And the "change" on stdout runs to the tree of the branch head

  @sha:d620604c3dcc
  Scenario: The change of HumanReview runs from a round the human reviewed after a voided approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the human's resolution of thread 1 has been recorded
    And "notes.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs from the tree of the commit "Change farewell.txt"
    And the "change" on stdout runs to the tree of the branch head

  @sha:271e9611ce9a
  Scenario: The change of HumanReview passes over an approval of a "never" rule recorded without "by"
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the ledger holds the approval without "by"
    And "main.go" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs from the tree of the commit "Add the rule dependency-updates"
    And the "change" on stdout runs to the tree of the branch head

  @sha:e4536dcd7de3
  Scenario: The change of HumanReview passes over an approval of the human recorded without "by"
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the ledger holds the approval without "by"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And "notes.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs from the tree of the commit "Initial commit"
    And the "change" on stdout runs to the tree of the branch head

  @sha:7898ffc95528
  Scenario: The change of HumanReview passes over an approval without "by" to the round the human reviewed before it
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
    And the change has been approved
    And the ledger holds the approval without "by"
    And "notes.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And "todo.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And the "change" on stdout runs from the tree of the commit "Change greeting.txt"
    And the "change" on stdout runs to the tree of the branch head

  @sha:e139459de7cd
  Scenario Outline: A reply of the agent that reads the thread as a severity classifies the thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni review --reply 1" with a reply that reads the thread as <severity>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open, read as <severity>

    Examples:
      | severity |
      | must     |
      | imo      |
      | nit      |
      | task     |

  @sha:babd8bf39c0a
  Scenario: The human's answer in a thread corrects the severity the agent read
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as must has been recorded
    When the agent runs "aoni answer" with the human's answer in thread 1 that reads it as nit
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open, read as nit

  @sha:91bb2460aa41
  Scenario: A reply of the agent that marks the thread shift right marks the thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni review --reply 1" with a reply that marks the thread shift right
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open, marked shift right

  @sha:f7e00e9b4d38
  Scenario: The human's answer in a thread corrects the shift right the agent marked
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that marks it shift right has been recorded
    When the agent runs "aoni answer" with the human's answer in thread 1 that unmarks shift right
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open, not marked shift right

  @sha:992fbe27ae7d
  Scenario Outline: A classification that is not valid leaves the thread as it was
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
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment alone

    Examples:
      | command          | input                                                    |
      | review --reply 1 | a reply but the severity blocker                         |
      | review --reply 1 | a reply but a shift right that is not true or false      |
      | answer           | the human's answer in thread 1 but the severity blocker  |
      | answer           | the human's comment but a severity                       |

  @sha:b9a91f74a348
  Scenario: A comment of the human that marks shift right opens no thread
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni answer" with the human's comment but a shift right
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no open thread

  @sha:41579e6a4b34
  Scenario Outline: A shift right of the human that is not true or false leaves the thread as it was
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni answer" with <input>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment alone

    Examples:
      | input                                                                          |
      | the human's answer in thread 1 but a shift right that is not true or false     |
      | the human's resolution of thread 1 but a shift right that is not true or false |

  @sha:9024450dc6a5
  Scenario: A reply of the agent of must that names a policy gives the thread the policy
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni review --reply 1" with a reply of must that names the policy "tests"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open, breaking the policy "tests"

  @sha:0b4b395cf22d
  Scenario: The human's answer of must that names a policy gives the thread the policy
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as nit has been recorded
    When the agent runs "aoni answer" with the human's answer in thread 1 of must that names the policy "tests"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open, breaking the policy "tests"

  @sha:2b021fbfd514
  Scenario: The human's answer of must alone leaves the thread with no policy
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 of must that names the policy "tests" has been recorded
    When the agent runs "aoni answer" with the human's answer in thread 1 that reads it as must
    Then the exit code is 0
    And stdout is empty
    And "aoni next" lists thread 1 open, read as must
    And "aoni next" lists thread 1 open, breaking no named policy

  @sha:fee8b068d2a7
  Scenario Outline: A policy that is not valid leaves the thread as it was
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
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment alone

    Examples:
      | command          | input                                                               |
      | review --reply 1 | a reply but a policy with no severity                               |
      | review --reply 1 | a reply but a policy beside the severity nit                        |
      | review --reply 1 | a reply but an empty policy                                         |
      | answer           | the human's answer in thread 1 but a policy beside the severity imo |
      | answer           | the human's resolution of thread 1 but a policy with no severity    |
      | answer           | the human's comment but a policy                                    |

  @sha:b105112883b0
  Scenario: Resolving a thread read as task lists it as a task to file
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as task has been recorded
    When the agent runs "aoni answer" with the human's resolution of thread 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 as a task to file

  @sha:93c48ceed9bd
  Scenario: An open thread read as task is no task to file yet
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni review --reply 1" with a reply that reads the thread as task
    Then the exit code is 0
    And stdout is empty
    And "aoni next" lists thread 1 open, read as task
    And "aoni next" lists no task to file

  @sha:ef62b0d872d4
  Scenario: A thread the human resolves as nit after the agent read it as task is no task to file
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as task has been recorded
    When the agent runs "aoni answer" with the human's resolution of thread 1 that reads it as nit
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no task to file

  @sha:0696cf705c5f
  Scenario: A thread the human resolves as task after the agent read it as imo is a task to file
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as imo has been recorded
    When the agent runs "aoni answer" with the human's resolution of thread 1 that reads it as task
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 as a task to file

  @sha:3bc75b2df517
  Scenario: Filing the task of a thread lists it no more
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as task has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no task to file

  @sha:7d5835aa1d5b
  Scenario: Approving while a task to file is not filed leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as task has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni approve"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 as a task to file

  @sha:b561de8119d9
  Scenario: Approving once the task to file is filed moves the change to PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as task has been recorded
    And the human's resolution of thread 1 has been recorded
    And the task of thread 1 has been filed
    When the agent runs "aoni approve"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"

  @sha:f45d015ff83e
  Scenario: Resolving the last thread after an agreeing reply read as task keeps the change in HumanReview until it is filed
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's agreeing reply to thread 1 that reads it as task has been recorded
    When the agent runs "aoni answer" with the human's resolution of thread 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 as a task to file

  @sha:c950df3ddbd0
  Scenario: Filing the last task to file of a round with a thread to be fixed returns the change to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's agreeing reply to thread 1 that reads it as task has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:17ab1ad198fe
  Scenario: Filing a thread still open leaves the thread open
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as task has been recorded
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open, read as task
    And "aoni next" lists no task to file

  @sha:e3ac7beeb0ea
  Scenario: Filing a resolved thread that is no task to file leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as imo has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no task to file

  @sha:a236bb273785
  Scenario Outline: Filing a task to file under another thread or as declined leaves it to file
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as task has been recorded
    And the human's resolution of thread 1 has been recorded
    When the agent runs "aoni review --resolve <arguments>"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 as a task to file

    Examples:
      | arguments  |
      | 2 accepted |
      | 1 declined |

  @sha:2b3f0bb3c146
  Scenario: Filing a task already filed leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that reads it as task has been recorded
    And the human's resolution of thread 1 has been recorded
    And the task of thread 1 has been filed
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no task to file

  @sha:12cc83af31b6
  Scenario: Replying in a thread in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni review --reply 1" with a reply that takes the stance agree
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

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

  @sha:1cc177bc5c0c
  Scenario: Replying in a thread in Editing leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni review --reply 1" with a reply that takes the stance agree
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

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
