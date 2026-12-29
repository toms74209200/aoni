Feature: Tokens a change used
  At each stop, aoni hook task reads the transcript of the agent that the
  input of the Stop hook names in "transcript_path", and records in the
  ledger of the change the tokens the transcript added since the previous
  stop, each kind apart: input, cache creation, cache read and output.
  shampoo's hook task adds them to its task the same way (#119: what
  shampoo has, aoni does the same way). They are what the change cost the
  agent, the evidence for whether a change cost more than its size
  explains.

  The transcript is JSON Lines, as Claude Code writes it. A line whose
  "message" has a "usage" gives its "input_tokens",
  "cache_creation_input_tokens", "cache_read_input_tokens" and
  "output_tokens"; any other line, and a line that is not JSON, adds
  nothing. Only ended lines are read: a last line without its line break
  is still being written, and the next stop reads it whole. A transcript
  that does not exist is read as an empty one, as in shampoo.

  A message counts once in what a stop reads, as shampoo counts it, by the
  "id" of its "message": Claude Code writes a message on more than one
  line, each with the "id" and a "usage", so the lines of one "id" count
  once, with the "usage" of the last of them, as shampoo keeps the last. A
  line with a "usage" and no "id" names no message and adds nothing, as in
  shampoo. A message counts once in each stop's read, not across stops:
  shampoo keeps no "id" from one stop to the next, so the lines of a
  message that a stop has read, written again after it, count again at the
  next stop.

  "Since the previous stop" is anchored as shampoo anchors it: for each
  transcript, aoni keeps the place where the previous stop in the working
  tree finished reading it, in the git directory of the working tree, and
  a stop reads from there to the end of the last ended line and moves the
  place there. A transcript shorter than that place was started again,
  and is read from its start. The place belongs to the working tree, not
  to a change: what a stop on the default branch or on a detached HEAD
  reads, where no change is, counts for no change, and what a change has
  counted is not counted again by the next change of the session. Every
  stop on a branch that holds a change records its tokens, whatever the
  state of the change: the work of AgentReview or Stuck is the change's
  work too.

  The transcripts of the subagents of the agent count too, as shampoo
  counts them. Claude Code writes the transcript of each subagent as JSON
  Lines in the directory "subagents" of the directory beside the
  transcript named after it without its extension. A stop reads every
  file directly in that directory whose name ends in ".jsonl", and no file
  in a directory under it, as shampoo's glob of "*.jsonl" there reads
  them. Each is read as the transcript is, from its own place to the end
  of its last ended line, and its tokens are added to those of the
  transcript. A message counts once in each file a stop reads, not across
  files: shampoo counts each file apart, so a message whose "id" is in
  the transcript and in a subagent transcript counts in each. A transcript
  without that directory has no subagents, and a stop reads it alone, as
  in shampoo.

  aoni hook task reads the input on stdin to its end, as shampoo's hook
  does, except when stdin is a terminal: the agents give the input through
  a pipe, so a terminal is a human running the hook by hand, who gives
  none, and aoni reads it as no input rather than waiting. aoni guard
  reads no input at all, as shampoo's guard reads none, so a guard run by
  hand records no tokens and does not wait for its input, even when stdin
  is left open. aoni hook edit records no tokens: shampoo counts them at a
  stop only.

  Input that is empty, that is not a JSON object, or that names no
  "transcript_path" names no transcript: the stop records no tokens and
  the guard runs as it would without them, as in shampoo, since the agent
  can do nothing about the input of its hook. A transcript that exists
  but cannot be read, the agent's or a subagent's, is aoni's own failure,
  as in shampoo: aoni hook task runs no guard, moves no place, and answers
  as it answers any failure of aoni (hook.feature), exit 0 with one JSON
  object whose "code" is 2 and whose "systemMessage" names that
  transcript, without "decision".

  The tokens are seen with the measures of the change. aoni next,
  recording the measures of a merged change (measure.feature), records in
  the same record its "tokens": the sum of what the stops of the change
  recorded in its ledger, as an object of "input", "cache-creation",
  "cache-read" and "output", the names shampoo gives them in the
  statistics of a merged task. A change none of whose stops named a
  transcript has no "tokens", as in shampoo. aoni telemetry hands out the
  tokens of each stop, by the state they were used in, the model and who
  used them (telemetry.feature). No other command shows the tokens
  earlier: shampoo shows them only in the statistics of a merged task, so
  the record of the merged change is the smallest place both have. The
  tokens themselves are recorded, not measured: no limit is drawn on
  them, and they make no outlier and no effect of their own. What a change
  cost for its size is the project's to judge from them, by the cost
  check that reads the records (measure.feature).

  @sha:270604ce8b63
  Scenario: A merged change has the tokens of its transcript by kind
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the measures recorded for the change "add-greeting" hold 1 input, 2 cache creation, 3 cache read and 4 output tokens

  @sha:71f1ec92ada4
  Scenario: A stop counts only what the transcript added since the previous stop
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 11 input, 22 cache creation, 33 cache read and 44 output tokens

  @sha:dc81c8173660
  Scenario: A message still being written at a stop counts at the next stop
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the transcript has written half of a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the transcript has written the rest of the message
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 11 input, 22 cache creation, 33 cache read and 44 output tokens

  @sha:5776e2e95981
  Scenario: Tokens used on the default branch count for no change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped on the default branch with the transcript
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 10 input, 20 cache creation, 30 cache read and 40 output tokens

  @sha:0e31b96d60a6
  Scenario: A stop with no input records no tokens
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the agent has stopped with no input
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold no tokens

  @sha:e50ca2ec775c
  Scenario: A stop whose input is not JSON runs the guard and records no tokens
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the agent has stopped with the input "not JSON"
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold no tokens

  @sha:5c6b08d80779
  Scenario: A transcript that cannot be read shows the human the failure of aoni
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni hook task" with a transcript that cannot be read
    Then the exit code is 0
    And stdout is JSON whose "code" is 2
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" names the transcript
    And "aoni next" still reports the state "Editing"

  @sha:eee7b1c2c890
  Scenario: A stop run by hand from a terminal does not wait for its input
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni hook task" with a terminal as its stdin
    Then it finishes within 10 seconds
    And the exit code is 0
    And stdout is JSON whose "code" is 0

  @sha:761f62e145f9
  Scenario: A guard run by hand does not wait for its input
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni guard task" leaving stdin open
    Then it finishes within 10 seconds
    And the exit code is 0

  @sha:557e59b6aa74
  Scenario: A transcript started again is read from its start
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the transcript has been started again with a message using 100 input, 200 cache creation, 300 cache read and 400 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 111 input, 222 cache creation, 333 cache read and 444 output tokens

  @sha:019cd18addea
  Scenario: A transcript that does not exist is read as an empty one
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the agent has stopped with a transcript that does not exist
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 1 input, 2 cache creation, 3 cache read and 4 output tokens

  @sha:1a8df1f041c6
  Scenario: Lines that are not JSON or have no usage add nothing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the transcript adds a line that is not JSON
    And the transcript adds a message with no usage
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 1 input, 2 cache creation, 3 cache read and 4 output tokens

  @sha:0961272e235e
  Scenario: Tokens used on a detached HEAD count for no change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped on a detached HEAD with the transcript
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 10 input, 20 cache creation, 30 cache read and 40 output tokens

  @sha:8a045cc5ba61
  Scenario: The next change of the session does not count what the change before it counted
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    And "aoni next" has merged the change
    And the agent has started a change on the branch "add-farewell"
    And the scope of the change has been agreed
    And the transcript adds a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-farewell" hold 10 input, 20 cache creation, 30 cache read and 40 output tokens

  @sha:f20690fb6857
  Scenario: aoni hook edit records no tokens
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has edited with the transcript
    And the agent has stopped with no input
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold no tokens

  @sha:40958f123350
  Scenario: A message written more than once counts once
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message written twice using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 1 input, 2 cache creation, 3 cache read and 4 output tokens

  @sha:52f66a35a88a
  Scenario: A message written more than once counts with its last usage
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 40 output tokens
    And the transcript writes the message again using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 1 input, 2 cache creation, 3 cache read and 4 output tokens

  @sha:f5daee855962
  Scenario: A message written again after a stop counts again at the next stop
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the transcript writes the message again using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 11 input, 22 cache creation, 33 cache read and 44 output tokens

  @sha:bb6b30ff0cb7
  Scenario: A message with no id adds nothing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the transcript adds a message with no id using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 1 input, 2 cache creation, 3 cache read and 4 output tokens

  @sha:a9458cdac5b7
  Scenario: The tokens of a subagent count for the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And a subagent transcript with a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 11 input, 22 cache creation, 33 cache read and 44 output tokens

  @sha:2c65e3e73c27
  Scenario: A subagent transcript counts only what it added since the previous stop
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And a subagent transcript with a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the subagent transcript adds a message using 100 input, 200 cache creation, 300 cache read and 400 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 111 input, 222 cache creation, 333 cache read and 444 output tokens

  @sha:6e3f00768a77
  Scenario: A message written more than once in a subagent transcript counts once
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And a subagent transcript with a message written twice using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 11 input, 22 cache creation, 33 cache read and 44 output tokens

  @sha:616b4ced2722
  Scenario: A message in the transcript and in a subagent transcript counts in each
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And a subagent transcript with the last message of the transcript
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 2 input, 4 cache creation, 6 cache read and 8 output tokens

  @sha:710c427b7a64
  Scenario: A file in the subagents directory not named as JSON Lines adds nothing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And a file in the subagents directory whose name does not end in ".jsonl" with a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 1 input, 2 cache creation, 3 cache read and 4 output tokens

  @sha:774ab3e9b049
  Scenario: A subagent transcript in a directory under the subagents directory adds nothing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And a subagent transcript in a directory under the subagents directory with a message using 10 input, 20 cache creation, 30 cache read and 40 output tokens
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 1 input, 2 cache creation, 3 cache read and 4 output tokens

  @sha:7dd5496d4755
  Scenario: A subagent transcript that cannot be read shows the human the failure of aoni
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    When the agent runs "aoni hook task" with a subagent transcript that cannot be read
    Then the exit code is 0
    And stdout is JSON whose "code" is 2
    And stdout is JSON without "decision"
    And stdout is JSON whose "systemMessage" names the subagent transcript
    And "aoni next" still reports the state "Editing"

  @sha:e8e655620ee4
  Scenario: A stop that fails on a subagent transcript counts the transcript at the next stop
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with a subagent transcript that cannot be read
    And the subagent transcript has been removed
    And the agent has stopped with the transcript
    And the change has come to an open pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And the measures recorded for the change "add-greeting" hold 1 input, 2 cache creation, 3 cache read and 4 output tokens
