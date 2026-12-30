Feature: Archiving the shared telemetry of past months
  Where a project shares its telemetry (telemetry-share.feature), each clone
  that sends adds a ref a month, with a small file for each sending. aoni
  telemetry archive puts all that is shared of a month that is over together
  in one ref, the archive of the month, and deletes the refs it was in on
  the remote. Every record stays, whole, and is printed as before
  (docs/design.md 4.8). What gets less is the size, by about half, and the
  number of refs, to one a month.

  An archive is a ref as any other of telemetry,
  refs/aoni/telemetry/<month>/archive-<name>, with <name> a string made at
  random. No <writer> begins with "archive-". Its files are named and its
  lines are written as telemetry-share.feature states for a ref of a clone,
  and its commit is by "aoni" as there. So whoever receives telemetry
  receives the archives, and aoni telemetry prints the records in them among
  all others, in the same order and with nothing to ask for. An aoni that
  knows no archives does so too. It only keeps the refs it received before
  beside them, and counts their records once.

  An archive is never written again. What is sent to its month later is in a
  ref beside it, and the next aoni telemetry archive makes a new archive
  under a new name, which takes the place of that ref and of the archive
  before. So no ref of telemetry is ever changed by two. An archive that
  somebody copied to a second remote is no exception: when more comes to
  both, each has a new archive of its own, and a clone receives the two.

  An archive holds every line of every file in the trees of the last commits
  of the refs it takes the place of, byte for byte and each different line
  once. So also a line that is no record, a record of a "type" this aoni
  does not know, and each of several lines with one "id": what is made of
  them is left to who reads them. A file of an archive before it is in it as
  it was, unless that file holds a line twice, or one that another such file
  has brought already. The other lines are in new files, as many as it takes
  for none to be larger than 1 MB, as hosts of git refuse large ones, but
  for one of a single line that is longer. Its commit comes after those of
  the archives before it. So a clone that holds one of these receives only
  what it lacks.

  A month is over when the running month in UTC, by the clock of the machine
  that archives, is a later one. No clock tells that it is over for
  everybody, and nothing rests on that. A clone that was away sends in the
  month it is back in. One whose clock is behind may still send to a month
  that has an archive, and the next aoni telemetry archive takes that in.
  When the clock that archives is ahead, it archives the running month as
  well: a clone whose ref is gone so shares on, under its name with all it
  had or under a new one, and never in the archive. A ref of a month still
  to come, as a clone with its clock ahead makes, stays until that month is
  over, and one whose <month> is no month stays.

  A month may have several archives on one remote, as when somebody pushed
  that of another remote there. They become one as any refs of a month do.

  Anybody who can push to the repository can run aoni telemetry archive,
  at any time and in any clone, whatever the branch and the state: a
  person, an agent or CI. Nothing needs it, and when nobody runs it only
  the size grows. No other command of aoni archives. It archives each
  remote whose default branch has "share-since", as aoni telemetry sync
  tells which these are, and changes nothing on any other, whatever that
  holds. Nor does it on one whose "share-since" is no date, which is a
  failure as one of sync. On each it archives every month that is over and
  is not in one archive alone, one after another. It reads the refs as
  they are on the remote then, not what the clone holds of them. It sends
  no record of this clone and leaves what the clone holds as it was, so
  that aoni telemetry prints the same there before and after.

  aoni archives a month in these steps:
  - It reads the refs of the month on the remote and all their lines.
  - It makes the archive in the clone, reads it again from git, and goes on
    only when it holds every one of these lines. Otherwise it changes
    nothing on the remote, which is a failure as below.
  - It tells on stderr the remote, how many refs it is about to delete there
    and in which ref their records are from then on.
  - It pushes the archive and the deletion of these refs as one change,
    which the remote makes whole or not at all, and only while each of them
    still points at the object it did when aoni read it.
  A month of very many refs may take several such pushes, each of which
  leaves every record on the remote and an archive that the next one takes
  the place of. So before the push nothing has changed on the remote, and
  after it the month is archived. A stop, a refusal or a lost connection at
  any point leaves the one or the other, and the next aoni telemetry archive
  goes on from there.

  When any of the refs is no longer as it was read, the remote changes
  nothing and aoni begins the month again with what is there now. So a
  record sent meanwhile is not lost, and of several that archive the same
  month at once one does and the others find it done. They leave one archive
  with every record once.

  This is the one time aoni deletes a ref of telemetry on a remote: aoni
  telemetry archive alone does, a ref of a month that is over by its clock,
  only while that ref is as aoni read it, and only in the same change that
  leaves every line of it in the archive of the month. It changes no ref in
  any other way.

  A remote that cannot make several changes as one, that refuses to delete
  a ref or that does not let this clone push keeps all as it is. aoni
  tries no other way, and only the size grows there. It tells this on
  stderr, which names the remote, and the month unless it could not read
  the refs there, archives the other months and remotes all the same, and
  exits 2. So it does when a remote cannot be reached. It exits 0 when all
  went well, also with nothing to archive, when it prints nothing, and 1
  when no remote shares telemetry. It prints nothing on stdout, takes no
  argument, and gives up after 10 minutes: the months archived by then
  stay so, and the next run goes on.

  A ref that points at no commit holds no line, also one with the name of an
  archive. It stays as it is, stderr names it, the exit code is 0, and its
  month is archived as if it were not there. A month whose only ref has the
  name of an archive is taken for archived without a look at it.

  A clone gets the archives by aoni telemetry sync. So that it does not hold
  the records twice, that then deletes a ref of telemetry in the clone, be
  it of a clone or an archive, when all of these hold:
  - It has received from every remote that shares, and none of them has the
    ref any more. One that is gone from one remote and still on another
    stays, and so does every ref when a remote could not be asked.
  - Another ref the clone holds, an archive of the same month that is still
    on one of these remotes, holds every line of it.
  It deletes no other. So the only archive of a month stays in the clone
  when it is gone from the remotes, as "git push --mirror" from another
  clone deletes it, and the refs of that month the clone still holds stay
  beside it. No line a clone holds is gone from it by this.

  Each clone looks at the lines for itself and takes no archive at its word,
  as anybody who can push may have written it:
  - A ref that is gone from the remotes, with a line the archive lacks,
    stays, and its records are printed as before. stderr names it and the
    exit code is 0. "git push <remote> <ref>" from that clone puts it back
    on the remote, and the next aoni telemetry archive takes it in.
  - An archive the clone holds is what it holds of it, and whatever else the
    remote has under that name is not received, as only a hand can have put
    it there. That is so when it comes after the commit the clone has, when
    it was written anew, and when it is no commit. stderr names it each
    time. "git push <remote> <ref>:<ref>-again" from that clone puts back
    what is missing there, and the next aoni telemetry archive takes it in.

  A clone that has not run aoni telemetry sync since prints what it holds,
  as ever. One that made records in an archive knows them as sent to the
  remote its ref was on, also when another archive took the place of that,
  and does not send them there again. To another remote it sends them as
  before.

  Archiving takes nothing from the store of the telemetry of a machine,
  shared or not. aoni reads there which states, merges, attempts and
  versions it has recorded, in what order and of which change, and the
  records that were never shared are nowhere else.

  Before running it, a person has to know:
  - The refs of the past months are deleted on the remote for everybody. No
    record is lost by it, and nothing needs to be done in any clone.
  - It cannot be undone by aoni, and there is no need to: the archive is
    read as the refs were.
  - Which clone a record came from is told by the name of its ref alone, and
    an archive does not tell it. aoni telemetry never prints it.

  Archiving does not promise:
  - That the size on the remote gets less at once. git keeps what no ref
    points at until it is collected, and when a host does so is its own
    affair. Until then the size is larger, by the archive. So it is in a
    clone.
  - That a record is gone from the remote or from anybody. To archive is not
    to take back what was shared.
  - That the telemetry stops growing: an archive is about half the size, and
    each month adds one. Nor that aoni telemetry reads less, as it prints
    every record.
  - That a month stays in one ref: what is sent to it later is beside the
    archive until somebody archives again.
  - That the archive holds what was gone from the remote before it was made.

  @skip
  @sha:49af0ab16f01
  Scenario: The refs of each month that is over become one, and those of the other months stay as they are
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      {"at":"2026-10-06T01:02:03.004Z","seq":2,"record":{"id":"B","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"C","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-11" the lines
      """
      {"at":"2026-11-05T01:02:03.004Z","seq":3,"record":{"id":"D","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the running month the lines
      """
      {"at":"2026-11-30T23:02:03.004Z","seq":4,"record":{"id":"E","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the month "9999-12" the lines
      """
      {"at":"2026-11-30T23:02:03.005Z","seq":5,"record":{"id":"F","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-00" the lines
      """
      {"at":"2026-10-05T01:02:03.006Z","seq":6,"record":{"id":"G","type":"state-entry"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the lines of the telemetry on the remotes have been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And stdout is empty
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the month "2026-11" is on the remote "origin" in an archive alone
    And the refs noted of the running month and of "9999-12" and "2026-00" are all the others on the remote "origin", as they were
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:2e29a91fd0fb
  Scenario: aoni telemetry prints the same once the records are archived, in a clone that had them and in one that had not
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And another clone of the remote "origin"
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":2,"record":{"id":"A","type":"state-entry","state":"PR"}}
      {"at":"2026-10-07T01:02:03.004Z","seq":3,"record":{"id":"B","type":"state-entry","state":"Merged"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-06T01:02:03.004Z","seq":1,"record":{"id":"C","type":"weather-report","wind":{"knots":12}}}
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","state":"Editing"}}
      """
    And a clone has shared on the remote "origin" in the running month the lines
      """
      {"at":"2026-10-06T01:02:03.003Z","seq":1,"record":{"id":"D","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry sync", which passed
    And what "aoni telemetry" prints has been noted
    And the other clone has run "aoni telemetry archive", which passed
    And the other clone has run "aoni telemetry sync", which passed
    And the agent has run "aoni telemetry sync", which passed
    And the remote "origin" cannot be reached
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout is what was noted
    And stdout is what "aoni telemetry" prints in the other clone
    And the clone holds the month "2026-10" in an archive alone

  @skip
  @sha:50ceea5b271c
  Scenario: Archiving changes nothing in the clone that runs it and sends none of its records
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the lines of the telemetry on the remotes have been noted
    And the scope of the change has been agreed
    And what "aoni telemetry" prints has been noted
    And the agent has run "aoni telemetry archive", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stdout is what was noted
    And the clone holds no ref of telemetry
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:22d66043a4b6
  Scenario: An archive holds every line as it was, also one that is no record and one whose "id" another has
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","state":"PR"}}
      {"at":"2026-10-05T01:02:03.005Z","seq":2,"rec
      {"at":"2026-10-05T01:02:03.006Z","seq":3,"record":{"id":"B","type":"weather-report","wind":{"knots":12}}}
      """
    And a clone has shared on the remote "origin" in the month "2026-10" the lines, with no line break after the last
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","state":"PR"}}
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","state":"Editing"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-10" the lines, with no line break after the last
      """
      {"at": "2026-10-05T01:02:03.004Z", "seq": 1, "record": {"id": "A", "type": "state-entry", "state": "PR"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.007Z","seq":1,"record":{"id":"C","type":"state-entry"}}
      """
    And the lines of the telemetry on the remotes have been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:764ed1d1c72d
  Scenario: What was shared to an archived month later is with the rest in a new archive, which takes the place of the old one
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the telemetry on the remote "origin" has been noted
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      {"at":"2026-10-06T01:02:03.004Z","seq":2,"record":{"id":"B","type":"state-entry"}}
      """
    And the lines of the telemetry on the remotes have been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And the month "2026-10" is on the remote "origin" in a new archive alone, after those noted, with 1 of their files and 1 more
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:a3f53e3f2860
  Scenario: With nothing to archive the remote stays as it is
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the running month the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the telemetry on the remote "origin" has been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And stdout is empty
    And stderr is empty
    And the telemetry on the remote "origin" is what was noted

  @skip
  @sha:ad8cc7439a2e
  Scenario: Several clones that archive at the same time leave every record once
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And 3 clones have each shared on the remote "origin" 5 records in each of the months "2026-08", "2026-09", "2026-10" and "2026-11"
    And the lines of the telemetry on the remotes have been noted
    And 4 clones of the remote "origin" have run "aoni telemetry archive" at the same time
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And stderr is empty
    And the month "2026-08" is on the remote "origin" in an archive alone
    And the month "2026-09" is on the remote "origin" in an archive alone
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the month "2026-11" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:9ecae9f1cbbe
  Scenario Outline: What changes on the remote between the reading and the deleting is not lost
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And another clone of the remote "origin"
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the other clone has run "aoni telemetry archive", which passed
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the lines of the telemetry on the remotes have been noted
    And <change> <moment>
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And the change to the remote was made
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

    Examples:
      | change                                                                     | moment                                             |
      | the clone that shared last adds a record to its ref on the remote "origin" | just before the first push of the agent reaches it |
      | the clone that shared last adds a record to its ref on the remote "origin" | while the first push of the agent is under way     |
      | the other clone runs "aoni telemetry archive" on the remote "origin"       | just before the first push of the agent reaches it |
      | the other clone runs "aoni telemetry archive" on the remote "origin"       | while the first push of the agent is under way     |
      | somebody adds a record to the archive of "2026-10" on the remote "origin"  | just before the first push of the agent reaches it |
      | somebody adds a record to the archive of "2026-10" on the remote "origin"  | while the first push of the agent is under way     |

  @skip
  @sha:68481639b99f
  Scenario: What an archive holds is read from the remote, also in a clone that holds another under its name
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the agent has run "aoni telemetry sync", which passed
    And somebody has added a record to the archive of the month "2026-10" by a commit on the remote "origin"
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the lines of the telemetry on the remotes have been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:71ca3d5ac621
  Scenario: Several archives of a month become one, with the files that are whole in it as they were
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And somebody has put the archive "archive-b" of the month "2026-10" on the remote "origin" with the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And somebody has put the archive "archive-a" of the month "2026-10" on the remote "origin" with the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      {"at":"2026-10-05T01:02:03.006Z","seq":1,"record":{"id":"C","type":"state-entry"}}
      """
    And somebody has put the archive "archive-c" of the month "2026-10" on the remote "origin" with the lines
      """
      {"at":"2026-10-05T01:02:03.007Z","seq":1,"record":{"id":"D","type":"state-entry"}}
      """
    And somebody has put the archive "archive-d" of the month "2026-10" on the remote "origin" with the lines
      """
      {"at":"2026-10-05T01:02:03.008Z","seq":1,"record":{"id":"E","type":"state-entry"}}
      {"at":"2026-10-05T01:02:03.008Z","seq":1,"record":{"id":"E","type":"state-entry"}}
      {"at":"2026-10-05T01:02:03.009Z","seq":1,"record":{"id":"F","type":"state-entry"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the lines of the telemetry on the remotes have been noted
    And the remote "origin" keeps what its refs are after each change to one
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And the month "2026-10" is on the remote "origin" in a new archive alone, after those noted, with 2 of their files and 1 more
    And the remote "origin" holds every line noted, once, in the month it was in
    And the remote "origin" held every line noted after each change to a ref

  @skip
  @sha:e45b31bf8008
  Scenario: Several clones that archive a month with two archives at the same time leave one
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And somebody has put the archive "archive-a" of the month "2026-10" on the remote "origin" with the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And somebody has put the archive "archive-b" of the month "2026-10" on the remote "origin" with the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the lines of the telemetry on the remotes have been noted
    And 4 clones of the remote "origin" have run "aoni telemetry archive" at the same time
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And stderr is empty
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:499bbc402dd6
  Scenario: A month of very many refs is archived whole
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And 1200 clones have each shared a record on the remote "origin" in the month "2026-10"
    And the lines of the telemetry on the remotes have been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:1b4b617eeb97
  Scenario: An archive that git did not keep whole takes the place of no ref
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the lines of the telemetry on the remotes have been noted
    And git loses the last line of what it is given to keep in the clone
    When the agent runs "aoni telemetry archive"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "origin"
    And stderr contains "2026-10"
    And the telemetry on the remote "origin" is what was noted
    And once git keeps whole what it is given, "aoni telemetry archive" passes
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:87875fe567ba
  Scenario: The remote holds every record at any time while aoni archives
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And 3 clones have each shared on the remote "origin" 5 records in each of the months "2026-08", "2026-09", "2026-10" and "2026-11"
    And the lines of the telemetry on the remotes have been noted
    And the remote "origin" keeps what its refs are after each change to one
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And the month "2026-11" is on the remote "origin" in an archive alone
    And the remote "origin" held every line noted after each change to a ref

  @skip
  @sha:5feffba95b9a
  Scenario Outline: A remote that does not take the archive keeps its refs, and the others are archived
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And the default branch of the remote "upstream" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And a clone has shared on the remote "upstream" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.006Z","seq":1,"record":{"id":"C","type":"state-entry"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the lines of the telemetry on the remotes have been noted
    And <failure>
    When the agent runs "aoni telemetry archive"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "origin"
    And the month "2026-10" is on the remote "upstream" in an archive alone
    And the remote "upstream" holds every line noted, once, in the month it was in
    And the telemetry on the remote "origin" is what was noted, once nothing is in the way
    And "aoni telemetry archive" then passes
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

    Examples:
      | failure                                                             |
      | the remote "origin" cannot be reached                               |
      | the remote "origin" refuses every push                              |
      | the remote "origin" refuses to delete a ref                         |
      | the remote "origin" takes no push of several refs as one            |
      | the clone has a hook that refuses every push to the remote "origin" |

  @skip
  @sha:dc5dd44078ea
  Scenario: A month the remote refuses keeps no other from being archived
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And 2 clones have each shared on the remote "origin" 2 records in each of the months "2026-09", "2026-10" and "2026-11"
    And the lines of the telemetry on the remotes have been noted
    And the remote "origin" refuses every change to the refs of the month "2026-10"
    When the agent runs "aoni telemetry archive"
    Then the exit code is 2
    And stderr contains "origin"
    And stderr contains "2026-10"
    And the month "2026-09" is on the remote "origin" in an archive alone
    And the month "2026-10" is on the remote "origin" in 2 refs
    And the month "2026-11" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:5e74204a2712
  Scenario: aoni says what it will put together and delete before it does
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the clone has a hook that keeps what aoni has told by the time of a push
    When the agent runs "aoni telemetry archive" with a file as its stderr
    Then the exit code is 0
    And stderr held "origin" by the time of the push
    And stderr held "2 refs" by the time of the push
    And stderr held "refs/aoni/telemetry/2026-10/archive-" by the time of the push

  @skip
  @sha:53b7c7cd4aff
  Scenario: A month of more than 1 MB is archived in several files
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And 2 clones have each shared on the remote "origin" 3 MB of records in one file in the month "2026-10"
    And the lines of the telemetry on the remotes have been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And the month "2026-10" is on the remote "origin" in an archive alone
    And no file of the telemetry on the remote "origin" is larger than 1 MB
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:6543e4e5918f
  Scenario: A ref that points at no commit stays, and the others of its month are archived
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the lines of the telemetry on the remotes have been noted
    And somebody has pointed the ref "refs/aoni/telemetry/2026-10/0" on the remote "origin" at a file
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And stderr contains "refs/aoni/telemetry/2026-10/0"
    And the month "2026-10" is on the remote "origin" in an archive and the ref "refs/aoni/telemetry/2026-10/0"
    And the remote "origin" holds every line noted, once, in the month it was in

  @skip
  @sha:8533993fbc97
  Scenario Outline: A ref with the name of an archive that points at no commit stays, and its month is archived
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the lines of the telemetry on the remotes have been noted
    And somebody has pointed the ref "<ref>" on the remote "origin" at a file
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And stderr contains "<ref>"
    And the month "2026-10" is on the remote "origin" in an archive and the ref "<ref>"
    And the remote "origin" holds every line noted, once, in the month it was in

    Examples:
      | ref                                    |
      | refs/aoni/telemetry/2026-10/archive-0  |
      | refs/aoni/telemetry/2026-10/archive-zz |

  @skip
  @sha:2cf368d18fea
  Scenario Outline: An archive alone beside a ref that points at no commit is not made again
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And somebody has pointed the ref "<ref>" on the remote "origin" at a file
    And the telemetry on the remote "origin" has been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And stderr contains "<ref>"
    And the telemetry on the remote "origin" is what was noted

    Examples:
      | ref                                   |
      | refs/aoni/telemetry/2026-10/0         |
      | refs/aoni/telemetry/2026-10/archive-0 |

  @skip
  @sha:18df49f39e9d
  Scenario: No archive is made of a month whose only ref points at no commit
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And somebody has pointed the ref "refs/aoni/telemetry/2026-10/0" on the remote "origin" at a file
    And the telemetry on the remote "origin" has been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And stderr contains "refs/aoni/telemetry/2026-10/0"
    And the telemetry on the remote "origin" is what was noted

  @skip
  @sha:dc567903a8b5
  Scenario Outline: An argument is a usage error, and nothing is archived
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the telemetry on the remote "origin" has been noted
    When the agent runs "aoni telemetry archive <argument>"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "usage"
    And the telemetry on the remote "origin" is what was noted
    And "aoni telemetry archive" then passes
    And the month "2026-10" is on the remote "origin" in an archive alone

    Examples:
      | argument  |
      | 2026-10   |
      | --dry-run |
      | --help    |

  @skip
  @sha:1561a8fe6e07
  Scenario Outline: A remote whose default branch does not share is not archived
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" has <settings>
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the telemetry on the remote "origin" has been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "share-since"
    And the telemetry on the remote "origin" is what was noted

    Examples:
      | settings                               |
      | no settings file                       |
      | settings that say nothing of telemetry |

  @skip
  @sha:a62379687bb2
  Scenario Outline: A remote that does not share is left as it is beside one that is archived
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And the default branch of the remote "upstream" <settings>
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And a clone has shared on the remote "upstream" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And a clone has shared on the remote "upstream" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.006Z","seq":1,"record":{"id":"C","type":"state-entry"}}
      """
    And the telemetry on the remote "upstream" has been noted
    And the lines of the telemetry on the remotes have been noted
    When the agent runs "aoni telemetry archive"
    Then the exit code is <code>
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in
    And the telemetry on the remote "upstream" is what was noted

    Examples:
      | settings                                   | code |
      | has settings that say nothing of telemetry | 0    |
      | shares the telemetry since true            | 2    |

  @skip
  @sha:b80e3d1d8ba2
  Scenario: No other command archives
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the agent has run "aoni next"
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And the refs of the telemetry noted on the remote "origin" are as they were

  @skip
  @sha:6b4f6f199818
  Scenario: The clone that made archived records does not send them again
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And another clone of the remote "origin"
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And what this clone has shared on the remote "origin" was shared in the month "2026-10"
    And the other clone has run "aoni telemetry archive", which passed
    And the agent has run "aoni telemetry sync", which passed
    And the clone holds the month "2026-10" in an archive alone
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry","change":{"branch":"another"}}}
      """
    And the other clone has run "aoni telemetry archive", which passed
    And the agent has run "aoni telemetry sync", which passed
    And the clone holds the month "2026-10" in an archive alone
    And the work of the change has been declared done
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the remote "origin" holds the records "aoni telemetry" prints, once each
    And "aoni telemetry" prints the states "Scoping", "Editing" and "AgentReview" of the branch "add-greeting"

  @skip
  @sha:ea84b78a1b32
  Scenario: Records in the archive of one remote are still sent to another
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And what this clone has shared on the remote "origin" was shared in the month "2026-10"
    And the agent has run "aoni telemetry archive", which passed
    And the agent has run "aoni telemetry sync", which passed
    And the default branch of the remote "upstream" shares the telemetry since 2026-10-01
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the remote "upstream" holds the records "aoni telemetry" prints, once each
    And the remote "origin" holds the records "aoni telemetry" prints, once each

  @skip
  @sha:192cac85295e
  Scenario: A clone whose running month was archived goes on sharing
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And somebody whose clock is ahead has archived the running month on the remote "origin"
    And the work of the change has been declared done
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the remote "origin" holds the records "aoni telemetry" prints
    And "aoni telemetry" prints the states "Scoping", "Editing" and "AgentReview" of the branch "add-greeting"

  @skip
  @sha:09948b106544
  Scenario: A clone whose running month was archived sends nothing into the archive
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And somebody whose clock is ahead has archived the running month on the remote "origin"
    And the agent has run "aoni telemetry sync", which passed
    And the clone holds the running month in an archive alone
    And the telemetry on the remote "origin" has been noted
    And the work of the change has been declared done
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the refs of the telemetry noted on the remote "origin" are as they were
    And the remote "origin" holds the records "aoni telemetry" prints, once each

  @skip
  @sha:2395ee2c91cd
  Scenario: The records a machine made stay in its own store once they are archived
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And the scope of the change has been agreed
    And the agent has run "aoni telemetry sync", which passed
    And what this clone has shared on the remote "origin" was shared in the month "2026-10"
    And the work of the change has been declared done
    And the agent has run "aoni telemetry archive", which passed
    And the agent has run "aoni telemetry sync", which passed
    And the refs of telemetry have been deleted from the clone
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And the states recorded of the branch "add-greeting" are "Scoping", "Editing" and "AgentReview"

  @skip
  @sha:b781ba142a13
  Scenario: A clone that holds an archive gets the new one in its place
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And another clone of the remote "origin"
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the telemetry on the remote "origin" has been noted
    And the agent has run "aoni telemetry sync", which passed
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the other clone has run "aoni telemetry archive", which passed
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr is empty
    And the clone holds the month "2026-10" in an archive alone
    And the clone holds no ref of the telemetry noted
    And the remote "origin" holds the records "aoni telemetry" prints, once each

  @skip
  @sha:645227814287
  Scenario: A clone keeps the archive it holds when that is gone from the remote
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the agent has run "aoni telemetry sync", which passed
    And what "aoni telemetry" prints has been noted
    And another clone of the remote "origin"
    And the other clone has run "git push --mirror origin"
    And the remote "origin" holds no telemetry
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And "aoni telemetry" prints what was noted
    And the clone holds the month "2026-10" in an archive alone

  @skip
  @sha:2a5f644b6cfe
  Scenario Outline: A clone keeps a ref that is gone from one remote and that another has or may have
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And another clone of the remote "origin"
    And the default branch of the remote "upstream" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the refs of telemetry on the remote "origin" have been copied to the remote "upstream"
    And the telemetry on the remote "upstream" has been noted
    And the agent has run "aoni telemetry sync", which passed
    And what "aoni telemetry" prints has been noted
    And the other clone has run "aoni telemetry archive", which passed
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "upstream" <state>
    When the agent runs "aoni telemetry sync"
    Then the exit code is <code>
    And the clone holds the refs of the telemetry noted
    And "aoni telemetry" prints what was noted

    Examples:
      | state                         | code |
      | still has the telemetry noted | 0    |
      | cannot be reached             | 2    |

  @skip
  @sha:8f54ec300265
  Scenario: A clone keeps the refs of a month whose archive is gone from the remotes as well
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And another clone of the remote "origin"
    And the default branch of the remote "upstream" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the telemetry on the remote "origin" has been noted
    And the agent has run "aoni telemetry sync", which passed
    And what "aoni telemetry" prints has been noted
    And the other clone has run "aoni telemetry archive", which passed
    And the remote "upstream" cannot be reached
    And the agent has run "aoni telemetry sync"
    And the remote "upstream" can be reached again
    And the other clone has run "git push --mirror origin"
    And the remote "origin" holds no telemetry
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And the clone holds the refs of the telemetry noted
    And "aoni telemetry" prints what was noted

  @skip
  @sha:e6ccd9f1e5bd
  Scenario: A clone keeps a ref whose records the archive lacks, and tells so
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      {"at":"2026-10-05T01:02:03.005Z","seq":2,"record":{"id":"B","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.006Z","seq":1,"record":{"id":"C","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry sync", which passed
    And what "aoni telemetry" prints has been noted
    And somebody has put an archive in the place of the refs of the month "2026-10" on the remote "origin" with the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      {"at":"2026-10-05T01:02:03.006Z","seq":1,"record":{"id":"C","type":"state-entry"}}
      """
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr contains "refs/aoni/telemetry/2026-10/clone-1"
    And stderr does not contain "refs/aoni/telemetry/2026-10/clone-2"
    And "aoni telemetry" prints what was noted

  @skip
  @sha:abe5d9ab2de2
  Scenario: A clone keeps an archive whose records the one in its place lacks, and tells so
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the agent has run "aoni telemetry sync", which passed
    And what "aoni telemetry" prints has been noted
    And somebody has put an archive in the place of the refs of the month "2026-10" on the remote "origin" with the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr contains "refs/aoni/telemetry/2026-10/archive-"
    And "aoni telemetry" prints what was noted

  @skip
  @sha:bee31bdff198
  Scenario Outline: A clone keeps the archive it holds whatever the remote has under its name, and tells so
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the agent has run "aoni telemetry sync", which passed
    And what "aoni telemetry" prints has been noted
    And somebody has <change> on the remote "origin"
    When the agent runs "aoni telemetry sync"
    Then the exit code is 0
    And stderr contains "refs/aoni/telemetry/2026-10/archive-"
    And "aoni telemetry" prints what was noted

    Examples:
      | change                                                                                  |
      | added a record to the archive of the month "2026-10" by a commit                        |
      | taken the files out of the archive of the month "2026-10" by a commit                   |
      | written another record into the files of the archive of the month "2026-10" by a commit |
      | written the archive of the month "2026-10" anew with no record                          |
      | pointed the archive of the month "2026-10" at a file                                    |

  @skip
  @sha:d7b09f973260
  Scenario Outline: A clone of any kind archives
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the lines of the telemetry on the remotes have been noted
    And another clone of the remote "origin", made with "<option>"
    When the other clone runs "aoni telemetry archive"
    Then the exit code is 0
    And stdout is empty
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the remote "origin" holds every line noted, once, in the month it was in

    Examples:
      | option             |
      | --depth=1          |
      | --filter=blob:none |

  @skip
  @sha:f6251626136e
  Scenario: The archives of one month on two remotes are received beside each other
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And the default branch of the remote "upstream" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And a clone has shared on the remote "upstream" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the month "2026-10" is on the remote "upstream" in an archive alone
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout is
      """
      {"id":"A","type":"state-entry"}
      {"id":"B","type":"state-entry"}
      """

  @skip
  @sha:87a24624296c
  Scenario: Of an archive that was copied to a second remote, what came to each later is received from both
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And the default branch of the remote "upstream" shares the telemetry since 2026-10-01
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the refs of telemetry on the remote "origin" have been copied to the remote "upstream"
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.005Z","seq":1,"record":{"id":"B","type":"state-entry"}}
      """
    And a clone has shared on the remote "upstream" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.006Z","seq":1,"record":{"id":"C","type":"state-entry"}}
      """
    And the agent has run "aoni telemetry archive", which passed
    And the month "2026-10" is on the remote "origin" in an archive alone
    And the month "2026-10" is on the remote "upstream" in an archive alone
    And the agent has run "aoni telemetry sync", which passed
    When the agent runs "aoni telemetry"
    Then the exit code is 0
    And stderr is empty
    And stdout is
      """
      {"id":"A","type":"state-entry"}
      {"id":"B","type":"state-entry"}
      {"id":"C","type":"state-entry"}
      """

  @skip
  @sha:3ac53f25bddb
  Scenario: An archive names nobody
    Given a git repository on the branch "add-greeting"
    And the default branch of the remote "origin" shares the telemetry since 2026-10-01
    And the agent commits as "Alice Example" of "alice@example.com" in the time zone "Asia/Tokyo"
    And a clone has shared on the remote "origin" in the month "2026-10" the lines
      """
      {"at":"2026-10-05T01:02:03.004Z","seq":1,"record":{"id":"A","type":"state-entry"}}
      """
    When the agent runs "aoni telemetry archive"
    Then the exit code is 0
    And the month "2026-10" is on the remote "origin" in an archive alone
    And nothing in the telemetry on the remote "origin" contains "Alice"
    And nothing in the telemetry on the remote "origin" contains "alice"
    And nothing in the telemetry on the remote "origin" contains "+0900"
    And nothing in the telemetry on the remote "origin" contains the name of the machine
