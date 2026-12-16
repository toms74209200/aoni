Feature: Discussing the change in the review screen in HumanReview
  In HumanReview the human may comment on the diff in a review screen in
  place of the conversation (docs/design.md 4.6). The screen is pluggable,
  and aoni starts with difit, called as an external command
  (docs/requirements.md "Dependencies"). aoni screen opens the screen on
  the change and copies what the human wrote there to the ledger, so the
  threads of thread.feature are kept as before: the screen is one more way
  for the human's words to reach them, beside aoni answer.

  The project's settings choose the screen: "command" under [screen] of
  .shampoo/settings.toml, such as "difit" or "npx difit". It is a string
  run by the shell, as the "command" of a check is, so the form is the one
  aoni already reads, and a team picks how difit is installed. aoni runs
  it in the top of the working tree with its own arguments after it, as
  sh -c '<command> "$@"' does, and reads the settings from the working
  tree, as it reads the rest of them (next.feature). [screen] may be a
  header or an inline table, as any table of TOML; shampoo reads no
  [screen], so no other shape is to be taken in. A [screen] that is not a
  table, or a "command" that is not a string, is aoni's own failure, as a
  settings file that is not TOML is: aoni screen exits 2, starts no
  screen, and names [screen] on stderr, so the human sees which setting to
  fix.

  So is a "command" that is empty or of only white space. It names no
  screen: run as above, the shell would take the "to" commit for the
  command and fail without naming [screen], so the human would not see
  which setting to fix. Nor is it a screen left unset: the human wrote a
  [screen] to set one, and taking it as none would send the human to the
  conversation without saying that the setting is wrong.

  With no screen set, the human comments, answers and resolves in the
  conversation, as thread.feature describes: aoni screen exits 1 with
  nothing on stdout and says so on stderr, since the place it works in
  has no screen to open, and the ledger stays as it was. A screen command
  that cannot run or that fails is aoni's own failure: aoni screen exits 2
  with nothing on stdout and the reason on stderr, naming the command as
  the settings give it, so the human sees which command to fix. The screen
  is outside aoni, and it is the human's tool, not the agent's work, that
  broke.

  aoni screen is accepted in HumanReview alone. In every other state it is
  refused as the commands of the threads are: it exits 1 with nothing on
  stdout and the reason on stderr, starts no screen and runs no command of
  it, and the ledger stays as it was. There is no thread outside
  HumanReview, so there is nothing to show or to copy.

  One command both opens the screen and copies from it, so the agent has
  one thing to run whenever the human says the screen holds new words,
  and aoni, not the agent, decides whether a screen is to be started.
  aoni screen does one of two things:

  - While no screen of the round is running, it starts one with
    "<command> <to> <from> --background", where <to> and <from> are the
    commits whose trees are the "to" and the "from" of the "change" aoni
    next gives (thread.feature), kept under refs/aoni or the commit the
    branch was created from: difit compares commits, and takes the target
    first and the commit to compare it with second. --background starts
    a server that outlives aoni and opens no browser, and difit prints
    {"port", "url", "pid"}. aoni preloads, with one --comment each, in
    the order of the thread ids and of the entries, the open threads of
    the round, so a screen started again shows the discussion: the
    comment that opens a thread as {"type": "thread"}, every other entry
    as {"type": "reply"} at the same "filePath" and "position", the
    human's words with the "author" "human" and their answer as the
    "body", and the agent's replies with the "author" "agent" and
    "<stance>: <grounds>" as the "body", so that the human reads the
    stance before the grounds.
  - While a screen of the round is running, it syncs both ways. First it
    reads "<command> comment get --port <port> --format json" and copies
    to the ledger what the human wrote since the last sync, exactly as
    aoni answer records it: a thread aoni does not know becomes a comment
    with its "at", its first message the "answer"; a new message of the
    human in a thread aoni knows becomes an answer in that thread; and a
    thread aoni knows that is gone from the screen becomes the resolution
    of that thread, with the "answer" "Resolved in the review screen".
    The new threads and messages are copied in the order the screen lists
    them, and the resolutions after them, in the order of the thread ids,
    so a resolution that ends the round comes last. Then it adds to the
    screen, with "<command> comment add --port <port> '<json>'", the
    replies of the agent the screen does not show yet, as it preloads
    them. A screen that refuses the comments is aoni's own failure, as
    one that cannot start.

  In both cases aoni screen prints {"url"} on stdout, the "url" difit gave
  when it started the screen, so the agent can hand it to the human again.

  A message whose "author" is "agent" is never copied as the human's:
  only what the human writes in the screen is the human's, and the agent's
  words reach the ledger through aoni review --reply alone, with a stance
  and grounds. A thread whose first message is the agent's is not copied
  either: only the human opens a thread. Any other message is the
  human's, whatever its "author", since difit gives what the human writes
  in the browser an author of its own choosing. Only the human resolves a
  thread, and removing a thread in the screen is the human's act: aoni
  never runs "comment resolve".

  The position of difit maps to the "at" of aoni answer: "filePath" is
  "file", "side" is "side", and the "line" {"start", "end"} is "start"
  and "end", while a single line n is "start" and "end" both n. aoni gives
  the screen the same position back: a single line n when "start" equals
  "end", and {"start", "end"} otherwise, as difit does for a comment on
  one line and on a range. The human's words in the screen carry no
  "severity" and no "shift-right", which the human still corrects in the
  conversation, as difit has no field for either.

  A message aoni answer would reject, such as one in a thread the ledger
  has resolved through the conversation, is not recorded: aoni screen
  names it on stderr with the reason, records the rest, and exits 1, as
  aoni answer does for input that is not valid, so the agent tells the
  human.

  aoni keeps in the ledger which screen it started and what of the
  screen it has copied, so a sync never records a message twice and
  never adds a reply twice. Under the ledger of the change,
  screens/<review>/<n>.json records the n-th screen started in the
  round, counted from 0, where <review> is the number of the review the
  round entered HumanReview from. It holds {"port", "url", "pid"} and
  "threads", a list of {"thread", "id", "messages"}: the number of the
  thread in the ledger, the id difit gives it, and the ids of the
  messages it held when the screen started, which are seen, and whose
  entries the screen shows. aoni writes it once, by exclusive create, so
  a start is recorded whole or not at all, and a start that failed
  leaves nothing for a sync to misread: the next aoni screen starts the
  screen again. Under screens/<review>/<n>/, shown/<thread>/<entry>
  marks each later entry of the ledger the screen shows, claimed before
  aoni adds it, so it is added at most once. A thread or answer copied
  from the screen carries the ids it came from in its own record, as
  "screen": {"index", "thread", "message"} in the thread and {"index",
  "message"} in the answer, so it is recorded and marked in one write
  and a sync never records a message twice. The "pid" is recorded so
  that aoni can stop the screen when it starts another in its place, as
  below; aoni still tells whether a screen runs by asking it, never by
  its "pid". A "pid" that is not a positive whole number is a start
  output not in difit's shape, as a "port" that is not one is: aoni's
  own failure, as a start that fails is, so aoni screen exits 2 with
  nothing on stdout and names the command on stderr. Right after it
  starts a screen, aoni reads it back with "comment get" and takes the
  threads it lists as the threads it preloaded, in their order, and
  their messages as seen: nobody has the "url" yet, so nobody else has
  written there. aoni sets no "id" of its own on what it gives difit, so
  it does not rest on how difit treats one.

  A screen of the round runs while "comment get" on its port succeeds.
  When it fails, the screen has stopped, as one whose server was killed
  or whose machine restarted has, and aoni starts a new one as above, with
  the threads of the ledger. What the human wrote in the stopped screen
  after the last sync is lost: difit keeps comments only in the server and
  the browser (docs/requirements.md "Concerns"). aoni says on stderr that
  it started the screen again and that those words are lost, and exits 0,
  since the new screen is open and the human can write them again. A
  screen of an earlier round is never synced: its threads belong to that
  round, which is over. aoni starts the screen of the new round, and
  stops the earlier one as below.

  difit puts a reply it takes under the thread at the same "filePath" and
  "position" that was updated last, the first of them when two were
  updated at the same time, and stamps a comment that carries no
  "createdAt" with the time it takes it, which is the same for comments
  taken at once. So aoni gives each comment it preloads a "createdAt"
  later than the one before it: each thread, followed by its own entries,
  is then the last updated at its place while they are taken, and every
  reply lands in its own thread, even where two threads share a place.

  After it has copied the human's words, a sync checks whether the screen
  can show every open thread of the round in its place. It cannot when an
  open thread of the round is not on the screen, as one the human opened
  through aoni answer after the screen started is not; or when a reply it
  would add belongs to a thread that shares its file, side and lines with
  another thread on the screen, since difit would put the reply under
  whichever of them was updated last, and the human updates them in the
  browser. Then aoni starts a new screen of the round with the threads of
  the ledger, as for a screen that has stopped, prints the new "url", says
  on stderr that it started the screen again to show a thread it could
  not place, naming the thread, and exits 0. Nothing is lost, since the
  sync copied the human's words first, and aoni stops the earlier screen
  as below, so the human does not go on writing there. Otherwise aoni
  adds the replies as above. The screen is a view of the ledger, which
  holds the threads, and aoni's work is derived from the ledger (#119):
  starting the screen again from the ledger is the one way aoni already
  has to show the threads exactly, where adding a thread to a running
  screen, or naming it and leaving it to the conversation, would be a
  second mechanism, or a screen that does not show the discussion.

  A screen aoni starts replaces the screen it started before it for the
  change, which may still run: the screen of the round it starts again,
  because that one stopped or could not place a thread, or the screen
  recorded last in an earlier round, when the screen of a new round
  starts. Left running, the earlier screen would take what the human
  writes there, no sync would ever copy it, since aoni syncs only the
  screen it started last, and nothing would tell the human. So once the
  new screen has started and is recorded, and never before, so that a
  start that fails leaves the earlier screen as it was, aoni stops the
  earlier one. It first asks the earlier screen "comment get" on its
  recorded port. A screen that answers is stopped: aoni sends SIGTERM to
  its recorded "pid", the process of difit's server, which ends it. A
  screen that does not answer has stopped already, and nothing is
  signalled, so aoni never signals a "pid" the system may since have
  given to another process. A screen aoni cannot stop, as one whose
  process cannot be signalled, is not a failure of aoni screen, since
  the new screen is open: aoni names the earlier screen on stderr by its
  "url" and its "pid", with the reason, for the human to close, and its
  exit code is the one it would be otherwise. aoni stops the one screen
  it replaces; an earlier screen it could not stop is not tried again.

  aoni stops a screen by its "pid" because difit has no other way:
  "comment" has only "add", "get" and "resolve", its server has no
  endpoint that ends it, and the server --background starts runs with
  --keep-alive, so it does not end when the browser closes. It ends on a
  signal, and the "pid" difit prints is that server's own. Leaving the
  earlier screen running with a comment that points to the new "url"
  would still take words no sync copies, and syncing every screen of the
  round that still runs would make one round many screens, none of them
  showing the whole discussion.

  aoni does not sync the screen of an earlier round before it stops it:
  that round is over, and its threads belong to it, so what the human
  wrote there has no thread of the new round to go to. aoni says on
  stderr that it stopped that screen, naming its "url", and that what
  the human wrote there since its last sync is not recorded, so the
  human can write it again in the new screen. A screen of the round that
  could not place a thread was synced just before, so only what the
  human wrote there between that sync and the stop is lost.

  A sync may both refuse a message of the human, as above, and then
  start the screen again. The new screen holds only the threads of the
  ledger, so the refused message is gone from it, and the human, who
  wrote it in the screen, would not see that it went nowhere. So aoni
  names each such message on stderr: one line holds its text, the "url"
  of the new screen and the words "is not in the new review screen".
  aoni says too that the human must write it again if it is still
  meant, and exits 1, as for any refusal.

  In HumanReview with a screen set, aoni next gives the "action"
  "screen": the agent runs aoni screen to open the screen, and again each
  time the human says the screen holds new words, before it replies. The
  "action" names the next step of the agent as "review" does in
  AgentReview, where the agent too runs what the human does not. With no
  screen set, aoni next gives no "action" in HumanReview, as before
  (thread.feature). With a [screen] that is not in its shape, an empty
  "command" among them, aoni next gives the "action" "screen" as with a
  screen set, since the human meant to set one: the agent runs aoni
  screen, and its failure names [screen] to the human.

  The acceptance tests set the command to a fake that speaks the CLI of
  difit above, places replies as difit does, and records each call and
  the threads it holds in files, so the tests need no Node and the
  boundary with the screen stays explicit (docs/requirements.md
  "Architecture"). A screen it started keeps answering on its port after
  it starts another, as difit's server does, and the "pid" it prints is
  that of a process the tests hold for the server of that screen, so the
  tests see whether aoni signalled it.

  @sha:c4f1f247eae5
  Scenario: Opening the review screen in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    When the agent runs "aoni screen"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"
    And the review screen has not been run

  @sha:f26acdb1766b
  Scenario: Opening the review screen in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni screen"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"
    And the review screen has not been run

  @sha:4fc723a18168
  Scenario: Opening the review screen in Editing leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    When the agent runs "aoni screen"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"
    And the review screen has not been run

  @sha:85facc1fa76f
  Scenario: Opening the review screen in AgentReview leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni screen"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"
    And the review screen has not been run

  @sha:dbd02a625296
  Scenario: Opening the review screen in PR leaves the change in PR
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    When the agent runs "aoni screen"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "PR"
    And the review screen has not been run

  @sha:6cbebc874871
  Scenario: Opening the review screen with no screen set leaves the human to comment in the conversation
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni screen"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment alone

  @sha:00d6b7908283
  Scenario Outline: The review screen is read from the settings as <shape>
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings as <shape> committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni screen"
    Then the exit code is 0
    And the review screen has been started once

    Examples:
      | shape           |
      | a header        |
      | an inline table |

  @sha:e1fc61af44ae
  Scenario Outline: A setting of the review screen that is not in its shape is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni screen"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "[screen]"
    And "aoni next" still reports the state "HumanReview"

    Examples:
      | line                             |
      | screen = "difit"                 |
      | screen = { command = 1 }         |
      | screen = { command = ["difit"] } |

  @sha:52dcf0c279d1
  Scenario Outline: A review screen command that is <command> is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni screen"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "[screen]"
    And "aoni next" still reports the state "HumanReview"

    Examples:
      | command             | line                          |
      | empty               | screen = { command = "" }     |
      | of only white space | screen = { command = " \t " } |

  @sha:228fa98bcf3b
  Scenario Outline: The next step of the agent in HumanReview with a setting of the review screen that is not in its shape is to run aoni screen
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And stdout is JSON whose "action" is "screen"

    Examples:
      | line                             |
      | screen = "difit"                 |
      | screen = { command = 1 }         |
      | screen = { command = ["difit"] } |
      | screen = { command = "" }        |
      | screen = { command = " \t " }    |

  @sha:a554018f587b
  Scenario: A review screen that fails to start is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the review screen fails to start
    When the agent runs "aoni screen"
    Then the exit code is 2
    And stdout is empty
    And stderr names the command of the review screen
    And the review screen has been started once
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment alone

  @sha:094ecdbdd8aa
  Scenario: A review screen command that cannot run is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line screen = { command = "aoni-no-such-screen" }
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni screen"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "aoni-no-such-screen"
    And "aoni next" still reports the state "HumanReview"

  @sha:3cf799792512
  Scenario: Opening the review screen in HumanReview starts it in the background on the change
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni screen"
    Then the exit code is 0
    And stdout is JSON whose "url" is the URL of the review screen
    And the review screen has been started once
    And the review screen has been started in the background on the "change" of "aoni next"
    And the review screen shows no thread

  @sha:6566a13492c3
  Scenario: The review screen starts with the open threads of the round
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the human's comment on lines 1 to 2 has been recorded
    And the agent's reply to thread 2 that takes the stance agree has been recorded
    And the human's resolution of thread 2 has been recorded
    When the agent runs "aoni screen"
    Then the exit code is 0
    And the review screen has been started once
    And the review screen shows only the human's comment and the reply that takes the stance push-back

  @sha:8541c53683e4
  Scenario: The next step of the agent in HumanReview with a review screen set is to run aoni screen
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And stdout is JSON whose "action" is "screen"

  @sha:45ea108c295a
  Scenario Outline: A comment of the human on <lines> in the review screen opens a thread
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen has been opened
    And the human has commented on <lines> in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 0
    And stdout is JSON whose "url" is the URL of the review screen
    And the review screen has been started once
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the comment on <lines> in the review screen alone

    Examples:
      | lines        |
      | line 1       |
      | lines 1 to 2 |

  @sha:86fefcaf1af8
  Scenario: An answer of the human in the review screen is added to the thread
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the review screen has been opened
    And the human has answered in thread 1 in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 0
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment, the reply that takes the stance push-back and the answer in the review screen

  @sha:03c2e8128072
  Scenario: A thread the human removes in the review screen is resolved
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the review screen has been opened
    And the human has removed thread 1 in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 0
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no open thread

  @sha:963a3d7d72c3
  Scenario: A thread to be fixed that the human removes in the review screen returns the change to Editing
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the review screen has been opened
    And the human has removed thread 1 in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 0
    And "aoni next" reports the state "Editing"

  @sha:46cce2f9e7d4
  Scenario: Syncing the review screen again records nothing twice
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen has been opened
    And the human has commented on line 1 in the review screen
    And the review screen has been synced
    When the agent runs "aoni screen"
    Then the exit code is 0
    And "aoni next" lists thread 1 open with the comment on line 1 in the review screen alone
    And the review screen shows only the comment on line 1 in the review screen
    And the review screen has been started once

  @sha:94323ef6aa5b
  Scenario: A reply of the agent is added to the review screen once
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the review screen has been opened
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the review screen has been synced
    When the agent runs "aoni screen"
    Then the exit code is 0
    And the review screen shows only the human's comment and the reply that takes the stance push-back
    And "aoni next" lists thread 1 open with the human's comment and the reply that takes the stance push-back

  @sha:1e6119868c0e
  Scenario: A review screen that refuses a reply of the agent is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the review screen has been opened
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the review screen refuses comments
    When the agent runs "aoni screen"
    Then the exit code is 2
    And stdout is empty
    And stderr names the command of the review screen
    And the review screen shows only the human's comment
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 1 open with the human's comment and the reply that takes the stance push-back

  @sha:79691bf3fb1c
  Scenario: A message of the agent in the review screen is not recorded as the human's
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the review screen has been opened
    And the agent has written in thread 1 in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 0
    And "aoni next" lists thread 1 open with the human's comment alone

  @sha:4bb37b1e827d
  Scenario: A thread the agent opens in the review screen is not recorded
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen has been opened
    And the agent has opened a thread on line 1 in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 0
    And "aoni next" lists no open thread

  @sha:b7bb98e87c47
  Scenario: A message of the review screen that aoni answer would reject is named while the rest is recorded
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the human's comment on lines 1 to 2 has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the review screen has been opened
    And the human's resolution of thread 1 has been recorded
    And the human has written "Keep the login name after all" in thread 1 in the review screen
    And the human has answered in thread 2 in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 1
    And stderr contains "Keep the login name after all"
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists thread 2 open with the human's comment on lines 1 to 2 and the answer in the review screen

  @sha:d21ea4d4d55e
  Scenario: A review screen that has stopped is started again with the threads of the ledger
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen has been opened
    And the human has commented on line 1 in the review screen
    And the review screen has been synced
    And the review screen has stopped
    When the agent runs "aoni screen"
    Then the exit code is 0
    And stderr is not empty
    And stdout is JSON whose "url" is the URL of the review screen
    And the review screen has been started twice
    And the review screen shows only the comment on line 1 in the review screen
    And "aoni next" lists thread 1 open with the comment on line 1 in the review screen alone

  @sha:508e38ec3591
  Scenario: The review screen of an earlier round is not synced and a new one is started
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the review screen has been opened
    And the human's resolution of thread 1 has been recorded
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human has commented on line 1 in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 0
    And stdout is JSON whose "url" is the URL of the review screen
    And the review screen has been started twice
    And the review screen shows no thread
    And "aoni next" still reports the state "HumanReview"
    And "aoni next" lists no open thread

  @sha:a6489b78b765
  Scenario: Two threads at the same place start in the review screen each with its own replies
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the human's other comment on the same line has been recorded
    And the agent's reply to thread 2 that takes the stance agree has been recorded
    When the agent runs "aoni screen"
    Then the exit code is 0
    And the review screen has been started once
    And the review screen shows the human's comment with the reply that takes the stance push-back, and the other comment on the same line with the reply that takes the stance agree

  @sha:a89a1b6ab3a9
  Scenario: A thread opened in the conversation after the review screen started is shown in a new review screen
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen has been opened
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    When the agent runs "aoni screen"
    Then the exit code is 0
    And stdout is JSON whose "url" is the URL of the review screen
    And the review screen has been started twice
    And the review screen shows only the human's comment and the reply that takes the stance push-back
    And stderr names thread 1
    And "aoni next" lists thread 1 open with the human's comment and the reply that takes the stance push-back

  @sha:d30dfa79e102
  Scenario: A reply to the earlier of two threads at the same place is shown in a new review screen under its own thread
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the human's other comment on the same line has been recorded
    And the review screen has been opened
    And the human has answered in thread 2 in the review screen
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    When the agent runs "aoni screen"
    Then the exit code is 0
    And stdout is JSON whose "url" is the URL of the review screen
    And the review screen has been started twice
    And the review screen shows the human's comment with the reply that takes the stance push-back, and the other comment on the same line with the answer in the review screen
    And stderr names thread 1
    And "aoni next" lists two open threads: thread 1 with the human's comment and the reply that takes the stance push-back, and thread 2 with the other comment on the same line and the answer in the review screen

  @sha:df90b1fc8f98
  Scenario: A reply to a thread alone at its place is added without starting the review screen again
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the human's comment on lines 1 to 2 has been recorded
    And the review screen has been opened
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    When the agent runs "aoni screen"
    Then the exit code is 0
    And the review screen has been started once
    And the review screen shows the human's comment with the reply that takes the stance push-back, and the human's comment on lines 1 to 2 alone

  @skip
  @sha:966ce5dbdbf9
  Scenario: A review screen started again to show a thread it could not place stops the earlier one
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen has been opened
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    When the agent runs "aoni screen"
    Then the exit code is 0
    And the review screen has been started twice
    And the first review screen has been told to stop
    And the second review screen has not been told to stop

  @skip
  @sha:0ea2bae8dd0e
  Scenario: The review screen of a new round stops the review screen of the earlier round
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the review screen has been opened
    And the human's resolution of thread 1 has been recorded
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human has commented on line 1 in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 0
    And the review screen has been started twice
    And the first review screen has been told to stop
    And the second review screen has not been told to stop
    And stderr names the URL of the first review screen
    And "aoni next" lists no open thread

  @skip
  @sha:542bc3490ca4
  Scenario: A review screen of an earlier round that does not answer is not told to stop
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the review screen has been opened
    And the human's resolution of thread 1 has been recorded
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen has stopped
    When the agent runs "aoni screen"
    Then the exit code is 0
    And the review screen has been started twice
    And the first review screen has not been told to stop

  @skip
  @sha:d7e15a607d50
  Scenario: A review screen that has stopped is not told to stop when it is started again
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen has been opened
    And the review screen has stopped
    When the agent runs "aoni screen"
    Then the exit code is 0
    And the review screen has been started twice
    And the first review screen has not been told to stop

  @skip
  @sha:3523671aa25a
  Scenario: A review screen of an earlier round that cannot be stopped is named while the new one opens
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the review screen has been opened
    And the human's resolution of thread 1 has been recorded
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen cannot be stopped
    When the agent runs "aoni screen"
    Then the exit code is 0
    And stdout is JSON whose "url" is the URL of the review screen
    And the review screen has been started twice
    And stderr names the URL of the first review screen
    And stderr names the process of the first review screen

  @skip
  @sha:6ec35c53d85d
  Scenario: A message refused in a sync that starts the review screen again is named as not held by the new one
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance push-back has been recorded
    And the review screen has been opened
    And the human's resolution of thread 1 has been recorded
    And the human's comment on lines 1 to 2 has been recorded
    And the human has written "Keep the login name after all" in thread 1 in the review screen
    When the agent runs "aoni screen"
    Then the exit code is 1
    And the review screen has been started twice
    And stderr names "Keep the login name after all" as not held by the review screen

  @skip
  @sha:35e88abad6d8
  Scenario: A review screen of a new round that fails to start leaves the review screen of the earlier round running
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the agent's reply to thread 1 that takes the stance agree has been recorded
    And the review screen has been opened
    And the human's resolution of thread 1 has been recorded
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the review screen fails to start
    When the agent runs "aoni screen"
    Then the exit code is 2
    And stdout is empty
    And the review screen has been started twice
    And the first review screen has not been told to stop

  @skip
  @sha:512cbd1609e6
  Scenario Outline: A review screen that starts with the pid <pid> is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And a review screen set in the settings committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    And the review screen starts with the pid <pid>
    When the agent runs "aoni screen"
    Then the exit code is 2
    And stdout is empty
    And stderr names the command of the review screen
    And the review screen has been started once

    Examples:
      | pid    |
      | 0      |
      | -1     |
      | 1.5    |
      | "4242" |
      | null   |
