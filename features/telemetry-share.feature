Feature: Sharing the telemetry of a project through git
  A project may share its telemetry (telemetry.feature), so that what is
  asked of it is answered from the records of every person, agent and
  machine (docs/design.md 4.8). The records are passed on as text in refs of
  aoni's own in the repository of the project, by git alone. Sharing is off
  until the project turns it on, and then whoever can read the repository
  can read what is shared.

  The project turns it on in .shampoo/settings.toml, with the day it starts:

      [telemetry]
      share-since = 2026-12-29

  The day is a date of TOML and starts at 00:00 in UTC. The records that
  happened from then on are shared, by the time they come by in aoni
  telemetry. Those from before stay on the machine: whoever made them did
  not know that they would be shared. A project that wants them too gives an
  earlier day.

  What counts is the file on the default branch of a remote, as the clone
  last fetched it: refs/remotes/<remote>/HEAD. The records belong to the
  repository, not to a branch, so neither the working tree nor the branch
  checked out decides, unlike the other settings. A change that turns
  sharing on does so once it is merged and fetched, and one that turns it
  off reaches the branches made before it too. Records are sent to and
  received from each remote whose default branch has the key, whatever its
  name, and no other. A clone that knows no default branch of a remote, as
  next.feature tells, shares nothing with it.

  What is shared is each record as aoni telemetry prints it, whole, of every
  change of the repository on that machine, whether or not its branch was
  ever pushed. Nothing is summed up, as a sum loses the questions nobody has
  asked yet. Of the ten kinds of record, the fields are:
  - counts: "duration-ms", "tokens", "parts", "changed-lines", "reviewers",
    and the numbers "review", "finding", "repeats", "thread" and "entry"
  - times: "started-at", "seen-at", "entered-at", "recorded-at",
    "created-at", "updated-at", "opened-at" and "reviewed-at"
  - classifications: "type", "transition", "outcome", "state", "used-by",
    "severity", "kept", "resolution", "kind", "shift-right",
    "untold-policy", "event", "conclusion" and "approval"
  - names: "id", "change", "check", "model", "policy" and "policies",
    "workflow", "run", "pull-request", the "rules" of an approval, and the
    version of the process, its "aoni" and the digests of its files by their
    names

  These stay on the machine: the ledger with its measures and the
  transcripts, as they hold what people and agents wrote, and the records
  from before the day sharing starts. aoni telemetry prints what a machine
  would share, so it can be looked at before sharing is turned on.

  A reader of the repository learns from the records what the repository
  itself does not tell:
  - The names of branches that were never pushed, and of rules, checks and
    policies that were never committed. A name may say something, such as a
    customer or a flaw not yet fixed.
  - When work was done and when it waited, to the millisecond, also on what
    was abandoned.
  - Whose records they are. No record names a person, but one of a merge
    names the pull request, whose author GitHub tells, and the records in
    one ref are of one clone.
  - What the models are called, as the transcript names them, also where an
    organization gives them names of its own.
  Sharing cannot be taken back: a ref can be deleted, but not from the
  clones that received it.

  The records of a clone are in refs that only this clone writes,
  refs/aoni/telemetry/<month>/<writer>, so that no two writers ever change
  one ref and none has to wait for another or to merge. <month> is the month
  of the sending in UTC, such as 2026-12, and <writer> is a string made at
  random for that month, which holds no name of a person, an account or a
  machine. The worktrees of a clone, and a container that shares its
  repository, are one writer. The ref points at a commit whose tree holds a
  file for each sending, <day>/<number>.jsonl, numbered from 0001 each day,
  such as 29/0001.jsonl. Each sending adds one commit with one file more, on
  the commit before it. The commits are by "aoni", with no address, in UTC,
  whoever runs aoni. The message of a commit names the file it adds and says,
  for the clone that sent it, from which day on and through which of its
  records the remote has them. Each line of a file is one record, as a JSON
  object:
  - "at": the time the record comes by in aoni telemetry, written as there
  - "seq": the place of the record in the order this clone recorded its own,
    counted from 1 over every kind
  - "record": the record, as aoni telemetry prints it

  A reader takes every line of every file in the tree of the last commit of
  every ref there, and needs neither the names of the files nor the messages
  nor the commits before. No branch and no tag points at them, so an ordinary
  clone or fetch does not take them and no file of them is in a working tree.

  aoni only adds, but for the one command that archives, aoni telemetry
  archive (telemetry-archive.feature): it deletes the ref of a month that is
  over by its clock, in the same change that leaves every line of that ref
  in the archive of the month. Nothing else in aoni deletes a ref of
  telemetry on a remote, and nothing at all overwrites one or takes a file
  out of one, its own or another's. When the remote refuses a push because
  the ref is no longer as the clone left it, the clone goes on under a new
  <writer> with all that its ref held. So it is when a clone was copied and
  both copies send, when a machine and a container that share the repository
  send at once, when a send arrived and the answer did not, and when
  somebody wrote the ref by hand. A record may so be in two refs, and counts
  once by its "id". The ref of the running month comes back whole with the
  next records of its clone when it was deleted on the remote, as
  "git push --mirror" from another clone deletes it. That of a month that is
  over does not, and only the clones that received it still have its
  records.

  Records are sent by:
  - aoni next that finds the change in PR, Merged or Abandoned and exits 0,
    once, after all else it does. It sends the records of the whole
    repository that this clone has not sent yet, and nothing when there are
    none. With --wait it sends when the wait ends. So an aoni next run again
    and again while the change waits reaches the network for the telemetry
    only when there are new records, or those a failure left, for which each
    run tries once more.
  - aoni telemetry sync, in any state and on any branch: before a clone is
    deleted, or to have the records of the others. It sends as above, and
    then receives them.
  Every other command reaches no network for the telemetry, so that editing
  never waits for it: neither aoni next in another state, nor the guards and
  the hooks, nor aoni telemetry, which prints what the clone holds. No
  command does this for another person and none runs on a schedule. A reader
  runs aoni telemetry sync, then aoni telemetry.

  aoni next waits for the network no longer than 10 seconds in all, and aoni
  telemetry sync no longer than 10 minutes. Then it gives up, as when there
  is no network. git asks for no password on the terminal, and runs the
  hooks of the clone as for any push. Commands of one clone that send at the
  same time do so one after another within the limit. None holds the store
  of the telemetry meanwhile, so no other command waits.

  A failure to send is told on stderr, which names the remote, and changes
  nothing else: neither the exit code of aoni next, nor what it prints on
  stdout, nor the ledger, nor the state of the change. So it is with no
  network, a push the remote refuses, a time that ran out, and a
  "share-since" that is no date, with which nothing is shared. The records
  stay on the machine, and the next send takes them along, so nothing is
  lost and nobody has to resolve anything. The other remotes get theirs all
  the same, in the time that is left. aoni telemetry sync, which does
  nothing else, exits 2 then, 0 when all went well, also with nothing to
  send, and 1 when no remote shares telemetry. It prints nothing on stdout.
  It takes no argument.

  aoni telemetry prints the records of this machine and those received,
  whatever the settings say now. They come by "at", those of the same time
  by "seq", and those of the same "seq" by "id", compared byte by byte. That
  order is total and comes from what is held alone, so everyone who holds
  the same records prints the same lines, in whatever order they arrived
  (#789). Two records of one clone in the same millisecond keep their
  sequence, as "seq" tells it. The records of a clone from before it had
  numbers are numbered in the order they were recorded, which the store
  knows. "seq" compares nothing else: of two clones it does not tell which
  came first. "at" and "seq" are not printed, as they are of the passing on
  and not of what happened.

  Records are of the same change, wherever each was made, when they have the
  same "change". The "id" of a change is that of the first record its clone
  made of it (telemetry.feature). It is settled there and passed on in the
  record, so every machine prints the same one. No machine works it out anew
  from what it received or from what is shared: the record it names may be
  from before the day sharing starts, and then nobody else has it. A clone
  and its copy go on with the same "id" for a change that was under way when
  the copy was made, and the reviews and threads each records of it after
  that may have the same numbers. Another clone knows the change by another
  "id", and so does a clone whose store of the telemetry was lost, for the
  records it makes after that. Two of these are one change:
  - when a "change-merge" record of each has the same "pull-request"
  - when a "workflow-run" record of each has the same "run"
  - otherwise, when they have the same "branch" and no merge of a change of
    that name came between them. Two changes of one name under way at the
    same time in two clones cannot be told apart so.
  A merge or an attempt recorded by several clones is a record of each, and
  counts once as telemetry.feature states.

  What is received was written by whoever can push to the repository, and
  aoni trusts none of it. It only prints it: what it reads to tell a state,
  a merge, an attempt or a version it has recorded is this machine's own
  records alone. A record of a "type" or with a field this aoni does not
  know is kept, put in its place by "at" and printed as it came. Left out is
  a line that is no such object: one that is not JSON, or whose "at" is not
  written as above, whose "seq" is no whole number from 1 on, or whose
  "record" is no object with an "id" and a "type" that are strings. So is a
  ref that points at no commit. aoni telemetry tells on stderr which refs
  they are in, prints all the others and exits 0. Of different lines with
  one "id" the first in the order above is printed. Whether a record is true
  aoni cannot tell.

  A clone keeps what it received when the ref is gone from the remote,
  whatever git is set to prune, unless an archive that is still on a remote
  holds every line of it in the clone (telemetry-archive.feature). Of a ref
  written anew, whose last commit no longer comes after the one the clone
  holds, or that points at no commit any more, such as at a file, it keeps
  what it holds, takes nothing and names the ref on stderr, and the rest is
  received. Once the ref points at a commit again it is received as any
  other, also by a clone that knew it at no commit alone. Every kind of
  clone receives all, a shallow one and one that leaves out blobs too.

  Turning sharing off stops the sending and the receiving once the clone has
  fetched it. What was shared stays, on the remote and in the clones, and is
  printed as before. Records made while it was off are shared only when it
  is turned on again with a day before them.

  The refs of a month that is over can be put together in one, its archive
  (telemetry-archive.feature). A reader takes it as any other ref, and one
  that still holds the refs it took the place of counts the records once.
  An archive is of no clone. Once it is there nobody adds to it, neither who
  archives again nor a clone that sends.

  Sharing does not promise:
  - That anyone holds the latest records, or all there are. What a clone did
    not send before it was deleted is gone with it, such as the tokens of
    the stop after its last aoni next.
  - That a record is true, or was made by the clone it seems to be of.
  - That who made a record is hidden, as above.
  - That the refs stay few. Each clone that sends adds one a month, and one
    made for a single change adds one for that change, until somebody
    archives the month.
  - That the order of records of two machines is the order they happened in,
    as each has a clock of its own.

  @skip
  @sha:adb0621efcbc
  Scenario Outline: An aoni next that finds the change approved or ended shares every record of the repository
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" has the settings
      """
      [telemetry]
      share-since = 2026-12-01
      """
    And the agent has agreed the scope of a change on the branch "add-farewell" in another worktree
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the work of the change has been declared done
    And the review has found no findings
    And <end>
    When the agent runs "aoni next"
    Then the exit code is 0
    And stderr is empty
    And stdout is JSON whose "state" is "<state>"
    And the remote "origin" holds the records "aoni telemetry" prints, once each

    Examples:
      | end                                             | state     |
      | the change has been approved                    | PR        |
      | the human's choice to abandon has been recorded | Abandoned |

  @skip
  @sha:292ebf60e847
  Scenario: The merge an aoni next comes to after a wait is shared with the records before it
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" is running in the run 1 on the branch head for the first 2 times gh lists it, then has concluded "success"
    And the intervals of the wait are scaled by 0.1
    When the agent runs "aoni next --wait"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And the remote "origin" was sent telemetry once

  @skip
  @sha:e69b0c19a3ba
  Scenario Outline: Only a command that asks for it reaches the network before the approval
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the remote "origin" does not answer for 60 seconds
    And the agent has run "aoni <command>"
    And no remote has been asked for anything
    And the remote "origin" answers again
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty
    And the remote "origin" holds the records "aoni telemetry" prints, once each

    Examples:
      | command    |
      | next       |
      | guard edit |
      | guard task |
      | hook edit  |
      | hook task  |
      | telemetry  |

  @skip
  @sha:6a2ad1472dbd
  Scenario Outline: A project that has not turned sharing on sends nothing and receives nothing
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" has <settings>
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","change":{"branch":"add-farewell","id":"A"},"state":"Scoping"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry sync"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "share-since"
    And the telemetry on the remote "origin" is what was noted
    And the clone holds no ref of telemetry
    And "aoni telemetry" prints no record of the branch "add-farewell"

    Examples:
      | settings                               |
      | no settings file                       |
      | settings that say nothing of telemetry |

  @skip
  @sha:dde3632a82c0
  Scenario: Settings that are not on the default branch turn nothing on
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" has settings that say nothing of telemetry
    And a settings file committed on the branch with
      """
      [telemetry]
      share-since = 2026-12-01
      """
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","change":{"branch":"add-farewell","id":"A"},"state":"Scoping"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry sync"
    Then the exit code is 1
    And stderr contains "share-since"
    And the telemetry on the remote "origin" is what was noted
    And "aoni telemetry" prints no record of the branch "add-farewell"

  @skip
  @sha:172cda1d13c1
  Scenario: A clone that knows no default branch of the remote shares nothing with it
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","change":{"branch":"add-farewell","id":"A"},"state":"Scoping"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the agent has run "git remote set-head origin --delete"
    And the scope of the change has been agreed
    When the agent runs "aoni telemetry sync"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "share-since"
    And the telemetry on the remote "origin" is what was noted
    And "aoni telemetry" prints no record of the branch "add-farewell"

  @skip
  @sha:7536160e79a5
  Scenario: Records are shared with each remote whose default branch turns it on, and with no other
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" has settings that say nothing of telemetry
    And the default branch of the remote "upstream" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","change":{"branch":"add-thanks","id":"A"},"state":"Scoping"}}
      """
    And the telemetry on the remote "origin" has been noted
    And another clone of the remote "upstream"
    And the other clone has agreed the scope of a change on the branch "add-farewell"
    And the other clone has run "aoni telemetry sync", which passed
    And the scope of the change has been agreed
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And the remote "upstream" holds the records "aoni telemetry" prints, once each
    And "aoni telemetry" prints the states "Scoping" and "Editing" of the branch "add-farewell"
    And the telemetry on the remote "origin" is what was noted
    And "aoni telemetry" prints no record of the branch "add-thanks"

  @skip
  @sha:bde83bbe5956
  Scenario: Records are received from each remote that shares
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the default branch of the remote "upstream" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","change":{"branch":"add-thanks","id":"A"},"state":"Scoping"}}
      """
    And another clone of the remote "upstream"
    And the other clone has agreed the scope of a change on the branch "add-farewell"
    And the other clone has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And "aoni telemetry" prints the states "Scoping" of the branch "add-thanks"
    And "aoni telemetry" prints the states "Scoping" and "Editing" of the branch "add-farewell"

  @skip
  @sha:f27aa8574322
  Scenario Outline: A remote that fails keeps nothing from being sent to another or received from it
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the default branch of the remote "upstream" shares the telemetry since 2026-12-01
    And another clone of the remote "upstream"
    And the other clone has agreed the scope of a change on the branch "add-farewell"
    And the other clone has run "aoni telemetry sync", which passed
    And the scope of the change has been agreed
    And <failure>
    When the agent runs "aoni telemetry sync"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "origin"
    And the remote "upstream" holds the records "aoni telemetry" prints, once each
    And "aoni telemetry" prints the states "Scoping" and "Editing" of the branch "add-greeting"
    And "aoni telemetry" prints the states "Scoping" and "Editing" of the branch "add-farewell"

    Examples:
      | failure                                                                   |
      | the remote "origin" cannot be reached                                     |
      | the default branch of the remote "origin" shares the telemetry since true |

  @skip
  @sha:b1cb97f1a904
  Scenario Outline: A day that is no date shares nothing and changes nothing else
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" has the settings
      """
      [telemetry]
      share-since = <value>
      """
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","change":{"branch":"add-farewell","id":"A"},"state":"Scoping"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stderr contains "share-since"
    And "aoni telemetry sync" exits 2 and tells of the remote "origin"
    And the telemetry on the remote "origin" is what was noted
    And "aoni telemetry" prints no record of the branch "add-farewell"

    Examples:
      | value                |
      | true                 |
      | "2026-12-01"         |
      | 2026-12-01T00:00:00Z |

  @skip
  @sha:3238f7fcf990
  Scenario: Records from the day sharing starts on are shared, and those from before it stay on the machine
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the agent commits as "aoni" of "aoni@example.com" in the time zone "America/Los_Angeles"
    And the scope of the change has been agreed
    And the records of the last hour are from "2026-11-30T23:59:59.999Z"
    And the work of the change has been declared done
    And the records of the last hour are from "2026-12-01T00:00:00.000Z"
    And the review has found no findings
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the remote "origin" holds the records "aoni telemetry" prints from "2026-12-01T00:00:00.000Z" on, once each, with their places among all it prints
    And the states recorded in the telemetry on the remote "origin" for the branch "add-greeting" are "AgentReview" and "HumanReview"

  @skip
  @sha:6a6647da99ae
  Scenario: Each remote gets the records from its own day on, and those from before it once it gives an earlier one
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 9999-12-31
    And the default branch of the remote "upstream" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And the remote "upstream" holds the records "aoni telemetry" prints, once each
    And the remote "origin" holds no telemetry
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And the remote "upstream" holds the records "aoni telemetry" prints, once each

  @skip
  @sha:de08c2078489
  Scenario: Turning sharing off stops the sending and the receiving and leaves what was shared
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And another clone of the remote "origin"
    And the other clone has agreed the scope of a change on the branch "add-farewell"
    And the other clone has run "aoni telemetry sync", which passed
    And the agent has run "aoni telemetry sync", which passed
    And the default branch of the remote "origin" has settings that say nothing of telemetry
    And the other clone has agreed the scope of a change on the branch "add-thanks"
    And the other clone has run "aoni telemetry sync", which passed
    And the telemetry on the remote "origin" has been noted
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry sync"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "share-since"
    And the telemetry on the remote "origin" is what was noted
    And "aoni telemetry" prints the states "Scoping" and "Editing" of the branch "add-farewell"
    And "aoni telemetry" prints the states "Scoping", "Editing", "AgentReview", "HumanReview" and "PR" of the branch "add-greeting"
    And "aoni telemetry" prints no record of the branch "add-thanks"

  @skip
  @sha:26285db77ce3
  Scenario: What is shared names nobody and holds nothing anyone wrote
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the agent commits as "Alice Example" of "alice@example.com" in the time zone "Asia/Tokyo"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the agent has run "aoni answer" with the input {"answer": "Greet with the name given", "at": {"file": "greeting.txt", "side": "new", "start": 1, "end": 1}}
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And nothing in the telemetry on the remote "origin" contains "Alice"
    And nothing in the telemetry on the remote "origin" contains "alice"
    And nothing in the telemetry on the remote "origin" contains "+0900"
    And nothing in the telemetry on the remote "origin" contains "Greet with the name given"
    And nothing in the telemetry on the remote "origin" contains the name of the machine
    And nothing in the telemetry on the remote "origin" contains the name of the change in the refs of aoni on the branch "add-greeting"

  @skip
  @sha:e2da032c6e42
  Scenario: Shared telemetry reaches neither an ordinary clone nor a working tree
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And a new clone of the remote "origin" holds no telemetry in its refs or its files

  @skip
  @sha:71a054e51961
  Scenario: A later sending adds one file with the new records and leaves the others as they were
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And the telemetry on the remote "origin" has been noted
    And the work of the change has been declared done
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And the telemetry on the remote "origin" is what was noted and one file more

  @skip
  @sha:8e7417f54389
  Scenario: A clone with no new record sends nothing
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And the telemetry on the remote "origin" has been noted
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the telemetry on the remote "origin" is what was noted

  @skip
  @sha:75b951e5ac1b
  Scenario: An aoni next run again with no new record asks the remote for nothing
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the agent has run "aoni next"
    And the remote "origin" does not answer for 60 seconds
    When the agent runs "aoni next"
    Then the exit code is 0
    And stderr is empty
    And stdout is JSON whose "state" is "PR"
    And no remote has been asked for anything
    And the remote "origin" holds the records "aoni telemetry" prints, once each

  @skip
  Scenario: Each record goes with the time it comes by and its place in the order the clone recorded them
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And a check "lint" that exits 0
    And the work of the change has been declared done
    And a transcript with a message using 1 input, 2 cache creation, 3 cache read and 4 output tokens
    And the agent has stopped with the transcript
    And the agent has run "aoni telemetry sync", which passed
    And the review has found a must finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    And the human's comment on a line has been recorded
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And each record on the remote "origin" has the time it comes by and its place in the order "aoni telemetry" prints
    And the records on the remote "origin" are of the kinds "process-version", "check-run", "state-entry", "token-usage", "agent-review", "finding-settlement", "finding-dispute" and "thread-entry"

  @skip
  @sha:f91ff399388f
  Scenario: Several clones that share at the same time each leave all their records
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And 6 clones of the remote "origin" that have each agreed the scope of a change have run "aoni telemetry sync" at the same time
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And the remote "origin" holds the records these clones had, once each

  @skip
  @sha:fa7678c50d6e
  Scenario: Commands that share at the same time in two worktrees write one ref
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And "aoni next" has been run 4 times at the same time in each of two worktrees
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And the remote "origin" holds the telemetry in 1 ref

  @skip
  @sha:faece9b6b533
  Scenario: A clone and its copy both go on sharing
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And a copy of the clone, which has agreed the scope of a change on the branch "add-farewell" and shared it
    And the work of the change has been declared done
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the remote "origin" holds the records "aoni telemetry" prints
    And the states recorded in the telemetry on the remote "origin" for the branch "add-greeting" are "Scoping", "Editing" and "AgentReview"
    And the states recorded in the telemetry on the remote "origin" for the branch "add-farewell" are "Scoping" and "Editing"

  @skip
  @sha:092561c214f1
  Scenario Outline: A failure to share changes neither the exit code nor what aoni next prints, and the records are shared later
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the default branch of the remote "upstream" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And <failure>
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stderr contains "origin"
    And the remote "upstream" holds the records "aoni telemetry" prints, once each
    And "aoni telemetry sync" exits 2 and tells of the remote "origin"
    And the remote "origin" holds the records "aoni telemetry" prints, once each, after "aoni telemetry sync" once nothing is in the way

    Examples:
      | failure                                                             |
      | the remote "origin" cannot be reached                               |
      | the remote "origin" refuses every push                              |
      | the clone has a hook that refuses every push to the remote "origin" |

  @skip
  @sha:da50e9109f43
  Scenario: Remotes that do not answer hold aoni next no longer than the limit in all
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the default branch of the remote "upstream" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the remote "origin" does not answer for 60 seconds
    And the remote "upstream" does not answer for 60 seconds
    When the agent runs "aoni next", which ends within 20 seconds
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stderr contains "origin"
    And stderr contains "upstream"

  @skip
  @sha:d9bb5492c68b
  Scenario: Work on another change goes on, and is recorded, while aoni next waits for the remote
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the remote "origin" does not answer for 60 seconds
    And the agent has started "aoni next", which waits for the remote
    When the agent agrees the scope of a change on the branch "add-farewell" in another worktree
    Then the exit code is 0
    And stderr is empty
    And "aoni next" still waits for the remote
    And "aoni telemetry" prints the states "Scoping" and "Editing" of the branch "add-farewell"

  @skip
  @sha:789aae961353
  Scenario: The records of a clone deleted from the remote come back with its next ones
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And another clone of the remote "origin"
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And the other clone has run "git push --mirror origin"
    And the remote "origin" holds no telemetry
    And the work of the change has been declared done
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And the remote "origin" holds the records "aoni telemetry" prints, once each

  @skip
  @sha:6dcc618865b4
  Scenario Outline: A ref somebody else changed is left as it is, and its clone shares all its records again beside it
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And somebody has pointed each ref of telemetry on the remote "origin" at <what>
    And the telemetry on the remote "origin" has been noted
    And the work of the change has been declared done
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr contains "refs/aoni/telemetry/"
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And the refs of the telemetry noted on the remote "origin" are as they were

    Examples:
      | what                                    |
      | a new commit with no parent and no file |
      | a file                                  |
      | a tag of a file                         |

  @skip
  @sha:042b8d736035
  Scenario: Clones that hold the same records print the same, in whatever order they received them
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And another clone of the remote "origin"
    And the other clone has agreed the scope of a change on the branch "add-farewell"
    And the scope of the change has been agreed
    And the other clone has run "aoni telemetry sync", which passed
    And the agent has run "aoni telemetry sync", which passed
    And the work of the change has been declared done
    And the agent has run "aoni telemetry sync", which passed
    And the other clone has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And stdout is what "aoni telemetry" prints in the other clone
    And the states recorded of the branch "add-farewell" are "Scoping" and "Editing"
    And the states recorded of the branch "add-greeting" are "Scoping", "Editing" and "AgentReview"

  @skip
  @sha:194190726b99
  Scenario: aoni telemetry prints what the clone holds and reaches no network
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And another clone of the remote "origin"
    And the other clone has agreed the scope of a change on the branch "add-farewell"
    And the other clone has run "aoni telemetry sync", which passed
    And the agent has run "aoni telemetry sync", which passed
    And the other clone has agreed the scope of a change on the branch "add-thanks"
    And the other clone has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded of the branch "add-farewell" are "Scoping" and "Editing"
    And stdout does not contain "add-thanks"

  @skip
  @sha:eb85d6ee52c5
  Scenario: Records of the same time come by their number in their clone, then by their id
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":10,"record":{"id":"A","type":"state-entry"}}
      {"at":"2026-12-29T01:02:03.004Z","seq":9,"record":{"id":"C","type":"state-entry"}}
      {"at":"2026-12-29T01:02:03.003Z","seq":11,"record":{"id":"F","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":9,"record":{"id":"B","type":"state-entry"}}
      {"at":"2026-12-29T01:02:03.004Z","seq":2,"record":{"id":"E","type":"state-entry"}}
      {"at":"2026-12-29T01:02:03.005Z","seq":1,"record":{"id":"D","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is
      """
      {"id":"F","type":"state-entry"}
      {"id":"E","type":"state-entry"}
      {"id":"B","type":"state-entry"}
      {"id":"C","type":"state-entry"}
      {"id":"A","type":"state-entry"}
      {"id":"D","type":"state-entry"}
      """

  @skip
  @sha:fae4b789bdd3
  Scenario: A record received several times is printed once, the first in the order when its lines differ
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":2,"record":{"id":"A","type":"state-entry","state":"PR"}}
      {"at":"2026-12-29T01:02:03.004Z","seq":3,"record":{"id":"B","type":"state-entry","state":"PR"}}
      """
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","state":"Editing"}}
      {"at":"2026-12-29T01:02:03.004Z","seq":3,"record":{"id":"B","type":"state-entry","state":"PR"}}
      """
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.005Z","seq":1,"record":{"id":"A","type":"state-entry","state":"Asking"}}
      """
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is
      """
      {"id":"A","type":"state-entry","state":"Editing"}
      {"id":"B","type":"state-entry","state":"PR"}
      """

  @skip
  @sha:373d96270620
  Scenario: A record of a kind or with a field aoni does not know is printed as it came
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","state":"PR"}}
      {"at":"2026-12-29T01:02:03.006Z","seq":3,"record":{"id":"C","type":"state-entry","state":"Resting","weather":"rain"}}
      {"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":"B","type":"weather-report","wind":{"knots":12}}}
      """
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout is
      """
      {"id":"A","type":"state-entry","state":"PR"}
      {"id":"B","type":"weather-report","wind":{"knots":12}}
      {"id":"C","type":"state-entry","state":"Resting","weather":"rain"}
      """

  @skip
  @sha:1425ba03eedc
  Scenario: A record received keeps the id of its change, though the record that id names was never received
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":2,"record":{"id":"B","type":"state-entry","change":{"branch":"add-farewell","id":"A"}}}
      {"at":"2026-12-29T01:02:03.005Z","seq":3,"record":{"id":"C","type":"state-entry","change":{"branch":"add-farewell","id":"A"}}}
      """
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout is
      """
      {"id":"B","type":"state-entry","change":{"branch":"add-farewell","id":"A"}}
      {"id":"C","type":"state-entry","change":{"branch":"add-farewell","id":"A"}}
      """

  @skip
  @sha:e614e4bae40d
  Scenario Outline: A line that is no record is left out, and the others are printed
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      <line>
      {"at":"2026-12-29T01:02:03.006Z","seq":3,"record":{"id":"C","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr contains "refs/aoni/telemetry/"
    And stdout is
      """
      {"id":"A","type":"state-entry"}
      {"id":"C","type":"state-entry"}
      """

    Examples:
      | line                                                                                 |
      | {"at":"2026-12-29T01:02:03.005Z","seq":2,"rec                                        |
      | ["2026-12-29T01:02:03.005Z",2]                                                       |
      | {"id":"B","type":"state-entry"}                                                      |
      | {"seq":2,"record":{"id":"B","type":"state-entry"}}                                   |
      | {"at":"yesterday","seq":2,"record":{"id":"B","type":"state-entry"}}                  |
      | {"at":"2026-12-29T01:02:03.005Z","record":{"id":"B","type":"state-entry"}}           |
      | {"at":"2026-12-29T01:02:03.005Z","seq":0,"record":{"id":"B","type":"state-entry"}}   |
      | {"at":"2026-12-29T01:02:03.005Z","seq":2.5,"record":{"id":"B","type":"state-entry"}} |
      | {"at":"2026-12-29T01:02:03.005Z","seq":2,"record":"B"}                               |
      | {"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"type":"state-entry"}}            |
      | {"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":7,"type":"state-entry"}}     |
      | {"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":"B"}}                        |

  @skip
  @sha:d817a7b4070d
  Scenario: A ref of telemetry that points at no commit is left out, and the others are printed
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And somebody has pointed the ref "refs/aoni/telemetry/2026-12/0" on the remote "origin" at a file
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr contains "refs/aoni/telemetry/2026-12/0"
    And stdout is
      """
      {"id":"A","type":"state-entry"}
      """

  @skip
  @sha:b94c3f3b9d6b
  Scenario: A record received is never taken for one of this machine
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And somebody has shared on the remote "origin" that the change of the branch "add-greeting" entered AgentReview
    And the agent has run "aoni telemetry sync", which passed
    And the work of the change has been declared done
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded of the branch "add-greeting" are "Scoping", "Editing", "AgentReview" and "AgentReview"

  @skip
  @sha:dd6f5cad56ee
  Scenario Outline: A clone keeps what it received when the remote no longer has it, and receives the rest
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry sync", which passed
    And the ref of the first of these clones is gone from the remote "origin", and that of the second points at <what>
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.006Z","seq":1,"record":{"id":"C","type":"state-entry"}}
      """
    And the agent has run "git config fetch.prune true"
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr contains "refs/aoni/telemetry/2026-12/clone-2"
    And "aoni telemetry" prints
      """
      {"id":"A","type":"state-entry"}
      {"id":"B","type":"state-entry"}
      {"id":"C","type":"state-entry"}
      """

    Examples:
      | what                                    |
      | a new commit with no parent and no file |
      | a file                                  |
      | a tag of a file                         |

  @skip
  @sha:6efd1172956c
  Scenario: A ref that pointed at no commit for a while is received once it points at one again
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And another clone of the remote "origin"
    And a clone has shared on the remote "origin" the lines
      """
      {"at":"2026-12-29T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry sync", which passed
    And somebody has pointed the ref "refs/aoni/telemetry/2026-12/clone-1" on the remote "origin" at a file
    And the agent has run "aoni telemetry sync", which passed
    And the other clone has run "aoni telemetry sync", which passed
    And the ref "refs/aoni/telemetry/2026-12/clone-1" on the remote "origin" points at its commits again, with one more that adds the lines
      """
      {"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":"B","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry sync", which passed
    And the other clone has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is
      """
      {"id":"A","type":"state-entry"}
      {"id":"B","type":"state-entry"}
      """
    And stdout is what "aoni telemetry" prints in the other clone

  @skip
  @sha:3966d76d2dfc
  Scenario Outline: A clone of any kind shares its records and holds all it received with no network
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And the work of the change has been declared done
    And the agent has run "aoni telemetry sync", which passed
    And another clone of the remote "origin", made with "<option>"
    And the other clone has agreed the scope of a change on the branch "add-farewell"
    And the other clone has run "aoni telemetry sync", which passed
    And the agent has run "aoni telemetry sync", which passed
    And the remote "origin" cannot be reached
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded of the branch "add-farewell" are "Scoping" and "Editing"
    And stdout is what "aoni telemetry" prints in the other clone

    Examples:
      | option             |
      | --depth=1          |
      | --filter=blob:none |

  @skip
  @sha:f2d75b166e29
  Scenario: Records that cannot be read are aoni telemetry sync's own failure
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-12-01
    And the scope of the change has been agreed
    And the telemetry can no longer be read or written
    When the agent runs "aoni telemetry sync"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "telemetry"
    And stderr does not contain "usage"
    And the remote "origin" holds no telemetry
