Feature: Recording the findings of AgentReview
  aoni review reads the findings of the reviewer from stdin, as
  {"findings": [...]}, and records them for the change on the current
  branch in AgentReview. Each finding has a severity and the fields of its
  severity: a must finding its policy, at, evidence and fix; a task finding
  its title and cases; an imo finding its alternative and tradeoff; a nit
  finding its fix. Each place in at is a line of a file, {"file", "line"},
  with "side": "old" for a removed line, or a commit, {"commit"}, with
  "body-line" for a line of its message. A must finding may name in
  caused_by the places of the change that cause it, in the same shape.
  An error in at or caused_by names its path, such as findings[0].at. A
  must finding sends the change back to Editing, or to Stuck once the
  reviews have run over their budget, as below. With no
  must finding, the change leaves AgentReview once no task, imo or nit
  finding is left to settle. It moves to PR, with the approval
  of its working tree recorded as aoni approve records it, when for
  every file it changes from the commit its branch was created from
  the strictest human_review among the applying rules of
  .shampoo/rules/<rule>.toml that concern the file is "never";
  otherwise it moves to HumanReview. A rule concerns the files of its
  paths. A file no applying rule concerns counts as "always".
  A rule's human_review "agreed" reads as "never" when aoni agree
  recorded skip_human_review true for the change, and as "always"
  otherwise, as in docs/design.md 4.7; "always" and "never" read as they
  are, whatever was agreed. So the skip lowers only "agreed": it moves to
  PR a change whose files fall only under "agreed" or "never" rules, and
  leaves to HumanReview a file of an "always" rule, a file no applying
  rule concerns, and the files under .shampoo/ or .github/.
  The approval it records on the move to PR is by the rules, and names
  them: every rule that applies and concerns a file the change changed,
  by the stem of its file under .shampoo/rules/, in the order of their
  names, "agreed" rules lowered by the agreement among them, as
  summary.feature states and shows.
  A rule's human_review applies only while the rule applies. A rule
  without a check, as unchecked, applies by its paths alone. A rule with
  a check applies while its check, run on the change when the change
  leaves AgentReview, is judged "applies" by the rule's judge, as in
  docs/design.md 4.7; any judgment but "applies" and "workflow-failure",
  such as "not-applies", means the rule does not apply, and its files are
  left to the other rules. So a rule "dependency-updates" with
  human_review "never" whose check exits 0 on a minor bump of go.sum,
  mapped to "applies", and 1 on a major one, mapped to "not-applies",
  sends a minor bump to PR and a major one to HumanReview; and a rule
  "dependency-bump" with human_review "always" whose check finds it
  applies only on a major bump sends a major bump to HumanReview and
  leaves a minor one to a "never" rule, so that it moves to PR.
  A check judged "workflow-failure", directly or through "other", such as
  one that exits 2 or whose command the shell cannot find (127), tells
  nothing about its rule: the files its rule concerns count as "always",
  whatever its human_review, so the change moves to HumanReview, where a
  human sees it, as nothing loosens human review without a human. Files under
  .shampoo/ or .github/ always move the change to HumanReview, whatever
  rule concerns them. aoni reads the rules in the order of their names,
  as shampoo does, and the order does not change the requirement.
  In AgentReview, aoni next lists the findings
  of the latest review under "findings", each with its "id", its
  position in the review counted from 1, and with its "resolution" once
  settled. The agent that did the work settles a task, imo or nit finding
  with aoni review --resolve <id> accepted|declined. In HumanReview it
  replies in a thread of the human with aoni review --reply <thread>
  (thread.feature). A new review in
  AgentReview supersedes the latest one, as in shampoo: its findings take
  the place of the findings of the latest review and their settlements,
  whether they were settled or not.

  aoni review records, with the findings, the tree of the branch head it
  reviewed, from which the change of the next round runs. It also keeps
  that tree reachable, so that git gc cannot drop it once the commits that
  hold it are squashed or rebased away: it points the ref
  refs/aoni/changes/<branch>/<change>/reviews/<review> at the commit of the
  branch head it reviewed, whose tree is the tree it records. <change> is
  the name of the ledger of the change, and <review> the number of the
  review in it, counted from 0, so the ref sits beside the record whose
  tree it keeps. An approval it records under a "never" rule is kept as
  aoni approve keeps one (approve.feature). aoni reads the trees from the
  ledger alone; the refs only keep them.

  The refs keep the trees only while the change can still run a round.
  Every aoni next that finds the change Merged, whether it merged the
  pull request or found it merged, or Abandoned deletes whatever refs are
  left under refs/aoni/changes/<branch>/<change>/: in both states the
  change has ended, so no round runs and no change is shown from those
  trees any more, and they need no keeping, while refs kept past the end
  would pile up in every clone. Nothing read in either state needs them:
  the measures recorded the first time the change is found Merged
  (measure.feature) read the ledger and the trees of the commit the branch
  was created from and of the branch head, never a tree a ref keeps. Once
  one aoni next has deleted them all, a later one finds none left,
  deleting nothing is no error, and it reports the state as before. Only
  the refs of the change go: the ledger stays as it was, the trees it
  records among them, and the refs of another change, of an earlier
  change whose name the branch reuses or of another branch, stay. git gc
  may then drop the trees.

  When git cannot delete them, aoni next exits 2, with nothing on stdout
  and the reason on stderr: deleting its own refs is aoni's work, not the
  agent's, so the failure is the check's own, for the human
  (docs/requirements.md). The change stays as it is
  recorded, Merged or Abandoned: in Merged, the pull request aoni merged
  stays merged and the measures recorded stay, since undoing either would
  undo what has happened for the sake of the refs. As every aoni next in
  either state deletes what is left, a later one deletes the refs an
  earlier one could not, with no step of the human's but making git able
  to delete them.

  A must finding may name in "repeats" the id of a must finding of the
  latest review that it finds left unfixed, as the prompt of aoni next
  asks in a later round. A "repeats" on a finding other than must, or one
  that names no must finding of the latest review, as in the first round,
  where there is no latest review, is rejected with its path, such as
  findings[0].repeats, and the change stays in AgentReview.

  The agent that did the work may dispute a must finding in place of
  fixing it, when it reads the policy of the finding otherwise, as in
  shampoo (#489): aoni review --dispute <id> reads {"reason"} from stdin
  and records the reason for the must finding <id> of the latest review,
  the id aoni next lists. The command, its input and its id keep
  shampoo's name and shape, as aoni keeps what shampoo has (#119). A
  dispute is the push-back of docs/design.md 4.5 on a finding of
  AgentReview, as a reply is on a thread of the human: it has grounds,
  and the reviewer, not the agent, decides on it, as only the human
  resolves a thread. Only a must finding is disputed: a task, imo or nit
  finding is the agent's to decline with aoni review --resolve, while a
  must finding is settled by the next review, never by the agent.

  A dispute is recorded in Editing, where a review whose must findings
  sent the change back left it, before the work is declared done again,
  as shampoo takes a dispute while its next names no review. In
  AgentReview the prompt of the next review has been given and would not
  carry it, and in every other state there is no must finding standing
  to dispute. A dispute changes no state. The change stays in Editing,
  as the must finding stands until the next review settles it: a
  dispute is the agent's word against the finding, not a settlement. The
  agent then declares the work done, with a fix of what else it found or
  with no commit at all, and the change goes to AgentReview as after any
  must finding, where the next review settles the dispute. aoni needs no
  move of its own for a dispute, as shampoo has, since declaring the work
  done moves the change to AgentReview whether or not the tree changed.

  In Editing, while the latest review has a must finding, aoni next gives
  the "findings" of that review, listed as in AgentReview, with no
  "action": the agent learns from them which must findings to fix or
  dispute and their ids, as shampoo next gives the findings with its
  "continue" there. Editing has no "action" in aoni but "continue" from
  PR. A disputed must finding is listed with its "dispute", the reason,
  as shampoo lists it, in Editing and in AgentReview, and so in the
  prompt of the next review, which tells the reviewer to settle it
  (next.feature).

  The next review settles a dispute as in shampoo: it keeps the must
  finding by recording it again with "repeats": <its id>, which sends the
  change back to Editing as any must finding does and is not late, as
  above, or withdraws it by leaving it out. A dispute costs a review and
  nothing else: the review after it is counted and charged toward the
  budget of reviews below as any review is, so disputes that keep the
  reviews going still end in Stuck, as in shampoo.

  A must finding is disputed once: a second dispute of it is refused,
  and the first stands, as in shampoo. A new review supersedes the
  latest one with its disputes, as with its settlements.

  A must finding kept after a dispute is not disputed again, as in
  shampoo (#500): the reviewer has read the agent's reason against the
  policy and kept the finding, so the agent fixes it, and a second
  dispute would only cost reviews until Stuck. A must finding of the
  latest review is kept when its "repeats" names a must finding of the
  review before it that was disputed, or that was kept in its turn, as
  shampoo marks it. aoni knows it from what it records already, the
  "repeats" of the latest review and disputes/<review>/ of the review
  before it, read back review by review, and records nothing more: one
  record of each fact leaves no second one to disagree with it. A must
  finding that repeats one left unfixed with no dispute is not kept: the
  agent has not been heard on it, and may dispute it. aoni next lists a
  kept must finding with "kept": true, the name and shape shampoo next
  gives it (#119), in Editing and in AgentReview, and so in the prompt of
  the next review, which carries the findings as "findings" lists them:
  the agent learns from it that the finding is to be fixed, and the
  reviewer that its dispute was settled already.

  aoni refuses a dispute as aoni review --resolve refuses a settlement,
  as the agent's error (docs/requirements.md), where shampoo exits 2: it
  exits 1, with nothing on stdout and the reason on stderr, records
  nothing, and the change stays as it was. So it does with an id that
  names no must finding of the latest review, as 0, a task, imo or nit
  finding, no finding, or no review at all; a must finding already
  disputed; a must finding kept after a dispute, which stays kept and
  undisputed; a dispute outside Editing; and input that is not one JSON
  object of a "reason" that is a string and not empty, as no input,
  input that is not JSON, a "reason" missing or of another type, and a
  key other than "reason", as aoni review --reply rejects them
  (thread.feature). A "reason" made
  only of white space says nothing and is rejected as an empty one is
  (thread.feature). A reason longer than the limit of the texts of a
  finding below is refused as well.

  Arguments aoni review cannot parse are not the agent's work but aoni's
  usage: an id that is missing or not a whole number, such as one, 1.5 or
  -1, a resolution other than accepted or declined, and an argument too
  few or too many, for --resolve as for --dispute. shampoo 0.0.9 refuses
  every argument it cannot parse with exit 2, before it reads any state,
  and aoni keeps what shampoo has (#119); help.feature says the same: a
  flag aoni does not take is aoni's usage, exit 2. So aoni review exits
  2 for them, not 1, with nothing on stdout and the reason on stderr,
  records nothing, and the change stays as it was. shampoo reads -1 as a
  number and refuses it only once it reads the review, with exit 2 as
  well; aoni's id is a whole number, so -1 fails its parse. 0 is a whole
  number that names no finding, as ids count from 1, so it is refused as
  an id that names no finding is, with exit 1.

  Under the ledger of the change, disputes/<review>/<id>.json records the
  dispute of the must finding <id> of the review <review>, counted from
  0 as for the refs above, and holds {"reason"}. aoni writes it once, by
  exclusive create, so a dispute is recorded whole or not at all and a
  second one of the same finding is refused. A ledger aoni cannot write
  is aoni's own failure: aoni review exits 2.

  A must finding says the change breaks a policy, and the reviewer
  reviews the change against the policies marked for review alone, the
  "policies" aoni next gives in AgentReview (next.feature). So aoni review
  refuses a finding whose policy is not a policy marked for review, as
  shampoo does (#519): aoni keeps what shampoo has (#119). aoni reads the
  policies as aoni next reads them in AgentReview: from
  .shampoo/policies/<id>.toml in the working tree, a policy marked for
  review when its "review" is true, and a policy file aoni cannot take
  is aoni's own failure, exit 2. A policy whose file has "review" false
  or no "review" is not marked for review, and a policy with no file does
  not exist; both are refused. The refusal is the agent's error and not
  aoni's (docs/requirements.md), where shampoo exits 2: aoni review exits
  1, as for a finding of the wrong shape, with nothing on stdout and on
  stderr the path of the policy, such as findings[0].policy, saying that
  it is not marked for review or that it does not exist, and naming the
  policies marked for review, as shampoo names them, so that the reviewer
  sees which policy to name. It records nothing, one such finding
  refusing the whole review, and the change stays in AgentReview. Only a
  must finding has a policy. A policy on a task, imo or nit finding is a
  key that is no field of its severity and is refused as such; shampoo
  judges that policy as well, and so does aoni: a policy there that is
  not marked for review is one violation more, with the same path.

  A must finding says the change breaks a policy, so aoni review refuses
  one placed where the change is not, as shampoo does: aoni keeps what
  shampoo has, as next.feature states. The change is the one the prompt
  of aoni next gives in the first round, from the tree of the commit the
  branch was created from to the tree of the branch head. A line of a file
  is in it when the change adds that line, and a removed line when the
  change removes it, counted in the file as it was. A commit, with or
  without "body-line", is in it when it is a commit on the branch since
  its creation, as for the fixup commits below, named by its hash or the
  start of it, as shampoo matches it. Every place of at is to be in the
  change. A must finding with caused_by is judged by caused_by in place of
  at, as in shampoo: caused_by names where in the change a finding outside
  it comes from, so every place of caused_by is to be in the change, and
  at may lie outside it. The change is the whole change in every round, not
  the change since the latest review, and "repeats" exempts no place: a
  must finding left unfixed is still about the change. One must finding
  refused refuses the whole review, as a finding of the wrong shape does:
  aoni review exits 1, as the place is the agent's error and not aoni's
  (docs/requirements.md), where shampoo exits 2, with nothing on stdout
  and the path of the place on stderr, such as findings[1].at or
  findings[0].caused_by, records nothing, and the change stays in
  AgentReview. A task, imo or nit finding has no place to refuse, as
  caused_by is rejected on it above, so it is recorded as before, as in
  shampoo, even for a change with no commits, where no must finding can
  be.

  aoni review parses the sha of a commit place, in at and in caused_by,
  before it judges where the place is (#494). A sha is the hash of a
  commit or the start of it: hex digits, 7 or more, as shampoo refuses one
  shorter than 7 when it parses the place, and aoni keeps what shampoo
  has (#119). It has no greatest number of digits, as shampoo has none: a sha longer
  than any hash git gives names no commit of the change, so it is refused
  as outside it, as above, and a limit would be one more value to keep.
  Its digits are hex, as git names an object by hex digits alone, so a
  sha with any other character names no commit and says the place is
  malformed. Its digits may be in either case, as git reads A to F as a to
  f, and aoni review lowers them when it parses them, so a commit has one
  spelling, the one git writes: the place is recorded, and aoni next lists
  it, in lower case. A sha that is not this is a place of the wrong shape:
  aoni review exits 1, as for the other malformed places above, with
  nothing on stdout and on stderr the path of the place, such as
  findings[0].at or findings[0].caused_by, records nothing, and the change
  stays in AgentReview. It is refused so even at a must finding with
  caused_by, whose at may lie outside the change, since a place that names
  no commit is malformed wherever it lies. A commit place is then in the
  change when its sha starts the hash of a commit of the change, as
  above. As the parse lowers the sha and holds it to 7 digits or more, a
  sha of 4 to 6 digits, which aoni matched before, is refused, and the
  match itself neither counts nor lowers the digits: shampoo matches a
  sha of 7 or more, and a shorter start of a hash names a commit less
  surely as the commits pile up.

  aoni review also refuses a late must finding, as shampoo does: one
  placed only where the change since the latest review has not touched. It
  was there to find in the latest review, and finding it now costs a round,
  so the findings of a change come all at once. The change since the
  latest review is the one the prompt of a later round gives (next.feature):
  from the tree the latest review recorded to the tree of the branch head,
  trees and not commits, as agents remake commits, so the reviewer is held
  to the change it is shown. A must finding is not late when one of its
  places is a line that change adds, a removed line, counted in the file
  as it was when the branch was created, that the change had not yet
  removed at the tree of the latest review, or a commit, with or without
  "body-line": commits are not compared, as their hashes change when
  agents remake them. A must finding with caused_by is judged by caused_by
  in place of at, as for its place above, since the cause is where the
  change is. A must finding with "repeats" is not judged: a must finding
  left unfixed was found in time. No finding of the first round is late,
  as there is no latest review to compare with; nor is one whose latest
  review was recorded before aoni kept its tree, as its change runs from
  the commit the branch was created from, as next.feature states. A review
  that supersedes the latest one with no change since finds every must
  finding at a line late. aoni refuses a late must finding as one placed
  outside the change: aoni review exits 1, with nothing on stdout, and on
  stderr the path of the places judged, such as findings[0].at or
  findings[0].caused_by, and that the finding is late; it records nothing,
  one late finding refusing the whole review, and the change stays in
  AgentReview. "no-late-must" under [state-machine.review.findings] of
  .shampoo/settings.toml, true while the file or the key is absent, as in
  shampoo, turns the refusal off when false; the budget of reviews below
  still bounds the rounds. aoni reads it with the budget of reviews, in
  any shape of TOML: a "no-late-must" that is not a boolean, or a
  [state-machine.review.findings] that is not a table, is aoni's own
  failure, and the change stays in AgentReview.

  aoni counts the reviews of the change as shampoo counts them before it
  gives up on must findings that do not converge. A review is charged when
  it has as many must findings as the review before it among the reviews
  counted, as below, or more. A review with a must finding moves the
  change to Stuck, in place of Editing, and
  names Stuck on stderr, when it comes beyond "max-reviews" reviews, or
  when it is charged and the charged reviews then number more than
  "max-failed-attempts", both under [state-machine.review] of
  .shampoo/settings.toml, 5 and 2 while the file or the key is absent, as
  in shampoo. A review with no must finding never moves the change to
  Stuck. The reviews counted are those recorded since the latest direction
  of the human in Stuck, or since the change began while there is none, so
  the count starts again with a direction. aoni reads the settings from the
  working tree when a review has a must finding, as aoni guard task reads
  them when a run fails: the table in any shape of TOML, beside other keys
  it ignores. A "max-reviews" below 1 or not an integer, a
  "max-failed-attempts" that is negative or not an integer, a
  [state-machine.review] that is not a table, and a file that is not TOML
  are aoni's own failure: aoni review records nothing, and the change
  stays in AgentReview. aoni gives no turn to repair the harness first,
  as with the failed runs of aoni guard task (next.feature).

  The move to PR under a "never" rule is refused as aoni approve refuses
  it: while a commit on the branch since its creation has a subject that
  starts with "fixup!" or "squash!", aoni review and aoni review --resolve
  exit 1 with nothing on stdout, name the commit on stderr, record
  nothing, and the change stays in AgentReview. A move to HumanReview is
  not refused, as fixes during review go on as such commits.

  A field of a finding, or an item of "cases", made only of white space is
  rejected as an empty one is, with the field named on stderr, as
  thread.feature states for every word of the human or the agent, and the
  change stays in AgentReview. A place is no word: its "file" is a name.

  aoni review limits the length of the texts of a finding, as shampoo
  does (#490): aoni keeps what shampoo has (#119), and shampoo limits
  them so that evidence, fixes, alternatives and cases stay apart rather
  than mixed in prose. "max-comment-length" under
  [state-machine.review.findings] of .shampoo/settings.toml, 500 while
  the file or the key is absent, as in shampoo, is the most characters a
  text may have. The texts are the fields the reviewer writes in words,
  as shampoo has them: evidence and fix of a must finding, title and each
  item of cases of a task finding, alternative and tradeoff of an imo
  finding, and fix of a nit finding. policy is no text, as it names a
  policy, nor are at and caused_by, as they are places: shampoo limits
  none of them. aoni counts the characters of a text as shampoo does, in
  Unicode code points, not bytes, so that a text in a script of several
  bytes a character, such as Japanese, is held to the same limit as one
  in ASCII.

  A text over the limit is refused as a finding of the wrong shape is,
  as the agent's error and not aoni's (docs/requirements.md), where
  shampoo exits 2: aoni review exits 1, with nothing on stdout and on
  stderr the path of the text, such as findings[0].evidence or
  findings[0].cases[0], records nothing, one text over the limit refusing
  the whole review, and the change stays in AgentReview. The reason of a
  dispute is held to the same limit, as shampoo holds it by the same
  setting: a reason over it is refused as a malformed dispute is above,
  aoni review --dispute exiting 1 and recording nothing, and the change
  stays in Editing with the must finding undisputed.

  aoni reads the limit from the working tree when aoni review records a
  review with a finding, and when aoni review --dispute records a dispute,
  as each then has a text to hold to it; a review with no findings has
  none. A "max-comment-length" below 1, as shampoo refuses it, or not an
  integer, a [state-machine.review.findings] that is not a table, and a
  file that is not TOML are aoni's own failure, as for the budget of
  reviews below: aoni review exits 2, with nothing on stdout and the
  reason on stderr, records nothing, and the change stays as it was.

  aoni next does not tell the reviewer the limit, as shampoo's prompt
  does not: the refusal names the text over it, and the prompt already
  tells the reviewer to fix what a refusal names and record the findings
  again (next.feature).

  aoni review takes a finding only of a severity in use, as shampoo
  does: the "severities" under [state-machine.review] of
  .shampoo/settings.toml, all four while the file or the key is absent,
  as next.feature states. A finding of a severity not in use is refused
  as one of an unknown severity is, as the agent's error and not aoni's,
  where shampoo exits 2: aoni review exits 1, with nothing on stdout and
  on stderr the path of its severity, such as findings[1].severity, and
  the severity, records nothing, one such finding refusing the whole
  review, and the change stays in AgentReview. aoni reads them from the
  working tree when aoni review records a review with a finding, as for
  the limit of the texts above; a review with no findings has no
  severity to hold to them. "severities" that aoni next refuses
  (next.feature) are aoni's own failure here too: aoni review exits 2,
  with nothing on stdout and the reason on stderr, records nothing, and
  the change stays as it was.

  aoni review names every violation of a review at once, as shampoo
  does (#518): aoni keeps what shampoo has (#119), and a refusal that
  names only the first violation costs the reviewer a run for each one.
  It gathers in one run every refusal above that a finding earns, from
  every finding: a field missing, empty, of only white space, of the
  wrong type or not of its severity, a finding that is not an object, a
  severity missing or unknown, a policy not marked for review, a place of
  the wrong shape, a "repeats" that names no must finding of the latest
  review, and a text over the limit. It gathers with them the refusals
  that need the repository, a place outside the change and a late must
  finding, as shampoo gathers them with the rest: the reviewer fixes
  them all alike before it records the findings again, and to hold them
  back until the rest are fixed would cost the round trip this saves. A
  finding whose severity is missing or unknown is named for its severity
  alone, as in shampoo, as its fields are those of its severity.

  aoni review then exits 1, as for each refusal above, with nothing on
  stdout, records nothing, and the change stays in AgentReview. On stderr
  it gives one line for each violation, with its path, finding by
  finding in the order of the input, as shampoo walks the findings in
  turn. One line each, as shampoo puts each violation on a line of its
  own, lets the reviewer read each refusal apart.

  Within a finding the violations come in a fixed order, not in the order
  of its keys in the input: Go's encoding/json, which reads the input,
  drops the order of the keys of an object, and keeping it would take a
  parse of the tokens of the input, a parser of aoni's own for an order
  that tells the reviewer nothing the path does not. The fixed order is
  shampoo's (#119), which checks the fields of a severity in their order
  before it judges where the places lie, and judges lateness last: first
  the fields of its severity in their order, policy, at, evidence and fix
  for a must finding, title and cases for a task finding, alternative and
  tradeoff for an imo finding, fix for a nit finding, and within a field
  its items in their order, such as findings[0].at[0] before
  findings[0].at[1], a policy not marked for review being a violation of
  the field policy, as its path says; then caused_by; then each key that
  is no field of it, in the order of their names, as shampoo walks them
  in the order of a Go map, which is none, a policy among them followed
  by its line when it is not marked for review; then each place outside
  the change; then a "repeats" that names no must finding of the latest
  review; and last the finding late.

  A place counts as shampoo counts it. Each place outside the change is
  a violation of its own, with the path of the place, such as
  findings[1].at[0], in the order of the places judged, those of at or
  of caused_by, as shampoo gives a line to each place outside the
  change. A late finding is one violation more, with the path of the
  places judged, such as findings[1].at, as lateness judges the finding
  by all its places and not by one. A finding outside the change is
  judged late as well, as shampoo judges the two apart: a must finding
  whose only place, line 1 of README.md, is neither in the change nor
  touched by the change since the latest review gives two lines,
  findings[1].at[0] outside the change and then findings[1].at late. A
  place of the wrong shape is a violation of its field, at or caused_by,
  and the places of the right shape beside it are still judged, as
  shampoo judges every place it could parse.

  What leaves nothing past it to read is still refused alone, as in
  shampoo, which refuses such input before it looks at any finding: no
  input, input that is not JSON, JSON that is not one object, a review
  without "findings", and "findings" that is not a list. So is aoni's
  own failure, such as settings that are not valid, which exits 2: it is
  not the reviewer's to fix. The refusal of a move to PR while a fixup
  commit is on the branch is no violation of the review, as it judges
  the branch and not the findings, and stays as it is.

  @sha:7c6ce833f766
  Scenario: On the default branch there is no change to review
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:cb96dfb7ab07
  Scenario: On a detached HEAD there is no change to review
    Given a git repository on a detached HEAD
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:aab5ebdb1a8e
  Scenario: A review with no findings moves the change to HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:8749c7035258
  Scenario: Each review keeps the tree it reviewed under a ref of aoni's own
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And the ref "reviews/0" of the change points at a commit whose tree is the tree of the commit "Change greeting.txt"
    And the ref "reviews/1" of the change points at a commit whose tree is the tree of the commit "Change farewell.txt"

  @sha:82352175d2c0
  Scenario: A review with a must finding sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:0a82dc92f045
  Scenario: A review with a must finding among other findings sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding and a nit finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:9fd3afae6f0d
  Scenario Outline: A review with only a finding to settle keeps the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

    Examples:
      | severity |
      | task     |
      | imo      |
      | nit      |

  @sha:688bb9fd97e0
  Scenario: Reviewing in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:4da5f3744e9b
  Scenario: Reviewing in Editing leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:e1ddf827cda4
  Scenario: Reviewing in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:932b3491df36
  Scenario: Reviewing again in HumanReview leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni review" with a must finding
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"

  @sha:14de7d57e2b4
  Scenario: Reviewing with no input leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"

  @sha:23602223894e
  Scenario: Reviewing with input that is not JSON leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with findings that are not JSON
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"

  @sha:73cbabbf0039
  Scenario: Reviewing with JSON that is not an object leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with findings inside a JSON array
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"

  @sha:4c43474aa697
  Scenario: Reviewing without the list of findings leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with an empty JSON object
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings"
    And "aoni next" still reports the state "AgentReview"

  @sha:b1ef8d0b3b06
  Scenario: Reviewing with a finding of an unknown severity leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a "should" finding
    Then the exit code is 1
    And stdout is empty
    And stderr contains "should"
    And "aoni next" still reports the state "AgentReview"

  @skip
  @sha:67ffdf54ea1a
  Scenario: Reviewing with a finding of a severity not in use leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.review.severities = ["must", "imo"]
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding and a nit finding
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[1].severity"
    And stderr contains "nit"
    And stderr does not contain "findings[0]"
    And "aoni next" still reports the state "AgentReview"

  @sha:4b7e1a9411bc
  Scenario Outline: Severities in use that are not valid are the failure of aoni
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a nit finding
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview" once the settings file is removed

    Examples:
      | line                                                 |
      | state-machine.review.severities = ["task", "nit"]    |
      | state-machine.review.severities = ["must", "should"] |

  @skip
  @sha:14856f77b454
  Scenario: Reviewing with findings of the severities in use records them
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.review.severities = ["nit", "must"]
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding and a nit finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @skip
  @sha:cf2cd8efd777
  Scenario: A review with no findings is recorded even under severities that are not valid
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.review.severities = ["task", "nit"]
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:0d20ee361fb5
  Scenario: Reviewing with a finding without a severity leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a finding without a severity
    Then the exit code is 1
    And stdout is empty
    And stderr contains "severity"
    And "aoni next" still reports the state "AgentReview"

  @sha:29691b8fe5b1
  Scenario Outline: Reviewing with a finding without a field of its severity leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding but no <field>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<field>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity | field       |
      | must     | policy      |
      | must     | at          |
      | must     | evidence    |
      | must     | fix         |
      | task     | title       |
      | task     | cases       |
      | imo      | alternative |
      | imo      | tradeoff    |
      | nit      | fix         |

  @sha:e42243a81968
  Scenario Outline: Reviewing with a finding with an empty field leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding but an empty <field>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<field>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity | field       |
      | must     | policy      |
      | must     | at          |
      | must     | evidence    |
      | must     | fix         |
      | task     | title       |
      | task     | cases       |
      | imo      | alternative |
      | imo      | tradeoff    |
      | nit      | fix         |

  @sha:cdee9ac4d723
  Scenario Outline: Reviewing with a finding with a field of only white space leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding but <field> of only white space
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<field>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity | field       |
      | must     | policy      |
      | must     | evidence    |
      | must     | fix         |
      | task     | title       |
      | task     | cases       |
      | imo      | alternative |
      | imo      | tradeoff    |
      | nit      | fix         |

  @sha:ff1422e71671
  Scenario: Reviewing with a task finding with an item of only white space in cases leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a task finding but an item of only white space in cases
    Then the exit code is 1
    And stdout is empty
    And stderr contains "cases"
    And "aoni next" still reports the state "AgentReview"

  @sha:0a5bd08cfcc9
  Scenario Outline: Reviewing with a finding with a field of the wrong type leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding but <field> of the wrong type
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<field>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity | field       |
      | must     | policy      |
      | must     | at          |
      | must     | evidence    |
      | must     | fix         |
      | task     | title       |
      | task     | cases       |
      | imo      | alternative |
      | imo      | tradeoff    |
      | nit      | fix         |

  @sha:564019796621
  Scenario Outline: Reviewing with a finding with a field not of its severity leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding with an extra <field>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<field>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity | field    |
      | must     | title    |
      | task     | fix      |
      | imo      | evidence |
      | nit      | title    |

  @sha:abb561f0a342
  Scenario Outline: Reviewing with a must finding on a policy not marked for review leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And a policy "layout" not for review
    And a policy "tests"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with the input {"findings": [{"severity": "must", "policy": "<policy>", "at": [{"file": "greeting", "line": 1}], "evidence": "a", "fix": "a"}]}
    Then the exit code is 1
    And stdout is empty
    And stderr names, one line each and in this order:
      | path               | words   |
      | findings[0].policy | <words> |
    And stderr contains "functions"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | policy | words                    |
      | layout | is not marked for review |
      | tests  | is not marked for review |
      | naming | does not exist           |

  @sha:ed8e16c7d52f
  Scenario: Reviewing with a must finding on a policy marked for review in the working tree sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And a policy "layout" for review
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with the input {"findings": [{"severity": "must", "policy": "layout", "at": [{"file": "greeting", "line": 1}], "evidence": "a", "fix": "a"}]}
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:a227d503c65f
  Scenario Outline: Reviewing with a policy aoni cannot read reports its own failure
    Given a git repository on the branch "add-greeting"
    And a policy "functions" <shape>
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with the input {"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "greeting", "line": 1}], "evidence": "a", "fix": "a"}]}
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

    Examples:
      | shape                    |
      | that is not TOML         |
      | whose review is a string |

  @sha:cb4ddc098cc5
  Scenario: Reviewing with findings that are not a list leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with findings in an object
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings"
    And "aoni next" still reports the state "AgentReview"

  @sha:90405f5f7bb4
  Scenario: Reviewing with a finding that is not an object leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a finding that is a string
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings"
    And "aoni next" still reports the state "AgentReview"

  @sha:240038be7cc4
  Scenario: Reviewing with a severity of the wrong type leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a finding whose severity is a number
    Then the exit code is 1
    And stdout is empty
    And stderr contains "severity"
    And "aoni next" still reports the state "AgentReview"

  @sha:55cf0b83e167
  Scenario Outline: A review with a must finding at any kind of place sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding at <place>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | place                      |
      | a line                     |
      | a removed line             |
      | a commit                   |
      | a line of a commit message |

  @sha:8a7080c8cb74
  Scenario Outline: Reviewing with a must finding at a place of the wrong shape leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding at <place>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].at"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | place                                           |
      | an empty object                                 |
      | a file without a line                           |
      | a line without a file                           |
      | a line that is not a number                     |
      | a line on an unknown side                       |
      | a line with a commit                            |
      | a commit with a side                            |
      | a line of a commit message that is not a number |
      | a string                                        |

  @sha:2f2934df3d4a
  Scenario Outline: A review with a must finding caused by any kind of place sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding caused by <cause>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | cause                      |
      | a line                     |
      | a removed line             |
      | a commit                   |
      | a line of a commit message |

  @sha:68f9b0781744
  Scenario Outline: Reviewing with a must finding with caused_by of the wrong shape leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding caused by <cause>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].caused_by"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | cause                     |
      | no place                  |
      | a line outside a list     |
      | an empty object           |
      | a file without a line     |
      | a line on an unknown side |
      | a line with a commit      |
      | a string                  |

  @sha:722548b97663
  Scenario Outline: Reviewing with caused_by on a finding other than must leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding caused by a line
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].caused_by"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity |
      | task     |
      | imo      |
      | nit      |

  @sha:c0d78e755088
  Scenario: A must finding that repeats a must finding of the latest review sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding that repeats the finding 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:a0a9db03e84b
  Scenario: Reviewing the first round with a must finding that repeats leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding that repeats the finding 1
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].repeats"
    And "aoni next" still reports the state "AgentReview"

  @sha:968c44e7afc8
  Scenario: Reviewing with a must finding that repeats a finding other than must leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding that repeats the finding 2
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].repeats"
    And "aoni next" still reports the state "AgentReview"

  @sha:20d21ac07dc9
  Scenario Outline: Reviewing with repeats on a finding other than must leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding that repeats the finding 1
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].repeats"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity |
      | task     |
      | imo      |
      | nit      |

  @sha:6be727113798
  Scenario Outline: Reviewing with a must finding at a place outside the change leaves the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at <place>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].at"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | place                                                     |
      | line 1 of "README.md"                                     |
      | line 2 of "greeting.txt"                                  |
      | the removed line 1 of "README.md"                         |
      | the commit "Initial commit"                               |
      | the line 1 of the body of the commit "Initial commit"  |

  @sha:fbdbe86695a1
  Scenario Outline: A review with a must finding at a place of the change sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "README.md" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at <place>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | place                                                       |
      | line 1 of "README.md"                                       |
      | the removed line 1 of "README.md"                           |
      | the commit "Change README.md"                               |
      | the line 1 of the body of the commit "Change README.md"  |

  @sha:ca63db2e0875
  Scenario: Reviewing with a must finding at a line of the change and a line outside it leaves the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt" and line 1 of "README.md"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].at"
    And "aoni next" still reports the state "AgentReview"

  @sha:80252a0a2f28
  Scenario: A review with a must finding outside the change caused by a line of the change sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "README.md" caused by line 1 of "greeting.txt"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:2c7ff80b8dfe
  Scenario Outline: Reviewing with a must finding caused by a place outside the change leaves the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt" caused by <cause>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].caused_by"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | cause                                                |
      | line 1 of "README.md"                                |
      | the commit "Initial commit"                          |
      | line 1 of "greeting.txt" and line 1 of "README.md"   |

  @sha:1e3d2350f3e4
  Scenario Outline: A review with a must finding at a commit of the change named by a sha sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "README.md" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at <place>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | place                                                                 |
      | the first 7 characters of the commit "Change README.md"               |
      | the commit "Change README.md" in capitals                             |
      | the first 7 characters of the commit "Change README.md" in capitals   |

  @sha:b5d7ae6c3cb9
  Scenario Outline: Reviewing with a must finding at a commit of a malformed sha leaves the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at <place> caused by <cause>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<path>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | place                                                       | cause                                                       | path                  |
      | the first 6 characters of the commit "Change greeting.txt"  | line 1 of "greeting.txt"                                    | findings[0].at        |
      | the commit hash "g1b2c3d"                                   | line 1 of "greeting.txt"                                    | findings[0].at        |
      | line 1 of "README.md"                                       | the first 6 characters of the commit "Change greeting.txt"  | findings[0].caused_by |

  @sha:52dfde2b9db6
  Scenario: A must finding at a commit named in capitals is listed in lower case
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "README.md" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at the first 7 characters of the commit "Change README.md" in capitals
    Then the exit code is 0
    And "aoni next" lists the must finding with id 1 placed at the first 7 characters of the commit "Change README.md"

  @sha:ddaa7fa105cd
  Scenario: Reviewing with a must finding outside the change after a must finding of the change records neither
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt", then one placed at line 1 of "README.md"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[1].at"
    And "aoni next" still reports the state "AgentReview"

  @sha:a14ca4590a1b
  Scenario: A must finding of a later round that repeats one at a line an earlier round added sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt" that repeats the finding 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:f6f9c65facc6
  Scenario: Reviewing a later round with a must finding outside the change that repeats one leaves the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "README.md" that repeats the finding 1
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].at"
    And "aoni next" still reports the state "AgentReview"

  @sha:f349473109ac
  Scenario: Reviewing a later round with a must finding at a line the change since the latest review has not touched leaves the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].at"
    And stderr contains "late"
    And "aoni next" still reports the state "AgentReview"

  @sha:363142622df8
  Scenario Outline: A must finding of a later round at a place of the change since the latest review sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at <place>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | place                                                  |
      | line 1 of "farewell.txt"                               |
      | line 1 of "greeting.txt" and line 1 of "farewell.txt"  |

  @sha:cf4da757164b
  Scenario: Reviewing a later round with a must finding at a line the change removed before the latest review leaves the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "README.md" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "README.md"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at the removed line 1 of "README.md"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].at"
    And stderr contains "late"
    And "aoni next" still reports the state "AgentReview"

  @sha:62372b0f1a21
  Scenario: A must finding of a later round at a line the change removed since the latest review sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "README.md" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at the removed line 1 of "README.md"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:47eef8ff6692
  Scenario Outline: A must finding of a later round at a commit of an earlier round sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at <place>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | place                                                        |
      | the commit "Change greeting.txt"                             |
      | the line 1 of the body of the commit "Change greeting.txt"   |

  @sha:6a5a390181ec
  Scenario: Reviewing a later round with a must finding caused by a line the change since the latest review has not touched leaves the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "farewell.txt" caused by line 1 of "greeting.txt"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].caused_by"
    And stderr contains "late"
    And "aoni next" still reports the state "AgentReview"

  @sha:98ca8572411b
  Scenario: A must finding of a later round caused by a line of the change since the latest review sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt" caused by line 1 of "farewell.txt"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:54cc89bb795a
  Scenario: A must finding of a later round caused by a line the change since the latest review has not touched that repeats one sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "README.md" caused by line 1 of "greeting.txt" that repeats the finding 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:676c3d1a284c
  Scenario: Reviewing a later round with a must finding of the change since the latest review, then a late one records neither
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "farewell.txt", then one placed at line 1 of "greeting.txt"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[1].at"
    And stderr contains "late"
    And "aoni next" still reports the state "AgentReview"

  @sha:b540cd9520fd
  Scenario: Reviewing again with a must finding with no change since the latest review leaves the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].at"
    And stderr contains "late"
    And "aoni next" still reports the state "AgentReview"

  @sha:b01dbbfd0cdc
  Scenario: A must finding of a later round at a line a latest review recorded without its tree saw sends the change back to Editing
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And the ledger holds the review without its tree
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:5cd4bae4256e
  Scenario Outline: A late must finding is recorded when the settings of shampoo turn the refusal off
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And a settings file committed on the branch with the line <line>
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | line                                                                 |
      | state-machine.review.findings.no-late-must = false                   |
      | state-machine = { review = { findings = { no-late-must = false } } } |

  @sha:5e7ebd6f3162
  Scenario Outline: A late must finding is refused while the settings of shampoo leave the refusal on
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And a settings file committed on the branch with the line <line>
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of "greeting.txt"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].at"
    And stderr contains "late"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | line                                              |
      | [orchestrator]                                    |
      | [state-machine.review.findings]                   |
      | state-machine.review.findings.no-late-must = true |

  @sha:5b938f2eb7e5
  Scenario Outline: A refusal of late must findings that is not valid is the failure of aoni
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And a settings file committed on the branch with the line <line>
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding placed at line 1 of ".shampoo/settings.toml"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview" once the settings file is removed

    Examples:
      | line                                                 |
      | state-machine.review.findings.no-late-must = "false" |
      | state-machine.review.findings.no-late-must = 0       |
      | state-machine.review.findings = 3                    |

  @sha:09661a416157
  Scenario Outline: A review with no text of a finding over the limit of the settings of shampoo is recorded
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding whose <field> is "<character>" repeated <count> times
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "<state>"

    Examples:
      | line                                                                    | severity | field    | character | count | state       |
      | state-machine.review.findings.max-comment-length = 10                   | nit      | fix      | a         | 10    | AgentReview |
      | state-machine = { review = { findings = { max-comment-length = 10 } } } | nit      | fix      | a         | 10    | AgentReview |
      | state-machine.review.findings.max-comment-length = 10                   | must     | evidence | é         | 10    | Editing     |
      | state-machine.review.findings.max-comment-length = 10                   | task     | cases    | あ        | 10    | AgentReview |
      | state-machine.review.findings.max-comment-length = 10                   | must     | policy   | a         | 11    | Editing     |
      | [orchestrator]                                                          | nit      | fix      | a         | 500   | AgentReview |

  @sha:d0a563fc9b06
  Scenario Outline: Reviewing with a text of a finding over the limit of the settings of shampoo leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding whose <field> is "<character>" repeated <count> times
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<path>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | line                                                                    | severity | field       | character | count | path                    |
      | state-machine.review.findings.max-comment-length = 10                   | must     | evidence    | a         | 11    | findings[0].evidence    |
      | state-machine.review.findings.max-comment-length = 10                   | must     | fix         | a         | 11    | findings[0].fix         |
      | state-machine.review.findings.max-comment-length = 10                   | task     | title       | a         | 11    | findings[0].title       |
      | state-machine.review.findings.max-comment-length = 10                   | task     | cases       | あ        | 11    | findings[0].cases[0]    |
      | state-machine.review.findings.max-comment-length = 10                   | imo      | alternative | a         | 11    | findings[0].alternative |
      | state-machine.review.findings.max-comment-length = 10                   | imo      | tradeoff    | a         | 11    | findings[0].tradeoff    |
      | state-machine = { review = { findings = { max-comment-length = 10 } } } | nit      | fix         | a         | 11    | findings[0].fix         |
      | [orchestrator]                                                          | nit      | fix         | a         | 501   | findings[0].fix         |

  @sha:ad013888037e
  Scenario: Reviewing with a text over the limit in the second finding records neither finding
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.review.findings.max-comment-length = 10
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with the input {"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "greeting", "line": 1}], "evidence": "a", "fix": "a"}, {"severity": "nit", "fix": "aaaaaaaaaaa"}]}
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[1].fix"
    And "aoni next" still reports the state "AgentReview"

  @sha:a7c912372db6
  Scenario: Every violation of a review is named at once
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding placed at line 1 of "greeting.txt"
    And a settings file committed on the branch with the line state-machine.review.findings.max-comment-length = 10
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with the input {"findings": [{"fix": "aaaaaaaaaaa", "evidence": "aaaaaaaaaaa", "at": [{"file": "farewell.txt", "line": 1}], "policy": "functions", "severity": "must"}, {"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "a", "fix": "a"}, {"severity": "must", "policy": "functions", "at": [{"file": "greeting.txt", "line": 1}], "evidence": "a", "fix": "a"}, {"severity": "nit", "fix": ""}, {"severity": "imo", "alternative": "a", "tradeoff": "a", "fix": "a"}]}
    Then the exit code is 1
    And stdout is empty
    And stderr names, one line each and in this order:
      | path                 | words                        |
      | findings[0].evidence | more than max-comment-length |
      | findings[0].fix      | more than max-comment-length |
      | findings[1].at[0]    | is outside the change        |
      | findings[1].at       | is late                      |
      | findings[2].at       | is late                      |
      | findings[3].fix      | empty                        |
      | findings[4].fix      | is not a field               |
    And "aoni next" still reports the state "AgentReview"

  @sha:88ba89df8f34
  Scenario: A finding without a known severity is named for its severity alone among the other violations
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with the input {"findings": [{"fix": "", "evidence": ""}, {"severity": "should", "fix": "", "evidence": ""}, {"severity": "nit", "fix": ""}]}
    Then the exit code is 1
    And stdout is empty
    And stderr names, one line each and in this order:
      | path                 | words    |
      | findings[0]          | severity |
      | findings[1].severity | should   |
      | findings[2].fix      | empty    |
    And stderr does not contain "findings[0].fix"
    And stderr does not contain "findings[0].evidence"
    And stderr does not contain "findings[1].fix"
    And stderr does not contain "findings[1].evidence"
    And "aoni next" still reports the state "AgentReview"

  @sha:5751c1e44a58
  Scenario: A finding that is not an object is named among the other violations
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with the input {"findings": [{"severity": "nit", "fix": ""}, "Spell greeting in the help", {"severity": "nit", "fix": ""}]}
    Then the exit code is 1
    And stdout is empty
    And stderr names, one line each and in this order:
      | path            | words               |
      | findings[0].fix | empty               |
      | findings[1]     | not one JSON object |
      | findings[2].fix | empty               |
    And "aoni next" still reports the state "AgentReview"

  @sha:d620c7711980
  Scenario: A policy not marked for review is named among the other violations
    Given a git repository on the branch "add-greeting"
    And a policy "layout" not for review
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with the input {"findings": [{"severity": "must", "policy": "layout", "at": [{"file": "greeting", "line": 1}], "evidence": "", "fix": "a"}, {"severity": "nit", "fix": "a", "policy": "naming"}]}
    Then the exit code is 1
    And stdout is empty
    And stderr names, one line each and in this order:
      | path                 | words                    |
      | findings[0].policy   | is not marked for review |
      | findings[0].evidence | empty                    |
      | findings[1].policy   | is not a field           |
      | findings[1].policy   | does not exist           |
    And "aoni next" still reports the state "AgentReview"

  @sha:4e18df621108
  Scenario: The places of a finding are named in the order of its places, those of the wrong shape first
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with the input {"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}, {"commit": "abc"}, {"file": "greeting.txt", "line": 1}, {"file": "greeting.txt", "line": 2}], "evidence": "a", "fix": "a"}]}
    Then the exit code is 1
    And stdout is empty
    And stderr names, one line each and in this order:
      | path              | words                 |
      | findings[0].at[1] | not a sha             |
      | findings[0].at[0] | is outside the change |
      | findings[0].at[3] | is outside the change |
    And stderr does not contain "findings[0].at[2]"
    And "aoni next" still reports the state "AgentReview"

  @sha:dc0f0654b840
  Scenario: A review with no findings is recorded whatever the limit of the texts of a finding
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.review.findings.max-comment-length = 0
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:b03e2c3167ae
  Scenario Outline: A limit of the texts of a finding that is not valid is the failure of aoni
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a nit finding
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview" once the settings file is removed

    Examples:
      | line                                                     |
      | state-machine.review.findings.max-comment-length = 0     |
      | state-machine.review.findings.max-comment-length = -1    |
      | state-machine.review.findings.max-comment-length = "500" |
      | state-machine.review.findings.max-comment-length = 1.5   |
      | state-machine.review.findings = 3                        |
      | [state-machine.review.findings                           |

  @sha:53a79bbaebef
  Scenario Outline: A review of a change with no commits with only a finding to settle keeps the change in AgentReview
    Given a git repository with "README.md" committed on the branch "master"
    And the branch "add-greeting" created from "master"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

    Examples:
      | severity |
      | task     |
      | imo      |
      | nit      |

  @sha:ef417d9f7618
  Scenario: aoni next lists the findings of the review with their ids
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a task finding, an imo finding and a nit finding
    Then the exit code is 0
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists the task finding with id 1 unsettled
    And "aoni next" lists the imo finding with id 2 unsettled
    And "aoni next" lists the nit finding with id 3 unsettled

  @sha:303c510ff033
  Scenario Outline: Settling the only finding moves the change to HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a <severity> finding
    When the agent runs "aoni review --resolve 1 <resolution>"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

    Examples:
      | severity | resolution |
      | task     | accepted   |
      | task     | declined   |
      | imo      | accepted   |
      | imo      | declined   |
      | nit      | accepted   |
      | nit      | declined   |

  @sha:a57f02508164
  Scenario Outline: Settling one of two findings keeps the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    When the agent runs "aoni review --resolve 1 <resolution>"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists the imo finding with id 1 settled as <resolution>
    And "aoni next" lists the nit finding with id 2 unsettled

    Examples:
      | resolution |
      | accepted   |
      | declined   |

  @sha:80f1b552ec5e
  Scenario: Settling the last finding moves the change to HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni review --resolve 2 declined"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:ffe2c702fdb3
  Scenario: Settling a settled finding again records the new settlement
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni review --resolve 1 declined"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists the imo finding with id 1 settled as declined
    And "aoni next" lists the nit finding with id 2 unsettled

  @sha:e930460cf477
  Scenario Outline: Settling an id that names no finding leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    When the agent runs "aoni review --resolve <id> <resolution>"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"
    And "aoni next" lists the imo finding with id 1 unsettled
    And "aoni next" lists the nit finding with id 2 unsettled

    Examples:
      | id | resolution |
      | 3  | accepted   |
      | 0  | accepted   |

  @sha:424365893485
  Scenario Outline: Settling with malformed arguments leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    When the agent runs "aoni review --resolve <arguments>"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"
    And "aoni next" lists the imo finding with id 1 unsettled
    And "aoni next" lists the nit finding with id 2 unsettled

    Examples:
      | arguments         |
      | one accepted      |
      | -1 accepted       |
      | 1 rejected        |
      | 1                 |
      | accepted          |
      | 1 accepted extra  |
      |                   |

  @sha:b0f23f0dd7fe
  Scenario: Settling a must finding leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "must"
    And "aoni next" still reports the state "Editing"

  @sha:fc3e1efba6af
  Scenario: Settling a finding in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:cb964d77cc27
  Scenario: Settling a finding in Editing leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:9a66118a6d54
  Scenario: Settling a finding sent back with a must finding leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --resolve 2 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:5c7029385615
  Scenario: Settling a finding in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:4fbc35fc8326
  Scenario: Settling a finding again in HumanReview leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni review --resolve 1 declined"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"

  @sha:e9c80edd1729
  Scenario: A dispute of a must finding is recorded and keeps the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"
    And "aoni next" lists the must finding with id 1 disputed because "greet parses the name into a greeting"
    And "aoni next" lists the nit finding with id 2 unsettled

  @sha:f379f2da79e9
  Scenario: A disputed must finding goes to the next review once the work is declared done
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists the must finding with id 1 disputed because "greet parses the name into a greeting"

  @sha:c9289bbba0ea
  Scenario Outline: Disputing an id that names no must finding leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --dispute <id>" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"
    And "aoni next" lists the must finding with id 1 unsettled
    And "aoni next" lists the nit finding with id 2 unsettled

    Examples:
      | id |
      | 2  |
      | 3  |
      | 0  |

  @sha:2ed505fe1b2d
  Scenario Outline: Disputing with malformed arguments leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --dispute <arguments>" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"
    And "aoni next" lists the must finding with id 1 unsettled

    Examples:
      | arguments |
      | one       |
      | -1        |
      | 1.5       |
      | 1 2       |

  @sha:c758ba3ad5b2
  Scenario: Disputing without an id leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --dispute" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"
    And "aoni next" lists the must finding with id 1 unsettled

  @sha:e6ed65316fed
  Scenario Outline: Disputing with input that is not a reason leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --dispute 1" with the input <input>
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"
    And "aoni next" lists the must finding with id 1 unsettled

    Examples:
      | input                                                                  |
      | {}                                                                     |
      | {"reason": ""}                                                         |
      | {"reason": " 　 "}                                                      |
      | {"reason": 1}                                                          |
      | {"reason": "greet parses the name into a greeting", "fix": "Keep greet"} |
      | ["greet parses the name into a greeting"]                              |
      | reason: greet parses the name into a greeting                          |

  @sha:3b95b5951bcf
  Scenario: Disputing with no input leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --dispute 1" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"
    And "aoni next" lists the must finding with id 1 unsettled

  @sha:3102cfa46fe5
  Scenario Outline: A dispute with a reason within the limit of the settings of shampoo is recorded
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And a settings file committed on the branch with the line <line>
    When the agent runs "aoni review --dispute 1" with a reason of "<character>" repeated <count> times
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"
    And "aoni next" lists the must finding with id 1 disputed because of "<character>" repeated <count> times

    Examples:
      | line                                                  | character | count |
      | state-machine.review.findings.max-comment-length = 10 | a         | 10    |
      | state-machine.review.findings.max-comment-length = 10 | あ        | 10    |
      | [orchestrator]                                        | a         | 500   |

  @sha:c3b485d9fd4e
  Scenario Outline: Disputing with a reason over the limit of the settings of shampoo leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And a settings file committed on the branch with the line <line>
    When the agent runs "aoni review --dispute 1" with a reason of "<character>" repeated <count> times
    Then the exit code is 1
    And stdout is empty
    And stderr contains "reason"
    And "aoni next" still reports the state "Editing"
    And "aoni next" lists the must finding with id 1 unsettled

    Examples:
      | line                                                  | character | count |
      | state-machine.review.findings.max-comment-length = 10 | a         | 11    |
      | state-machine.review.findings.max-comment-length = 10 | あ        | 11    |
      | [orchestrator]                                        | a         | 501   |

  @sha:bd60bb07d1ca
  Scenario Outline: A limit of the reason of a dispute that is not valid is the failure of aoni
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And a settings file committed on the branch with the line <line>
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing" once the settings file is removed
    And "aoni next" lists the must finding with id 1 unsettled

    Examples:
      | line                                                     |
      | state-machine.review.findings.max-comment-length = 0     |
      | state-machine.review.findings.max-comment-length = "500" |
      | state-machine.review.findings.max-comment-length = 1.5   |
      | state-machine.review.findings = 3                        |

  @sha:556530774008
  Scenario: Disputing a disputed must finding again keeps the first dispute
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet is a deep module"}
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"
    And "aoni next" lists the must finding with id 1 disputed because "greet parses the name into a greeting"

  @sha:6cf0f2d95d64
  Scenario Outline: A must finding kept after a dispute cannot be disputed again
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the finding 1 has been kept by <reviews> after its dispute
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet is a deep module"}
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"
    And "aoni next" lists the must finding with id 1 kept

    Examples:
      | reviews   |
      | 1 review  |
      | 2 reviews |

  @sha:4f84cc9431b5
  Scenario: A must finding left unfixed with no dispute can be disputed
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the work of the change has been declared done
    And the review has found a must finding
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:135121ab729a
  Scenario: Disputing in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:c2269404bf6d
  Scenario: Disputing in Editing before any review leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:ab0eb7af421d
  Scenario: Disputing in AgentReview leaves the must finding undisputed
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And the work of the change has been declared done
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"
    And "aoni next" lists the must finding with id 1 unsettled

  @sha:ab12e9f9322f
  Scenario: Disputing in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And a question has been asked
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:40378ba477a5
  Scenario: Disputing in Stuck leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the must findings of the reviews have not converged
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Stuck"

  @sha:0ba3459d063a
  Scenario: Disputing in HumanReview leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni review --dispute 1" with the input {"reason": "greet parses the name into a greeting"}
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"

  @sha:360c50c81e3f
  Scenario: A must finding kept after a dispute sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding that repeats the finding 1
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:83946ef53e21
  Scenario: A dispute the next review withdraws lets the change leave AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:a915dd99d9d6
  Scenario: A review after a dispute counts toward the budget of reviews
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.review.max-failed-attempts = 0
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding that repeats the finding 1
    Then the exit code is 0
    And stdout is empty
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:414a0ca483e8
  Scenario: A new review with findings supersedes the findings of the latest review and their settlements
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni review" with a task finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists only the task finding with id 1 unsettled

  @sha:f3fe3b9a8930
  Scenario: A new review with no findings moves the change past the unsettled findings of the latest review to HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:dccdd067da11
  Scenario: A review with no findings of a change only to the files of a never rule moves it to PR
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:ced94471a5c9
  Scenario: A review that approves a change under a never rule keeps the approved tree under a ref of aoni's own
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And the ref "approvals/0" of the change points at a commit whose tree is the tree of the commit "Change go.sum"

  @sha:593697eb265d
  Scenario: Settling the last finding of a change only to the files of a never rule moves it to PR
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:17011c7b6220
  Scenario: A review with no findings of a change to a file no rule concerns moves it to HumanReview
    Given a git repository with "go.sum" and "greeting.go" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And "greeting.go" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:2208f28f3bc3
  Scenario Outline: A review with no findings of a change to the rules or CI moves it to HumanReview under a never rule
    Given a git repository with "<path>" committed on the branch "master"
    And a rule "configuration" with human review "never" on "<path>" committed on the branch "master"
    And the branch "change-configuration" created from "master"
    And "<path>" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

    Examples:
      | path                       |
      | .shampoo/policies/style.md |
      | .github/workflows/ci.yml   |

  @sha:430dece688bb
  Scenario: A review with no findings of a change to a file of a never rule and an always rule moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And a rule "lock-files" with human review "always" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:d641920be55d
  Scenario: A review with no findings of a change to a file of an always rule named before a never rule moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "all-lock-files" with human review "always" on "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:fb412e28dc50
  Scenario Outline: A review with no findings of a change under a never rule with a fixup commit stays in AgentReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch as "<subject>"
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr names the commit "<subject>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | subject               |
      | fixup! Change go.sum  |
      | squash! Change go.sum |

  @sha:5de833fa8a8d
  Scenario: Settling the last finding of a change under a never rule with a fixup commit leaves it unsettled
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch as "fixup! Change go.sum"
    And the work of the change has been declared done
    And the review has found a nit finding
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr names the commit "fixup! Change go.sum"
    And "aoni next" still reports the state "AgentReview"
    And "aoni next" lists the nit finding with id 1 unsettled

  @sha:143db34f96e8
  Scenario: A review with no findings of a change under a never rule with the word after the start of a subject moves it to PR
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch as "Update go.sum after fixup! commits"
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"

  @sha:68151d9ce1d2
  Scenario: A review with no findings of a change with a fixup commit moves it to HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And "farewell.txt" changed and committed on the branch as "fixup! Change greeting.txt"
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:3a0846a1f48c
  Scenario: A review with no findings of a change under a never rule whose check finds it applies moves it to PR
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:2c520b765e2e
  Scenario: A review with no findings of a change under a never rule whose check finds it does not apply moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that does not apply committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:f49ef3cfa8b9
  Scenario: Settling the last finding of a change under a never rule whose check finds it does not apply moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that does not apply committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:59c99beccbf2
  Scenario: A review with no findings of a change under an always rule whose check finds it applies moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-bump" with human review "always" on "go.sum" that applies committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:8469b5f49baf
  Scenario: A review with no findings of a change under an always rule whose check finds it does not apply moves it to PR
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-bump" with human review "always" on "go.sum" that does not apply committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:f7ab2a0f6b4a
  Scenario: Settling the last finding of a change under an always rule whose check finds it does not apply moves it to PR
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-bump" with human review "always" on "go.sum" that does not apply committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:6061fe79514f
  Scenario Outline: A review with no findings of a change under a never rule whose check misbehaves after the work was declared done moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" whose check exits 0 on its first run and <code> after committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

    Examples:
      | code |
      | 2    |
      | 127  |

  @sha:9cac0ca7c03e
  Scenario Outline: A review with no findings of a change under an always rule whose check misbehaves after the work was declared done moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-bump" with human review "always" on "go.sum" whose check exits 0 on its first run and <code> after committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

    Examples:
      | code |
      | 2    |
      | 127  |

  @sha:8f63a0383d02
  Scenario Outline: A review with no findings of a change only to the files of a rule lowered by the skip moves it to PR
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "<human_review>" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

    Examples:
      | human_review |
      | agreed       |
      | never        |

  @sha:403dca0b831c
  Scenario: Settling the last finding of a change only to the files of an agreed rule with human review skipped moves it to PR
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "agreed" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:7540889f3c05
  Scenario: A review with no findings of a change only to the files of an agreed rule with human review not skipped moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "agreed" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review false
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:2e2825302540
  Scenario: A review with no findings of a change only to the files of an agreed rule with no skip agreed moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "agreed" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:4eb14f12d51e
  Scenario: A review with no findings of a change only to the files of an always rule with human review skipped moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "lock-files" with human review "always" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:970346537d03
  Scenario: A review with no findings of a change to a file of an agreed rule and an always rule with human review skipped moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "agreed" on "go.sum" committed on the branch "master"
    And a rule "lock-files" with human review "always" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:ea09feec0b4b
  Scenario: A review with no findings of a change to a file no rule concerns with human review skipped moves it to HumanReview
    Given a git repository with "go.sum" and "greeting.go" committed on the branch "master"
    And a rule "dependency-updates" with human review "agreed" on "go.sum" committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "go.sum" changed in the working tree
    And "greeting.go" changed in the working tree
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:15a389044067
  Scenario Outline: A review with no findings of a change to the rules or CI under an agreed rule with human review skipped moves it to HumanReview
    Given a git repository with "<path>" committed on the branch "master"
    And a rule "configuration" with human review "agreed" on "<path>" committed on the branch "master"
    And the branch "change-configuration" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "<path>" changed in the working tree
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

    Examples:
      | path                       |
      | .shampoo/policies/style.md |
      | .github/workflows/ci.yml   |

  @sha:d97b178157e5
  Scenario: A review with no findings of a change under an agreed rule whose check finds it applies with human review skipped moves it to PR
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "agreed" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:ea34bcaf5f96
  Scenario: A review with no findings of a change under an agreed rule whose check finds it does not apply with human review skipped moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "agreed" on "go.sum" that does not apply committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed with skip_human_review true
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:e406d7bcbfc9
  Scenario: Reviewing in Stuck leaves the change in Stuck
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr contains "Stuck"
    And "aoni next" still reports the state "Stuck"

  @sha:a5218219649e
  Scenario: A charged review beyond the budget of reviews moves the change to Stuck
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.review.max-failed-attempts = 0
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the reviews have found a must finding in 1 round
    When the agent runs "aoni review" with a must finding
    Then the exit code is 0
    And stdout is empty
    And stderr contains "Stuck"
    And "aoni next" reports the state "Stuck"

  @sha:700dc40e64b3
  Scenario: A review with fewer must findings than the review before is not charged
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.review.max-failed-attempts = 0
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found two must findings
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:cd43dc666070
  Scenario Outline: The budget of reviews is read from the settings of shampoo
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the reviews have found a must finding in <rounds> rounds
    When the agent runs "aoni review" with a must finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "<state>"

    Examples:
      | line                                              | rounds | state   |
      | [orchestrator]                                    | 2      | Editing |
      | [orchestrator]                                    | 3      | Stuck   |
      | [state-machine.review]                            | 3      | Stuck   |
      | state-machine.review.max-reviews = 2              | 1      | Editing |
      | state-machine.review.max-reviews = 1              | 1      | Stuck   |
      | state-machine = { review = { max-reviews = 1 } }  | 1      | Stuck   |

  @sha:0d7aa1fc626a
  Scenario Outline: A budget of reviews that is not valid is the failure of aoni
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview" once the settings file is removed

    Examples:
      | line                                             |
      | state-machine.review.max-failed-attempts = -1    |
      | state-machine.review.max-failed-attempts = "2"   |
      | state-machine.review.max-reviews = 0             |
      | state-machine.review.max-reviews = 1.5           |
      | state-machine.review.max-failed-attempts = 1.5   |
      | state-machine.review = 3                         |

  @sha:5a143f74bab9
  Scenario: A settings file that is not TOML is aoni's own failure when a review has a must finding
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.review
      max-reviews = 1
      """
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview" once the settings file is removed

  @sha:1386aa5aeb80
  Scenario: A must finding after the direction of the human starts the count of reviews again
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the must findings of the reviews have not converged
    And the direction of the human has been recorded
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"
