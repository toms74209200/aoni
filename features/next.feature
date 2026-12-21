Feature: Telling the agent the state of the change
  aoni next reads the ledger and git, and tells the agent which state the
  change on the current branch is in. In PR it also reads the pull request
  of the branch with
  "gh pr list --head <branch> --state all --json number,state,isCrossRepository,headRepositoryOwner,headRepository,createdAt,commits,baseRefName,files,mergeable,reviewRequests,author".
  The repository the branch is pushed to is the one git names: the push
  remote of the branch, as
  "git for-each-ref --format=%(push:remotename) refs/heads/<branch>"
  gives it, and the push URL of that remote, as
  "git remote get-url --push <remote>" gives it. Its owner and name are
  the last two parts of the path of that URL, in any form git takes, the
  scp form "git@github.com:<owner>/<name>.git" among them, once a
  trailing "/" and then ".git" are removed. The host is not read, since
  gh may talk to a GitHub other than github.com. A URL with no host, as a
  local path or a "file://" URL is, names no repository of GitHub, and git
  then counts as naming no push remote. So does the remote ".", which git
  names for a branch that tracks a local branch: it has no URL, and the
  branch goes to no repository of GitHub. A URL with a host whose path
  gives no owner or no name, as "git@github.com:aoni.git",
  "https://github.com//aoni.git" or "https://github.com/agent//" does,
  is the workspace's fault, not aoni's: aoni next exits 1, with nothing on
  stdout and the URL on stderr. A pull request counts only when it
  is from that repository (the "login" of headRepositoryOwner and the
  "name" of headRepository, compared without case, as GitHub ignores
  case), be it a fork or upstream itself, or, while git names no push
  remote, when it is not from a fork (isCrossRepository is false); and
  only when its createdAt is no earlier than the creation of the branch,
  which aoni reads from the reflog. One whose head repository has been
  deleted (headRepository is null) is from no repository: it counts only
  while git names no push remote and it is not from a fork. One of the
  same name from another fork, from upstream itself while the branch is
  pushed to a fork, or from an earlier change whose name the branch
  reuses, is another change's. A force push or an autosquash after the
  pull request is opened changes neither. As "gh pr view <branch>" does,
  an open pull request counts before the others.

  In PR, aoni next also tells the agent what to do, as shampoo next does.
  The branch head is pushed when it is among the commits of the pull
  request that counts. While it is not, or no pull request counts, the
  "action" is "open-pr": the agent pushes the branch and opens the pull
  request if there is none. Once it is pushed, while a commit of the pull
  request that counts comes after the branch head, as one pushed from
  elsewhere does, the change goes back to Editing with the "action"
  "continue" before the checks are read, whatever they are: running,
  failed, passed, or none expected. The agent takes that commit in before
  anything is merged.

  Once it is pushed, aoni reads the checks of the pull request as shampoo
  does, with
  "gh run list --branch <branch> --limit 200 --json workflowName,headSha,status,conclusion,url,createdAt".
  The workflows expected are those of .github/workflows/*.yml and
  .github/workflows/*.yaml that run on pull_request and whose filters
  under pull_request match the pull request; a workflow without a name is
  named by its path, and a file that is not YAML is aoni's own failure.
  A workflow runs on pull_request when its "on" is pull_request, is a list
  that names pull_request, or is a mapping with the key pull_request. Only
  the mapping gives filters.
  The filters are read as shampoo reads them: each filter given under
  pull_request must match. "branches" matches when the base branch of the
  pull request (baseRefName) is taken in by its patterns, and
  "branches-ignore" when it is not. "paths" matches when a path of the
  files of the pull request is taken in by its patterns; while "paths" is
  not given, "paths-ignore" matches when a path of the files is not. A
  name is taken in by patterns when the last of them that matches it is
  not led by "!". In a pattern, "*" stands for any characters but "/",
  "**" for any characters, "?", "+" and "[...]" are as in a regular
  expression, and any other character stands for itself. A filter that is
  not a list, a pattern that is empty or "!" alone, or a pattern that is
  not a regular expression is aoni's own failure, as a file that is not
  YAML is.

  For each expected workflow, the run that counts is the latest run of
  that name on a commit of the pull request, a run whose conclusion is
  action_required aside. When the run that counts of any expected
  workflow is completed with a conclusion other than success, neutral or
  skipped, the checks fail and the change goes back to Editing: the
  "action" is "fix-pr", and the "failures" give the "workflow" and the
  "url" of each such run, in the order of the workflow files, the .yml
  files by name and then the .yaml files by name. Otherwise, while an
  expected workflow has no run that counts or its run is not completed,
  the "action" is "wait".

  The wait is measured as shampoo measures it, from the "committedDate"
  of the last of the "commits" of the pull request that counts. The
  limit is "max-wait-minutes" under [orchestrator] of
  .shampoo/settings.toml, 60 while the file or the key is absent. Once
  the wait has lasted that long, the checks have waited too long, as
  shampoo's Stalled, and aoni next reports its own failure, as shampoo
  next does, with
  "<branch> has waited for its checks since <date>, longer than [orchestrator] max-wait-minutes (<minutes>)"
  where <date> is that "committedDate", and the change stays in PR. Failed
  checks count before the wait, and checks that have all passed do not
  wait. A "max-wait-minutes" that is negative or not an integer is aoni's
  own failure, as a file that is not TOML is.

  Once it is pushed, aoni also reads whether the pull request that counts
  conflicts with its base, from its "mergeable": MERGEABLE, CONFLICTING
  or UNKNOWN. It does not read "mergeStateStatus", which folds the
  checks, the reviews and the protection of the base into one value
  (BLOCKED, UNSTABLE, BEHIND and others), while aoni reads the checks from
  the runs as shampoo does. shampoo reads neither and fails
  "gh pr merge", so aoni has no shape of shampoo's to keep here, and
  follows docs/design.md §4.3: "PR --> Editing: CI fails / conflicts".
  While it is CONFLICTING, the change goes back to Editing as for failed
  checks, whatever the checks are: the "action" is "fix-pr", the
  "failures" give the failed runs as above, [] when none failed, and the
  "conflict" gives {"base": <baseRefName>}. It is the same "fix-pr", as
  #119 keeps the actions of shampoo (open-pr, wait, fix-pr, merged) and
  the agent fixes the pull request on its branch in both cases. The
  conflict counts before checks that run, have no run or have passed: no
  workflow on pull_request runs for a pull request that conflicts, and
  aoni does not merge it. A branch head not pushed and a commit after the
  branch head count before the conflict, as they count before the checks.
  While it is UNKNOWN, as GitHub gives it until it has computed it, failed
  checks still send the change back to Editing, with no "conflict";
  otherwise the "action" is "wait", as for checks still running, and the
  wait is measured and limited as theirs is.

  The agent resolves a conflict by taking the base into the branch, which
  changes the tree of the branch head: the approval is void, as after any
  commit that changes the tree, and the change stays in Editing until the
  work is declared done again and goes through AgentReview.

  Once it is pushed, aoni also reads the reviewers of the pull request
  that counts (docs/design.md invariant 6). Who is requested, and when,
  is GitHub's (CODEOWNERS, automatic assignment), not aoni's. aoni reads
  the requests from its "reviewRequests", and its reviews, oldest first,
  with "gh api --paginate repos/{owner}/{repo}/pulls/<number>/reviews",
  where gh fills in {owner} and {repo} with the repository it lists the
  pull request from. A failing "gh api" is aoni's own failure, as a
  failing "gh run list" is. The "latestReviews" of gh give no commit of a
  review, and no field of gh's pull request tells a bot from a person.
  GitHub takes a request back once the reviewer reviews, so the reviewers
  are those of the "reviewRequests", a "User" by its "login" and a "Team"
  by its "slug", and the authors of the reviews, by the "login" of their
  "user", each named once. The author of the pull request, the "login" of
  its "author", is not a reviewer: GitHub does not let them approve their
  own pull request, and their reply in a review thread, or a comment
  review on their own pull request, is a COMMENTED review whose "user" is
  them. A review whose "user" has the "login" of the author does not
  count. A bot is not a reviewer, whether its review is requested or it
  left one: the reviewers are the people requested, and a bot such as
  Copilot, which a project may request on every pull request, only
  comments. gh lists no bot in "reviewRequests", and a review whose
  "user" has the "type" "Bot" does not count. aoni does not read
  "reviewDecision", which GitHub gives as the protection of the base
  asks, whoever is requested. As on GitHub, a reviewer's verdict is the
  latest of their reviews that does not only comment: a COMMENTED review,
  which even a reply in a review thread is, leaves the verdict as it was,
  and a reviewer who only commented has none. A review GitHub dismissed
  is DISMISSED, and it clears the verdict: its reviewer has none. A
  review counts only for the commit it was given on, its "commit_id"
  (invariant 3): a reviewer has approved the head when their verdict is
  APPROVED on the last of the "commits" of the pull request, which is the
  branch head. An approval of an earlier commit does not count.

  While a reviewer's verdict is CHANGES_REQUESTED on the head, the change
  goes back to Editing as for failed checks, and it counts as they do:
  after a branch head not pushed and a commit after the branch head, and
  before a wait. The "action" is "fix-pr", and beside the "failures" and
  the "conflict", the "reviews" give the "reviewer" and the "body" of each
  such verdict, in the order of the reviews, [] in a "fix-pr" for which
  none is. The agent reads the rest of a review on the pull request. A
  request for changes on an earlier commit does not send the change back
  again: its reviewer has yet to review the head.

  When every expected workflow has passed and the pull request is
  MERGEABLE, while a reviewer has not approved the head, the "action" is
  "wait", and the "reviewers" give the name of each such reviewer, those
  of the "reviewRequests" first and then those of the reviews, in the
  order gh gives them. Only this wait gives the "reviewers". It is not
  a human stop (invariant 5): aoni waits for the reviewers as it waits for
  CI. "max-wait-minutes" does not limit it, as it limits the checks: a
  human reviews in hours, and aoni's own failure would stop the agent
  until a human steps in. A pull request with no reviewer waits for CI
  alone.

  When every expected workflow has passed, as it has when none is
  expected, the pull request is MERGEABLE, and every reviewer has
  approved the head, as every one has when there is none, aoni merges the
  pull request that counts as shampoo does, with
  "gh pr merge <number> --<merge>". <number> is its "number", and <merge>
  is "merge", "squash" or "rebase" as "merge" under [orchestrator] of
  .shampoo/settings.toml gives it, "merge" while the file or the key is
  absent. aoni reads "merge" and "max-wait-minutes" from the file and
  ignores its other keys.
  A file that is not TOML, a "merge" that is none of the three, and a
  failing "gh pr merge", which GitHub may still refuse for another reason
  than a conflict, are aoni's own failure. Once merged, the change is
  Merged and the "action" is "merged". aoni merges only the approved tree,
  which is the tree of the branch head: while a commit of the pull request
  comes after the branch head, aoni does not merge, as the change has gone
  back to Editing before the checks are read.

  aoni passes no body of its own: it runs "gh pr merge <number> --<merge>"
  with no "--body" for every method and every approval, so GitHub writes
  the body it writes for any pull request. Whether a change skipped
  HumanReview is telemetry, not history (#667): a commit reads as if the
  change had been made that way from the start, as aoni's part is the
  state machine and its telemetry, not the history of the repository.
  How the change was approved is recorded with its measures once it is
  Merged (measure.feature), and the approval in the ledger and the
  "summary" in the body of the pull request (summary.feature, #414) still
  name the rules that let it skip HumanReview. This takes back the trailer
  "Aoni-Human-Review: skipped (<rules>)" that aoni gave the merge commit
  and the squashed commit of such a change (#602, #621).

  aoni reads .shampoo/settings.toml from the working tree, as shampoo
  does, not from the branch head: a change to the file that is not
  committed counts, and a file deleted from the working tree is absent.
  As shampoo decodes the file, [orchestrator] is a table, as a header or
  inline, "merge" is a string and "max-wait-minutes" is an integer. Any
  other type is aoni's own failure, a float such as 60.5 or 60.0 among
  them.

  The change stays in Editing for each aoni next while a commit of the
  pull request comes after the branch head. Once the branch takes that
  commit in, the approval holds as any approval does. The change is in PR
  again when the tree of the branch head is the approved one, and it stays
  in Editing, its approval void, when it is not.

  With --wait, aoni next keeps checking while the "action" is "wait", so
  that the agent does not run aoni next again and again itself (#737).
  Each check is an aoni next as above: what it reads, decides and
  records, its exit code and its failures are those of aoni next. Once a
  check gives an "action" other than "wait", or no "action", aoni prints
  the JSON of that check on stdout, the one object aoni next prints, and
  exits as aoni next does. So a first check that does not wait ends at
  once, as aoni next without --wait does. A check that fails ends the wait
  with that failure, nothing on stdout: "max-wait-minutes" still limits
  the wait for the checks under --wait, as it bounds how long CI may take
  before the change needs more than waiting, while the wait for the
  reviewers stays unlimited. Without --wait, aoni next is as above.

  Between two checks aoni sleeps for an interval that grows by
  exponential backoff with jitter. The nominal interval of the n-th round
  is 30s doubled n - 1 times and capped at 10m: 30s, 1m, 2m, 4m, 8m, and
  10m from the sixth round on. The interval aoni sleeps is drawn at random
  between half the nominal one and the whole of it, so it never exceeds
  10m. Before each sleep aoni writes one line of plain text to stderr,
  naming what it waits for, which is the expected workflows that have not
  completed, the reviewers who have not approved the head, or GitHub to
  find whether the pull request conflicts, and the interval until the
  next check as Go writes a duration, such as "1m30s" or "2.5ms", with no
  other duration on the line. The scenarios fix no more of the line;
  stdout stays the one JSON object for the agent (docs/requirements.md).

  --timeout <duration> bounds the wait, the duration as Go reads it, such
  as "30m" or "1h30m", counted from the start of aoni next. When the next
  check would come after the timeout, aoni sleeps only until the timeout,
  checks once more, and prints the JSON of that check as above; while it
  still waits, that is the last "wait", with exit 0, so that the agent can
  run aoni next --wait again: running out of time is not a failure. With
  no --timeout, aoni waits with no limit. A duration Go does not read, a
  duration that is zero or negative, a --timeout with no value and a
  --timeout without --wait are usage errors, as a malformed argument of
  aoni review is: aoni exits 2 with nothing on stdout and the reason on
  stderr.

  The intervals are scaled by AONI_WAIT_SCALE in the environment, a
  positive number, 1 while it is unset, so that a scenario makes the
  rounds pass without sleeping for minutes, as it makes a commit old by
  dating it: aoni multiplies every interval by it, the bounds and the cap
  alike, sleeps for the product and names it on stderr. --timeout is not
  scaled. aoni next --wait reads AONI_WAIT_SCALE before its first check,
  and one that is not a positive number is aoni's own failure: aoni exits
  2 with nothing on stdout and AONI_WAIT_SCALE named on stderr. aoni next
  without --wait does not read it.

  In AgentReview, while no review of the round is recorded, aoni next
  tells the agent to have the change reviewed, as shampoo next does with
  its review action. The "action" is "review", and beside the "findings"
  aoni next gives the "branch"; the "policies", the ids of the policies
  marked for review; the "severities", those in use of must, task, imo
  and nit, in this order, each as {"severity", "fields"} with the fields
  aoni review asks of it; the "requirements", the table
  [state-machine.review.requirements] of .shampoo/settings.toml passed
  through unchanged, as shampoo passes it, and absent while the table is;
  the "change", {"from", "to"}, two trees for "git diff"; and the
  "prompt", which the agent gives unchanged to the reviewing agent it
  launches under the requirements. A round starts with each declaration
  of done. Once a review of the round is recorded and its findings await
  settlement, aoni next gives the "findings" alone, with no "action" and
  no "prompt". In Editing, while the latest review has a must finding,
  aoni next also gives its "findings", beside the "decisions" (below),
  with no "action", so that the agent knows which must findings to fix or
  dispute (review.feature).

  The change of the first round runs from the tree of the commit the
  branch was created from to the tree of the branch head, the tree an
  approval binds: what is not committed is not reviewed. aoni review
  records, with the findings, the tree of the branch head it reviewed,
  and the change of a later round runs from that tree of the latest
  review to the tree of the branch head: trees, not commits, as agents
  remake commits. A latest review recorded before aoni kept its tree
  leaves the change running from the commit the branch was created from.
  In a later round, "findings" lists the findings of the latest review,
  as aoni next lists them while they await settlement, each with its
  "resolution" once settled.

  The prompt follows the one of shampoo next. It names the branch, the
  policies marked for review and the files that hold them, the command
  "git diff <from> <to>" of the change, each severity with its fields and
  what it is for, and how to record all the findings at once with
  "aoni review". In a later round it also says that the change is the one
  since the latest review, asks whether the must findings of that review
  are fixed, carries its findings as "findings" lists them, and tells the
  reviewer to record a must finding left unfixed again with
  "repeats": <its id>. A must finding the agent disputed with
  aoni review --dispute (review.feature) is carried with its "dispute",
  the reason, as "findings" lists it, and the prompt tells the reviewer,
  as shampoo's does, to read the reason of each finding with a dispute
  and to keep the finding by recording it again with "repeats": <its id>,
  or to withdraw it by leaving it out. A must finding kept after a
  dispute (review.feature) is carried with "kept": true, as "findings"
  lists it and as shampoo's prompt carries it, so the reviewer knows its
  dispute was settled already.

  aoni differs from shampoo where it lacks what shampoo has. The prompt
  names the files of the policies, .shampoo/policies/<id>.toml, rather
  than "shampoo policies", as aoni runs no command of shampoo.

  The severities in use are the "severities" under [state-machine.review]
  of .shampoo/settings.toml, as in shampoo, all four while the file or
  the key is absent. aoni next gives those in use in the order above,
  whatever their order in the settings, as shampoo does, and the prompt
  names only them and their fields, so the reviewer is not asked for a
  finding aoni review refuses (review.feature). aoni reads them in
  AgentReview while it tells the agent to have the change reviewed, from
  the working tree, in any shape of TOML, beside other keys it ignores.
  "severities" that are not an array of some of must, task, imo and nit,
  each at most once and must among them, as shampoo refuses them, are
  aoni's own failure, as shampoo's is a workflow failure: aoni next exits
  2 with nothing on stdout and the reason on stderr.

  aoni reads the policies, .shampoo/policies/*.toml, in AgentReview alone,
  from the working tree and in the order of their names, as shampoo
  does. A policy is marked for review when its "review" is true; one
  whose "review" is false or absent is not. aoni accepts every shape
  shampoo accepts there: it acts on "review", and accepts and ignores
  "text" and "example". A policy file that is not TOML, a "review" that is
  not a boolean, and a [state-machine.review.requirements] that is not a
  table are aoni's own failure.

  In Editing, aoni next also gives the "decisions": what aoni agree
  recorded in Scoping and what the human answered in Asking, the
  decisions the agent works from (docs/design.md 4.4, invariants 1 and 2).
  The form of HumanReview and the "summary" show them to the human
  (docs/design.md 4.5, summary.feature), but no command gave them to the
  agent, which after a compaction or in a new session could not learn
  what was agreed. aoni next is the agent's one entry point, as shampoo
  next is, so they come with it rather than from a command of their own.
  They come beside whatever else Editing gives: the "findings" of a must
  finding, and the "action" "continue" or "fix-pr" with its "failures"
  and "conflict".

  The "decisions" are the decisions aoni agree recorded last, which take
  the place of those agreed before (agree.feature), in the shape the
  ledger keeps them: "scope", "done_when", "approach", "commit_plan",
  "why" and "why_not" when the ledger holds them, and "skip_human_review",
  true or false, false when the ledger holds none, as aoni agree reads its
  absence. An agreement without "why" or "why_not", as those recorded
  before aoni took them, gives no key for it: the absence is in the shape
  the ledger keeps, and an empty string would read as an agreed "why"
  with nothing in it, which aoni agree rejects. Beside them, "answers",
  named as the ledger names them, lists every question of the change the
  human has answered, in the order they were asked, each with the "decision",
  "alternatives" and "tradeoffs" of the question and the "answer" of the
  human, the keys the ledger keeps them under; it is [] while none has
  been answered, as "failures" is [] while none failed. The agreed
  decisions and the "answers" are those the "summary" shows, read as it
  reads them. Its note "Scoping" has a
  line "skip_human_review" only when it is true, as a note has a line only
  for what it says, while JSON always gives the boolean, true or false.
  A list of one item per note, in the order of the notes, would leave the
  agent to tell the agreed decisions from an answer by their keys, and a
  field "answers" of its own beside "decisions" would split what the
  agent works from in two.

  Beside them, "directions", named as the ledger names them, lists every
  direction the human gave in Stuck (ask.feature), in the order the
  ledger keeps them, each in the shape aoni answer recorded it: the
  "answer", the human's own words, and the "choice" "rescope" for a
  direction that rescoped the change; it is [] while the change has not
  been in Stuck, as "answers" is. A direction is what the agent works from
  once a human sent the change back to Editing, and after a compaction or
  in a new session no command gave it to the agent, which would go on as
  if the human had not spoken. A rescope's direction stays listed beside
  the decisions agreed after it, as answers asked before a rescope stay
  listed: the ledger removes nothing on a rescope, and the human's words
  say why the scope changed. A direction to abandon is never listed,
  since aoni next gives no "decisions" in Abandoned. The "summary" still
  leaves the directions out (summary.feature): it shows the human the
  decisions of the design, while the agent needs every word it works
  from.

  aoni gives the "decisions" in Editing, where the agent works on the
  change, and in HumanReview, where it answers the threads grounded in
  them (below), and nowhere else. In Scoping none are recorded yet, and in
  Asking the agent waits for the human. In AgentReview the reviewer judges
  the change against the policies with the prompt aoni next gives; in PR
  the agent opens the pull request with the "summary", which holds the
  decisions already, or waits; in Stuck it hands the change to a human;
  and Merged and Abandoned have ended.

  In HumanReview the human reviews the change beside the findings of
  AgentReview, with how each was settled, and the decisions of Scoping and
  Asking (docs/design.md 4.5, invariant 2), in the form the project
  chooses, which the agent makes and opens (docs/design.md 4.6). The agent
  alone can show them there, whatever the form, and it answers the threads
  grounded in the decisions (thread.feature). So aoni next in HumanReview
  also gives, beside the "threads" and the "change" (thread.feature), the
  "decisions", in the shape given above for Editing, and the "findings":
  those of the review the round entered HumanReview from, the latest
  review, the findings the human sees beside the change. They are listed
  as "findings" lists them in AgentReview and Editing, each with its "id",
  the fields of its severity, and its "resolution", "accepted" or
  "declined": every finding of that review is settled, or the change would
  not have left AgentReview. That review has no must finding, so none has
  a "dispute" or "kept". "findings" is [] when that review found none, as
  "answers" is [] while no question has been answered. The names are those
  the ledger keeps and "findings" already uses; a name of its own, or a
  shape such as "AgentReview nit, accepted", would give the agent the same
  findings in two shapes. aoni gives both whatever the form: what aoni
  next gives depends on the ledger, not on how the human looks at it.

  In HumanReview aoni next also tells the agent to show the change to the
  human and guide the human through it, as it tells the agent to have the
  change reviewed in AgentReview. While no thread of the round has been
  opened, the "action" is "human-review", named as the state and the table
  of its settings (below) are, and beside it aoni next gives the "prompt",
  as with "review". So it is in every round: when the change comes back to
  HumanReview from a new review after a fix the human asked for, a new
  round starts with no thread (thread.feature), and the human is guided
  through the change again. The agent follows this prompt itself: it makes
  and opens the form the prompt asks for, as aoni does not know the form
  (docs/design.md 4.6), and guides the human through it. Once a thread of
  the round has been opened, the human has spoken in the form, and aoni
  next gives no "action" and no "prompt", as in AgentReview once a review
  of the round is recorded: the agent answers the "threads"
  (thread.feature).

  The prompt refers to what aoni next gives beside it rather than
  restating it. It names the "change", with the command
  "git diff <from> <to>" of the range to show; the "decisions", whose
  "why" and "why_not" say why the change is made so and not otherwise;
  and the "findings", each with how it was settled. The agent reads them
  from the same JSON, and the prompt carrying them as well would give the
  agent the same data in two shapes. The prompt of "review" restates the
  findings because the agent hands it unchanged to a reviewing agent that
  does not see the JSON. Whatever the form, the prompt also tells the
  agent to bring what the human says into the threads with "aoni answer"
  and to reply with "aoni review --reply", as the human's words reach the
  ledger only so.

  How the agent guides the human is the project's choice: "guide" under
  [state-machine.human-review] of .shampoo/settings.toml, beside
  [state-machine.review] of AgentReview, is a text the project writes.
  It takes the place of the default guide in the prompt; what the prompt
  says of the change, the decisions, the findings and the threads stays
  whatever the guide says. A guide that only added to the default could
  not leave out a part the project does not want, while a project that
  wants the default and more writes both. While the file, the table or
  the key is absent, the prompt carries the default guide, which reads:

    Give the human an overview of the change: what changed, why, and the order to read it in.
    Draw the structure or the flow the change touches.
    Point to where the change departs from the decisions and where it carries risk.
    Show the change in a form the human can comment on.

  aoni reads the guide in HumanReview while it gives the prompt, from the
  working tree, in any shape of TOML, beside other keys it ignores, as it
  reads the severities in AgentReview. A [state-machine.human-review]
  that is not a table, and a "guide" that is not a string or is empty or
  made only of white space, as Unicode counts it (thread.feature), are
  aoni's own failure: aoni next exits 2 with nothing on stdout and the
  reason on stderr.

  How the change is shown to the human is the project's choice as well,
  made once when aoni is set up (init.feature) rather than for every
  change: each [[state-machine.human-review.views]] of
  .shampoo/settings.toml is a view the agent shows the change in. A
  project often shows a change in several views at once, and which ones
  depends on the kind of change:

    [[state-machine.human-review.views]]
    show = "screenshot"
    in = "HTML"
    paths = ["web/**"]

    [[state-machine.human-review.views]]
    show = "diagram"
    when = "the change alters the flow of a process"

    [[state-machine.human-review.views]]
    show = "diff"
    in = "difit"

  "show" is what the view shows: "overview", "diagram", "screenshot" or
  "diff". "in", which a view may leave out, is where it is shown, a text
  aoni passes to the agent as written, without reading it. When a view
  applies is set by at most one of three keys, and a view with none of
  them always applies:
  - "paths", a list of patterns, applies when one of them covers a file
    the change changed, as the paths of a rule cover what changed
    (guard.feature), where a "*" does not cross "/"
  - "changed-lines", a whole number, applies when the change has at least
    that many changed lines
  - "when", a text, is a condition the agent judges from the change
  aoni judges "paths" and "changed-lines" over the whole change, from the
  tree of the commit the branch was created from to the "to" of the
  "change", in every round of HumanReview: the views follow the kind of
  the change, which does not shrink with the range a later round shows.
  Its changed lines are the lines added and deleted between those trees,
  as "git diff --numstat" counts them, the count the merged change records
  as its "changed-lines" (measure.feature).

  aoni resolves what it can, and the agent never reads the settings.
  After the guide, the prompt lists the views that apply, those with none
  of the three keys and those whose "paths" or "changed-lines" hold, under
  the line "Show the change to the human in each of these views:", each
  as a line "- <show>", or "- <show> in <in>" for a view with "in". Then
  it lists the views with "when", for the agent to judge, under the line
  "Judge from the change whether each of these views applies, and show
  the change in each that does:", each as a line "- <show>, when <when>",
  or "- <show> in <in>, when <when>". Both lists keep the order of the
  settings, and a list with no view is left out with its line. A view
  whose "paths" or "changed-lines" do not hold is not listed: aoni has
  judged it, and nothing is left for the agent to judge. The views follow
  the guide and leave it as it is: the guide says how the agent guides
  the human, the views what it shows, and a project sets either without
  the other.

  While the settings set no views, with the file, the table or the key
  "views" absent, the prompt carries the guide alone. aoni next only
  follows the settings: the views are chosen when aoni is set up
  (init.feature).

  aoni reads the views as it reads the guide: in HumanReview while it
  gives the prompt, from the working tree, in any shape of TOML. Settings
  aoni cannot read as this shape, such as a view with two of "paths",
  "changed-lines" and "when", a "show" other than the four, or a key a
  view does not name, are aoni's own failure, as the other tables of the
  settings are: aoni next exits 2 with nothing on stdout and the reason
  on stderr.

  In Stuck, the failed runs of aoni guard task or the reviews of the
  change have run over their budget, and aoni next tells the agent to stop
  and hand the change to a human, as shampoo next does once a task has run
  over its failed attempts: the "action" is "hand-to-human", beside the
  "branch". When the reviews ran over theirs, aoni next also gives the
  "policies": the policies of the must findings of the review that ran
  over the budget, each once, in the order of the findings, as shampoo
  names them to repair the harness. aoni gives no turn to repair the
  harness first, as shampoo does with "repair-harness": the state machine
  of aoni has no such state, and a budget run out is for a human to
  decide.

  A change that a human abandoned, in Stuck or in HumanReview, is in
  Abandoned, and aoni next gives no "action": the change has ended, and
  there is nothing left for the agent to do on it. aoni next reads no pull
  request for it.

  @sha:89ac1aed95bb
  Scenario: A branch with no recorded change is in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:721ac7b7ffdb
  Scenario: Outside a git repository the command reports its own failure
    Given a directory that is not a git repository
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:f3b6fd763bda
  Scenario: On the default branch there is no change to tell
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:a983b94208dc
  Scenario: On a detached HEAD there is no change to tell
    Given a git repository on a detached HEAD
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:936c2b9570f5
  Scenario: Without a remote every branch is a change branch
    Given a git repository with no remote whose only branch is "master"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:c2528315a425
  Scenario: The default branch comes from the remote, not from its name
    Given a clone of a repository whose default branch is "trunk"
    And the agent has switched to a new branch "master"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:95d8386344c8
  Scenario: A clone with no ref to the remote HEAD has no default branch
    Given a clone of a repository whose default branch is "trunk"
    And the clone has no ref to the remote HEAD
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:8f3476e14633
  Scenario: The default branch is read from a remote not named origin
    Given a clone of a repository whose default branch is "trunk", with the remote named "upstream"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:afeac21cd7e2
  Scenario: The default branch is read from a remote whose name holds a slash
    Given a clone of a repository whose default branch is "trunk", with the remote named "foo/bar"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:e8c933b2e5bb
  Scenario: When remote HEADs disagree, the default branch of origin holds no change
    Given a clone of a repository whose default branch is "trunk"
    And a remote "upstream" whose default branch is "main"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:a7b6506a412b
  Scenario: When remote HEADs disagree, the default branch of upstream holds no change
    Given a clone of a repository whose default branch is "trunk"
    And a remote "upstream" whose default branch is "main"
    And the agent has switched to the branch "main" of the remote "upstream"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:7dcf110398e7
  Scenario: A clone whose only remote is not origin and has no remote HEAD has no default branch
    Given a clone of a repository whose default branch is "trunk", with the remote named "upstream"
    And the clone has no ref to the remote HEAD
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:62feff79be12
  Scenario: A change whose scope has been agreed is in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"

  @sha:0e11879adfb2
  Scenario: A scope agreed on one branch leaves another branch in Scoping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the agent has switched to a new branch "add-farewell"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:4808aae5110c
  Scenario: A branch created again under the name of an agreed change is in Scoping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the branch "add-greeting" has been deleted and created again from the same commit a day later
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:2f6b552b87a7
  Scenario: A change stays in Editing after a commit on its branch
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the agent has committed on the branch
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"

  @sha:8b5034952068
  Scenario: A branch with its reflog disabled cannot be told from an earlier branch of its name
    Given a git repository with the reflog disabled on the branch "add-greeting"
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:4257181dfb86
  Scenario: A change whose branch creation has expired from the reflog cannot be told
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And every reflog entry has expired
    And the agent has committed on the branch
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:d01107277ab7
  Scenario: A branch created again from the same commit in the same second is the same change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the branch "add-greeting" has been deleted and created again from the same commit in the same second
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"

  @sha:e2ab9fc3df46
  Scenario: A change with a question open from Scoping is in Asking
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Asking"

  @sha:e64f66a5c357
  Scenario: A change with a question open from Editing is in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Asking"

  @sha:e2f8290c5bf1
  Scenario: A change whose question asked in Scoping has been answered is in Scoping
    Given a git repository on the branch "add-greeting"
    And a question has been asked
    And the question has been answered
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Scoping"

  @sha:47a627cf673f
  Scenario: A change whose question asked in Editing has been answered is in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    And the question has been answered
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"

  @sha:ad94a29bf6db
  Scenario: A change in Editing is given the decisions agreed in Scoping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "directions": []
      }
      """

  @sha:6de36c0c571a
  Scenario: A change in Editing is given the skip of human review agreed in Scoping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed with skip_human_review true
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": true,
        "answers": [],
        "directions": []
      }
      """

  @sha:5d3b48516b27
  Scenario: A change in Editing whose agreement was recorded before aoni agree took why and why not is given no key for them
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the ledger holds the last agreement without "why" and "why_not"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "skip_human_review": false,
        "answers": [],
        "directions": []
      }
      """

  @sha:3c20cb76c7b8
  Scenario: A change in Editing is given each question answered in Asking beside the decisions agreed in Scoping
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    And the question has been answered
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [
          {
            "decision": "Greet the user in English",
            "alternatives": "Greet the user in the language of the locale",
            "tradeoffs": "English needs no locale lookup; the locale fits users who do not read English",
            "answer": "Greet the user in English"
          }
        ],
        "directions": []
      }
      """

  @sha:738ab4afbc45
  Scenario: A change sent back from Stuck to Editing is given the direction of the human
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the direction "Leave the TODO to a later change" of the human has been recorded
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "directions": [{"answer": "Leave the TODO to a later change"}]
      }
      """

  @sha:f61facf5f3f9
  Scenario: A change sent back from Stuck to Editing twice is given both directions of the human in order
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the direction "Leave the TODO to a later change" of the human has been recorded
    And the checks of the change have failed beyond the budget
    And the direction "Remove the TODO from the greeting" of the human has been recorded
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "directions": [
          {"answer": "Leave the TODO to a later change"},
          {"answer": "Remove the TODO from the greeting"}
        ]
      }
      """

  @sha:35748c1fd0b1
  Scenario: A change rescoped in Stuck is given the direction to rescope beside the decisions agreed again
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the human's choice to rescope has been recorded
    And the scope of the change has been agreed
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [],
        "directions": [{"answer": "Greet the user in English", "choice": "rescope"}]
      }
      """

  @sha:583044b6dc72
  Scenario: A change rescoped in Stuck and agreed again before aoni agree took why and why not is given no earlier why
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the human's choice to rescope has been recorded
    And the scope of the change has been agreed
    And the ledger holds the last agreement without "why" and "why_not"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "skip_human_review": false,
        "answers": [],
        "directions": [{"answer": "Greet the user in English", "choice": "rescope"}]
      }
      """

  # The scenario below passes before aoni gives any "decisions": it guards
  # that they are given in Editing and HumanReview alone.
  @sha:8a12705adeca
  Scenario: A change in AgentReview is given no decisions
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "AgentReview"
    And stdout is JSON without "decisions"

  @sha:faa2fcffc0fc
  Scenario: A change whose checks have failed beyond the budget is in Stuck and handed to a human
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Stuck"
    And stdout is JSON whose "action" is "hand-to-human"
    And stdout is JSON whose "branch" is "add-greeting"

  @sha:f121c68115a7
  Scenario: A change whose must findings have not converged is in Stuck and handed to a human with their policies
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the must findings of the reviews have not converged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Stuck"
    And stdout is JSON whose "action" is "hand-to-human"
    And stdout is JSON whose "branch" is "add-greeting"
    And stdout is JSON whose "policies" is
      """
      ["functions"]
      """

  @sha:a84229d00464
  Scenario: An abandoned change is in Abandoned with no action
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the checks of the change have failed beyond the budget
    And the human's choice to abandon has been recorded
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Abandoned"
    And stdout is JSON without "action"

  @sha:a6e2c1ea771d
  Scenario: A change whose work has been declared done is in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "AgentReview"

  @sha:bc29ca640810
  Scenario: A change whose review found no findings is in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"

  @sha:ddb1648ab0d6
  Scenario: A change in HumanReview is given the decisions agreed in Scoping and answered in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    And the question has been answered
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And stdout is JSON whose "decisions" is
      """
      {
        "scope": "Greet the user by name",
        "done_when": ["aoni greets the user by the name given as its first argument"],
        "approach": "Read the name from the first argument and print the greeting",
        "commit_plan": [":sparkles: Add the greeting by name"],
        "why": "The name given as the first argument is the one the user chose to be greeted by",
        "why_not": "The login name needs no argument, but it is not always the name the user goes by",
        "skip_human_review": false,
        "answers": [
          {
            "decision": "Greet the user in English",
            "alternatives": "Greet the user in the language of the locale",
            "tradeoffs": "English needs no locale lookup; the locale fits users who do not read English",
            "answer": "Greet the user in English"
          }
        ],
        "directions": []
      }
      """

  @sha:0a0e4cc226b0
  Scenario: A change in HumanReview is given the findings of the latest review with how each was settled
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as declined
    And the finding 2 has been settled as accepted
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And "aoni next" lists the imo finding with id 1 settled as declined
    And "aoni next" lists the nit finding with id 2 settled as accepted

  @sha:8e2ab7ebba61
  Scenario: A change in HumanReview is given the findings of the latest review, not of an earlier one
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And stdout is JSON whose "findings" is
      """
      [{"id": 1, "severity": "nit", "fix": "Spell greeting in the help", "resolution": "accepted"}]
      """

  @sha:5501cebd4316
  Scenario: A change in HumanReview whose latest review found no findings is given no findings
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And stdout is JSON whose "findings" is []

  @sha:08948a4fa3ee
  Scenario: A change in HumanReview is told to guide the human through its change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains the command "git diff <from> <to>" of the "change"
    And the "prompt" on stdout contains "why_not"
    And the "prompt" on stdout contains "findings"
    And the "prompt" on stdout contains "aoni answer"
    And the "prompt" on stdout contains "aoni review --reply"

  @sha:ed8b7edbbf84
  Scenario: The prompt of HumanReview refers to the decisions and the findings without restating them
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout does not contain "Greet the user by name"
    And the "prompt" on stdout does not contain "Spell greeting in the help"

  @sha:224682975c00
  Scenario: The prompt of HumanReview carries the default guide when the project sets none
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "Give the human an overview of the change: what changed, why, and the order to read it in."
    And the "prompt" on stdout contains "Draw the structure or the flow the change touches."
    And the "prompt" on stdout contains "Point to where the change departs from the decisions and where it carries risk."
    And the "prompt" on stdout contains "Show the change in a form the human can comment on."

  @sha:22a7daee944e
  Scenario: The prompt of HumanReview carries the guide of the project in place of the default
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.human-review]
      guide = "Open the change in difit and walk the human through each file"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "Open the change in difit and walk the human through each file"
    And the "prompt" on stdout does not contain "Give the human an overview of the change: what changed, why, and the order to read it in."
    And the "prompt" on stdout does not contain "Draw the structure or the flow the change touches."
    And the "prompt" on stdout does not contain "Point to where the change departs from the decisions and where it carries risk."
    And the "prompt" on stdout does not contain "Show the change in a form the human can comment on."
    And the "prompt" on stdout contains the command "git diff <from> <to>" of the "change"
    And the "prompt" on stdout contains "aoni answer"

  @sha:b151f41e9ead
  Scenario: The guide of the project is read beside other keys of its table
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.review]
      severities = ["must", "nit"]

      [state-machine.human-review]
      tool = "difit"
      guide = "Open the change in difit and walk the human through each file"
      max-open = 3
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "Open the change in difit and walk the human through each file"
    And the "prompt" on stdout does not contain "Give the human an overview of the change: what changed, why, and the order to read it in."

  @sha:e2393e0483e8
  Scenario: The guide of the project is read from an inline table beside other keys
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      state-machine = { review = { severities = ["must", "nit"] }, human-review = { tool = "difit", guide = "Open the change in difit and walk the human through each file" } }
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "Open the change in difit and walk the human through each file"
    And the "prompt" on stdout does not contain "Give the human an overview of the change: what changed, why, and the order to read it in."

  @sha:fffa17877b8f
  Scenario: The guide of the project is read from a dotted key beside other keys
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      state-machine.review.severities = ["must", "nit"]
      state-machine.human-review.tool = "difit"
      state-machine.human-review.guide = "Open the change in difit and walk the human through each file"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "Open the change in difit and walk the human through each file"
    And the "prompt" on stdout does not contain "Give the human an overview of the change: what changed, why, and the order to read it in."

  @sha:ca609c73ab97
  Scenario: A change in HumanReview with a thread opened is not told to guide the human
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's comment on a line has been recorded
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "HumanReview"
    And stdout is JSON without "action"
    And stdout is JSON without "prompt"

  @sha:3a6533a1532c
  Scenario: A change back in HumanReview after a fix is told to guide the human again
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
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains the command "git diff <from> <to>" of the "change"
    And the "prompt" on stdout contains "aoni answer"

  @sha:83894fcb03a8
  Scenario Outline: A change in HumanReview whose HumanReview settings are not valid reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

    Examples:
      | line                                                          |
      | state-machine.human-review = "difit"                          |
      | state-machine.human-review.guide = ["difit"]                  |
      | state-machine.human-review.guide = ""                         |
      | state-machine.human-review.guide = " "                        |
      | state-machine.human-review.guide = "\t"                       |
      | state-machine.human-review.guide = "\\n"                      |
      | state-machine.human-review.guide = "\u00a0"                   |
      | state-machine.human-review.guide = "\u2003"                   |
      | state-machine.human-review.guide = "\u3000"                   |
      | state-machine.human-review.guide = " \t\\n\u00a0\u2003\u3000" |

  @sha:cabf8cc92d4a
  Scenario: The prompt of HumanReview lists the views of the project that always apply
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [[state-machine.human-review.views]]
      show = "overview"

      [[state-machine.human-review.views]]
      show = "diff"
      in = "difit"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "Give the human an overview of the change: what changed, why, and the order to read it in."
    And the "prompt" on stdout contains "Show the change to the human in each of these views:"
    And the "prompt" on stdout has "Show the change to the human in each of these views:" before "- overview"
    And the "prompt" on stdout has "- overview" before "- diff in difit"
    And the "prompt" on stdout does not contain "Judge from the change whether each of these views applies"

  @sha:fb0d06e8e610
  Scenario Outline: A view of the project whose paths cover a file the change changed is listed
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.human-review.views = [{ show = "screenshot", in = "HTML", paths = ["<pattern>"] }, { show = "diff", in = "difit" }]
    And the scope of the change has been agreed
    And "<file>" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "- screenshot in HTML"
    And the "prompt" on stdout contains "- diff in difit"

    Examples:
      | pattern | file                  |
      | web/**  | web/index.html        |
      | web/**  | web/pages/index.html  |
      | web/*   | web/index.html        |
      | **.html | web/pages/index.html  |

  @sha:4b914c38dffb
  Scenario Outline: A view of the project whose paths cover no file the change changed is not listed
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.human-review.views = [{ show = "screenshot", in = "HTML", paths = ["<pattern>"] }, { show = "diff", in = "difit" }]
    And the scope of the change has been agreed
    And "<file>" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout does not contain "- screenshot in HTML"
    And the "prompt" on stdout contains "- diff in difit"

    Examples:
      | pattern | file                  |
      | web/**  | greeting.txt          |
      | web/*   | web/pages/index.html  |
      | *.html  | web/index.html        |

  @sha:5a453c2f9b9a
  Scenario Outline: A view of the project is listed when the change has at least its changed lines
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.human-review.views = [{ show = "diagram", in = "HTML", changed-lines = 20 }, { show = "diff", in = "difit" }]
    And the scope of the change has been agreed
    And the change of the branch has come to <lines> changed lines
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "- diagram in HTML"
    And the "prompt" on stdout contains "- diff in difit"

    Examples:
      | lines |
      | 20    |
      | 21    |

  @sha:761218d24939
  Scenario Outline: A view of the project is not listed when the change has fewer than its changed lines
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.human-review.views = [{ show = "diagram", in = "HTML", changed-lines = 20 }, { show = "diff", in = "difit" }]
    And the scope of the change has been agreed
    And the change of the branch has come to <lines> changed lines
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout does not contain "- diagram in HTML"
    And the "prompt" on stdout contains "- diff in difit"

    Examples:
      | lines |
      | 5     |
      | 19    |

  @sha:456346cd4d75
  Scenario: The prompt of HumanReview lists a view of the project with its condition for the agent to judge
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [[state-machine.human-review.views]]
      show = "diagram"
      when = "the change alters the flow of a process"

      [[state-machine.human-review.views]]
      show = "screenshot"
      in = "HTML"
      when = "the change alters a page"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout has "Judge from the change whether each of these views applies, and show the change in each that does:" before "- diagram, when the change alters the flow of a process"
    And the "prompt" on stdout has "- diagram, when the change alters the flow of a process" before "- screenshot in HTML, when the change alters a page"
    And the "prompt" on stdout does not contain "Show the change to the human in each of these views:"

  @sha:d976422c02f5
  Scenario: The prompt of HumanReview carries the guide of the project and the views it sets
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.human-review]
      guide = "Open the change in difit and walk the human through each file"

      [[state-machine.human-review.views]]
      show = "screenshot"
      in = "HTML"
      paths = ["web/**"]

      [[state-machine.human-review.views]]
      show = "diagram"
      when = "the change alters the flow of a process"

      [[state-machine.human-review.views]]
      show = "diff"
      in = "difit"
      """
    And the scope of the change has been agreed
    And "web/index.html" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "Open the change in difit and walk the human through each file"
    And the "prompt" on stdout does not contain "Give the human an overview of the change: what changed, why, and the order to read it in."
    And the "prompt" on stdout has "Open the change in difit and walk the human through each file" before "Show the change to the human in each of these views:"
    And the "prompt" on stdout has "Show the change to the human in each of these views:" before "- screenshot in HTML"
    And the "prompt" on stdout has "- screenshot in HTML" before "- diff in difit"
    And the "prompt" on stdout has "- diff in difit" before "Judge from the change whether each of these views applies, and show the change in each that does:"
    And the "prompt" on stdout has "Judge from the change whether each of these views applies, and show the change in each that does:" before "- diagram, when the change alters the flow of a process"
    And the "prompt" on stdout contains the command "git diff <from> <to>" of the "change"
    And the "prompt" on stdout contains "aoni answer"

  @sha:4cb66ffd9f43
  Scenario: A later round of HumanReview lists the views that hold over the whole change
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.human-review.views = [{ show = "screenshot", in = "HTML", paths = ["web/**"] }, { show = "diagram", in = "HTML", changed-lines = 20 }]
    And the scope of the change has been agreed
    And "web/index.html" changed and committed on the branch
    And the change of the branch has come to 20 changed lines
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
    And stdout is JSON whose "action" is "human-review"
    And the "change" on stdout runs from the tree of the commit "Change lines.txt"
    And the "prompt" on stdout has "- screenshot in HTML" before "- diagram in HTML"

  @sha:9d89181ba078
  Scenario: A change in HumanReview whose views cannot be read as views reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine.human-review.views = [{ show = "diagram", paths = ["web/**"], when = "the change alters the flow of a process" }]
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:379c79c7b393
  Scenario: A change declared done in the old layout of the ledger is in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the ledger holds the declaration of done in the old layout
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "AgentReview"

  @sha:21c2fb450608
  Scenario: A change in AgentReview is told to review its change against the policies marked for review
    Given a git repository on the branch "add-greeting"
    And a policy "tests" for review
    And a policy "naming" not for review
    And a policy "layout"
    And a policy "functions" for review with an example
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "AgentReview"
    And stdout is JSON whose "action" is "review"
    And stdout is JSON whose "branch" is "add-greeting"
    And stdout is JSON whose "policies" is
      """
      ["functions", "tests"]
      """
    And stdout is JSON whose "findings" is
      """
      []
      """
    And stdout is JSON without "requirements"

  @sha:a3740fe35f84
  Scenario: A change in AgentReview is told the severities of findings and their fields
    Given a git repository on the branch "add-greeting"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "severities" is
      """
      [
        {"severity": "must", "fields": ["policy", "at", "evidence", "fix"]},
        {"severity": "task", "fields": ["title", "cases"]},
        {"severity": "imo", "fields": ["alternative", "tradeoff"]},
        {"severity": "nit", "fields": ["fix"]}
      ]
      """

  @sha:ac4814b17277
  Scenario: A change in AgentReview is told only the severities in use and their fields
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.review]
      severities = ["nit", "must"]
      """
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review"
    And stdout is JSON whose "severities" is
      """
      [
        {"severity": "must", "fields": ["policy", "at", "evidence", "fix"]},
        {"severity": "nit", "fields": ["fix"]}
      ]
      """

  @sha:1baf81f8499e
  Scenario: The prompt names only the severities in use and their fields
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line state-machine = { review = { severities = ["must", "nit"] } }
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And the "prompt" on stdout contains "policy, at, evidence, fix"
    And the "prompt" on stdout does not contain "title, cases"
    And the "prompt" on stdout does not contain "alternative, tradeoff"

  @sha:f5bce9a847c7
  Scenario: A change in AgentReview is told the requirements on the review
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.review.requirements]
      model = "claude-opus-5-5"
      reviewer = "a subagent that did not do the work"
      """
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review"
    And stdout is JSON whose "requirements" is
      """
      {"model": "claude-opus-5-5", "reviewer": "a subagent that did not do the work"}
      """

  @sha:598d79674459
  Scenario: The change of the first round runs from the commit the branch was created from to the branch head
    Given a git repository on the branch "add-greeting"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And "notes.txt" changed in the working tree
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And the "change" on stdout runs from the tree of the commit "Initial commit"
    And the "change" on stdout runs to the tree of the branch head

  @sha:706723c360fe
  Scenario: The prompt of the first round carries the review
    Given a git repository on the branch "add-greeting"
    And a policy "tests" for review
    And a policy "naming" not for review
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And the "prompt" on stdout contains "add-greeting"
    And the "prompt" on stdout contains "functions"
    And the "prompt" on stdout contains "tests"
    And the "prompt" on stdout does not contain "naming"
    And the "prompt" on stdout contains ".shampoo/policies/"
    And the "prompt" on stdout contains the command "git diff <from> <to>" of the "change"
    And the "prompt" on stdout contains "policy, at, evidence, fix"
    And the "prompt" on stdout contains "alternative, tradeoff"
    And the "prompt" on stdout contains "aoni review"
    And the "prompt" on stdout does not contain "repeats"

  @sha:7fc899767dfd
  Scenario: The change of a later round runs from the tree of the latest review
    Given a git repository on the branch "add-greeting"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "AgentReview"
    And stdout is JSON whose "action" is "review"
    And the "change" on stdout runs from the tree of the commit "Change greeting.txt"
    And the "change" on stdout runs to the tree of the branch head

  @sha:9b4c5294b513
  Scenario: The prompt of a later round carries the findings of the latest review
    Given a git repository on the branch "add-greeting"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "review"
    And "aoni next" lists the must finding with id 1 unsettled
    And "aoni next" lists the nit finding with id 2 unsettled
    And the "prompt" on stdout contains the command "git diff <from> <to>" of the "change"
    And the "prompt" on stdout contains "greet wraps fmt.Println and is called once"
    And the "prompt" on stdout contains "Spell greeting in the help"
    And the "prompt" on stdout contains "repeats"

  @sha:bbbc7ab4b913
  Scenario: The prompt of a later round carries the settlements of the latest review
    Given a git repository on the branch "add-greeting"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    And the change has been approved
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "AgentReview"
    And stdout is JSON whose "action" is "review"
    And "aoni next" lists the nit finding with id 1 settled as accepted
    And the "change" on stdout runs from the tree of the commit "Change greeting.txt"
    And the "prompt" on stdout contains "Spell greeting in the help"
    And the "prompt" on stdout contains "accepted"

  @sha:14b6a624be80
  Scenario: A change in AgentReview whose findings await settlement is not told to review
    Given a git repository on the branch "add-greeting"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a nit finding
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "AgentReview"
    And stdout is JSON without "action"
    And stdout is JSON without "prompt"

  @sha:f642f108f2c5
  Scenario: A change sent back to Editing by a must finding is given the findings of the review
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON without "action"
    And "aoni next" lists the must finding with id 1 unsettled
    And "aoni next" lists the nit finding with id 2 unsettled

  @sha:37663bbd6e56
  Scenario: The prompt of a later round carries the disputes of the latest review
    Given a git repository on the branch "add-greeting"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "AgentReview"
    And stdout is JSON whose "action" is "review"
    And "aoni next" lists the must finding with id 1 disputed because "greet parses the name into a greeting"
    And "aoni next" lists the nit finding with id 2 unsettled
    And the "prompt" on stdout contains "greet parses the name into a greeting"

  @sha:e541678b9cf0
  Scenario: The prompt of a later round carries the must findings kept after a dispute
    Given a git repository on the branch "add-greeting"
    And a policy "functions" for review
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found a must finding
    And the finding 1 has been disputed because "greet parses the name into a greeting"
    And the finding 1 has been kept by 1 review after its dispute
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "AgentReview"
    And stdout is JSON whose "action" is "review"
    And "aoni next" lists the must finding with id 1 kept
    And the "prompt" on stdout contains "kept"

  @sha:d112a18e60b0
  Scenario Outline: A change in AgentReview with a policy aoni cannot read reports its own failure
    Given a git repository on the branch "add-greeting"
    And a policy "functions" <shape>
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

    Examples:
      | shape                    |
      | that is not TOML         |
      | whose review is a string |

  @sha:d48c29d9e845
  Scenario: A change in AgentReview whose requirements on the review are not a table reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.review]
      requirements = "claude-opus-5-5"
      """
    And a policy "functions" for review
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:a1fa3190e062
  Scenario Outline: A change in AgentReview whose severities in use are not valid reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with the line <line>
    And a policy "functions" for review
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

    Examples:
      | line                                                 |
      | state-machine.review.severities = ["task", "nit"]    |
      | state-machine.review.severities = []                 |
      | state-machine.review.severities = ["must", "must"]   |
      | state-machine.review.severities = ["must", "should"] |
      | state-machine.review.severities = "must"             |

  @sha:5f44ca9c7eaf
  Scenario: A change approved in the old layout of the ledger is in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the ledger holds the approval in the old layout
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:64246b4fc532
  Scenario: A change approved without "by" in the ledger is in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the ledger holds the approval without "by"
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:4fd23e544838
  Scenario: A change approved without "by" in the old layout of the ledger is in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the ledger holds the approval without "by"
    And the ledger holds the approval in the old layout
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:3d78f9495aa1
  Scenario: A change in PR whose pull request has been merged is in Merged
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"

  @sha:cd506ddc7afb
  Scenario: Finding the pull request merged deletes the refs that keep the trees of the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" has been merged
    And the refs of the change have been kept
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And no ref of the change is left

  @sha:e95a623d21cd
  Scenario: Merging the pull request deletes the refs that keep the trees of the change
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the refs of the change have been kept
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And no ref of the change is left

  @sha:b3a082ebf16e
  Scenario: Finding the change abandoned deletes the refs that keep its trees
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's choice to abandon has been recorded
    And the refs of the change have been kept
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Abandoned"
    And no ref of the change is left

  @sha:2f9c9c5c0005
  Scenario: A later aoni next in Merged goes on with the refs of the change gone
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" has been merged
    And the refs of the change have been kept
    When the agent runs "aoni next"
    Then the exit code is 0
    And "aoni next" still reports the state "Merged"
    And no ref of the change is left

  @sha:c09aeb8c842b
  Scenario: A later aoni next in Abandoned goes on with the refs of the change gone
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's choice to abandon has been recorded
    And the refs of the change have been kept
    When the agent runs "aoni next"
    Then the exit code is 0
    And "aoni next" still reports the state "Abandoned"
    And no ref of the change is left

  @sha:7014e2e8e708
  Scenario: Failing to delete the refs of the change after merging it is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the refs of the change have been kept
    And git cannot delete the refs of the change
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And aoni has run "gh pr merge 1 --merge" once

  @sha:5d22dd50add1
  Scenario: Failing to delete the refs of an abandoned change is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's choice to abandon has been recorded
    And the refs of the change have been kept
    And git cannot delete the refs of the change
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:a99286552a61
  Scenario: A later aoni next in Merged deletes the refs an earlier one failed to delete
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" has been merged
    And the refs of the change have been kept
    And an "aoni next" has failed to delete the refs of the change
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And no ref of the change is left

  @sha:4cbc1c76697d
  Scenario: A later aoni next in Abandoned deletes the refs an earlier one failed to delete
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the human's choice to abandon has been recorded
    And the refs of the change have been kept
    And an "aoni next" has failed to delete the refs of the change
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Abandoned"
    And no ref of the change is left

  @sha:7b47e2e6253f
  Scenario: A merged change leaves the refs of another branch as they were
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the refs of aoni have been recorded
    And the agent has switched to a new branch "add-farewell"
    And the scope of the change has been agreed
    And "farewell.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-farewell" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And the refs of aoni are the recorded ones

  @sha:5ad5dd5865a9
  Scenario: An abandoned change leaves the refs of an earlier change of its name as they were
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the refs of aoni have been recorded
    And the branch "add-greeting" has been deleted and created again from the same commit a day later
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    And the human's choice to abandon has been recorded
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Abandoned"
    And the refs of aoni are the recorded ones

  @sha:14327294ee3d
  Scenario: A change in PR whose pull request is open stays in PR
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:cbf258bad8a2
  Scenario: A change in PR whose branch has no pull request yet stays in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:05d6c2ab231b
  Scenario: An open pull request counts before a newer one closed without merge
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has an open pull request and a newer one closed without merge
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:6dd4d3b18694
  Scenario: A merged pull request from a fork's branch of the same name leaves the change in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And a fork's branch "add-greeting" has a merged pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:8005f05f7d67
  Scenario: A merged pull request created before the branch leaves the change in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And a pull request of the branch "add-greeting" created a day before the branch has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:e804dd61e561
  Scenario: A merged pull request from the fork the branch is pushed to makes the change Merged
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has been pushed to the fork "agent/aoni"
    And a pull request of the branch "add-greeting" from the fork "agent/aoni" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"

  @sha:02a0d0738bd0
  Scenario: A merged pull request from another fork of the same branch name leaves the change in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has been pushed to the fork "agent/aoni"
    And a pull request of the branch "add-greeting" from the fork "other/aoni" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:5c7923de049e
  Scenario Outline: A merged pull request from the fork the branch is pushed to by any URL makes the change Merged
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has been pushed to "<url>"
    And a pull request of the branch "add-greeting" from the fork "agent/aoni" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"

    Examples:
      | url                                    |
      | git@github.com:agent/aoni.git          |
      | ssh://git@github.com/agent/aoni.git    |
      | https://github.com/agent/aoni          |
      | https://github.com/agent/aoni.git/     |
      | https://git.example.com/agent/aoni.git |

  @sha:753b16809c82
  Scenario: A merged pull request from the fork the branch is pushed to makes the change Merged whatever the case of its name
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has been pushed to the fork "Agent/AONI"
    And a pull request of the branch "add-greeting" from the fork "agent/aoni" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"

  @sha:e9bd4f3136a6
  Scenario: A merged pull request from upstream makes the change Merged when the branch is pushed to upstream
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has been pushed to "https://github.com/owner/aoni.git"
    And the pull request of the branch "add-greeting" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"

  @sha:29a6ec4779d0
  Scenario: A merged pull request from upstream leaves the change in PR when the branch is pushed to a fork
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has been pushed to the fork "agent/aoni"
    And the pull request of the branch "add-greeting" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:1f228b48970c
  Scenario: A merged pull request whose head repository has been deleted leaves the change in PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has been pushed to the fork "agent/aoni"
    And a pull request of the branch "add-greeting" from a deleted fork has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:016d7fd9f292
  Scenario Outline: A merged pull request from upstream makes the change Merged when the branch is pushed to a local path
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has been pushed to "<url>"
    And the pull request of the branch "add-greeting" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"

    Examples:
      | url                            |
      | /srv/git/agent/aoni.git        |
      | file:///srv/git/agent/aoni.git |

  @sha:3dce444f94e2
  Scenario Outline: A push URL that names no repository is the workspace's fault
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has been pushed to "<url>"
    And the pull request of the branch "add-greeting" has been merged
    When the agent runs "aoni next"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<url>"

    Examples:
      | url                          |
      | https://github.com//aoni.git |
      | https://github.com/agent//   |
      | git@github.com:aoni.git      |
      | https://github.com/aoni.git  |

  @sha:d2184561e93c
  Scenario: A merged pull request from upstream makes the change Merged when the branch tracks a local branch
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" tracks the local branch "master"
    And the pull request of the branch "add-greeting" has been merged
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"

  @sha:18492faa86c6
  Scenario: A merged pull request from a fork leaves the change in PR when the branch tracks a local branch
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" tracks the local branch "master"
    And a fork's branch "add-greeting" has a merged pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:4ec71702d86d
  Scenario: A change in PR whose branch head is the last commit of its pull request waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:06b600174320
  Scenario: A change in PR whose branch head is an earlier commit of its pull request goes back to Editing while its checks run
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head
    And the workflow "build" is running in the run 1 on the last commit of the pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "continue"

  @sha:d38d58bf42a9
  Scenario: A change in PR whose branch head is not among the commits of its pull request opens the PR
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with the commit before the branch head as its last
    And the workflow "build" has concluded "failure" in the run 1 on the last commit of the pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "open-pr"

  @sha:dbc9f0867b73
  Scenario: A change in PR whose branch has no pull request opens the PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "open-pr"

  @sha:12f63be7265e
  Scenario: A change in PR whose expected workflow has no run yet waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:f26dc758f461
  Scenario: A change in PR whose expected workflow has failed goes back to Editing
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "build", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:97d9caee8c7e
  Scenario: A change in PR reports every expected workflow that has failed
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "lint" on pull requests in "lint.yaml" committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "lint" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" has concluded "timed_out" in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "build", "url": "https://github.com/octo/greeting/actions/runs/2"},
        {"workflow": "lint", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:925ffbc35d15
  Scenario: A change in PR reports its failures in the order of the workflow files
    Given a git repository on the branch "add-greeting"
    And a workflow "audit" on pull requests in "audit.yaml" committed on the branch
    And a workflow "lint" on pull requests committed on the branch
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "lint" has concluded "failure" in the run 1 on the branch head
    And the workflow "audit" has concluded "failure" in the run 2 on the branch head
    And the workflow "build" has concluded "failure" in the run 3 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "build", "url": "https://github.com/octo/greeting/actions/runs/3"},
        {"workflow": "lint", "url": "https://github.com/octo/greeting/actions/runs/1"},
        {"workflow": "audit", "url": "https://github.com/octo/greeting/actions/runs/2"}
      ]
      """

  @sha:3bf37c16c26e
  Scenario: A change in PR whose expected workflow has failed while another runs goes back to Editing
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "lint" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "lint" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "lint", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:8e11c08e4185
  Scenario: A change in PR whose expected workflow was skipped or neutral has not failed
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "lint" on pull requests committed on the branch
    And a workflow "test" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "skipped" in the run 1 on the branch head
    And the workflow "lint" has concluded "neutral" in the run 2 on the branch head
    And the workflow "test" is running in the run 3 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:922d12a20341
  Scenario: A change in PR whose failed workflow is running again waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:833197a9f342
  Scenario: A change in PR whose failed workflow is running again on an earlier commit waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the commit before the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:4b8a941dbac4
  Scenario: A run that waits for approval leaves the failed run before it counting
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" has concluded "action_required" in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "build", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:d65da0575a7a
  Scenario: A failed run on a commit outside the pull request does not count
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on a commit outside the pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:bf19fd6bf210
  Scenario: A failed workflow that does not run on pull requests is not expected
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "release" on pushes committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "release" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:653fe2243f81
  Scenario: A failed workflow on pull requests alone fails the checks
    Given a git repository on the branch "add-greeting"
    And a workflow file "build.yml" committed on the branch with
      """
      name: build
      on: pull_request
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "build", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:b609584b2280
  Scenario: A failed workflow whose list of events names pull requests fails the checks
    Given a git repository on the branch "add-greeting"
    And a workflow file "build.yml" committed on the branch with
      """
      name: build
      on: [push, pull_request]
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "build", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:27ffbfeaa516
  Scenario: A failed workflow whose list of events leaves out pull requests is not expected
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on: [push, workflow_dispatch]
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "release" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:ad537fbbe9c3
  Scenario: A failed workflow on another event alone is not expected
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on: push
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "release" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:48057ff7491b
  Scenario: A failed workflow without a name is reported by its path
    Given a git repository on the branch "add-greeting"
    And a workflow with no name on pull requests in "build.yml" committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow ".github/workflows/build.yml" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": ".github/workflows/build.yml", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:a039923080e6
  Scenario: A change in PR whose runs cannot be read reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the "gh run list" command fails
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:cd12671c62ae
  Scenario: A change in PR with a workflow file that is not YAML reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow file "broken.yml" that is not YAML committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:b35fbac7efac
  Scenario: A failed workflow whose branches leave out the base branch is not expected
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on:
        pull_request:
          branches: [main]
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "release" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:badfebead17b
  Scenario: A failed workflow whose branches take in the base branch fails the checks
    Given a git repository on the branch "add-greeting"
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on:
        pull_request:
          branches: ['release/*']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open against "release/1.0"
    And the workflow "release" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "release", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:55da8dc525ce
  Scenario: A branches pattern led by "!" takes the base branch back out
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on:
        pull_request:
          branches: ['release/**', '!release/old/**']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open against "release/old/1.0"
    And the workflow "release" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:c4c670a416b3
  Scenario: A failed workflow whose branches-ignore takes in the base branch is not expected
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on:
        pull_request:
          branches-ignore: ['release/*']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open against "release/1.0"
    And the workflow "release" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:95bc2bbdb968
  Scenario: A branches-ignore pattern led by "!" takes the base branch back out
    Given a git repository on the branch "add-greeting"
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on:
        pull_request:
          branches-ignore: ['release/**', '!release/1.0']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open against "release/1.0"
    And the workflow "release" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "release", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:4946e383eb98
  Scenario: A branches pattern reads a character range and a plus as a regular expression does
    Given a git repository on the branch "add-greeting"
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on:
        pull_request:
          branches: ['v[0-9]+.x']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open against "v12.x"
    And the workflow "release" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "release", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:74ebd928bc79
  Scenario: A failed workflow whose paths take in no file of the pull request is not expected
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          paths: ['src/**']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open changing "docs/guide.md"
    And the workflow "go" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:56cc9ddab492
  Scenario: A failed workflow whose paths take in a file of the pull request fails the checks
    Given a git repository on the branch "add-greeting"
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          paths: ['src/**']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open changing "docs/guide.md" and "src/main.go"
    And the workflow "go" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "go", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:74c1bc64dd72
  Scenario: A paths pattern led by "!" takes a file back out
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          paths: ['**.go', '!vendor/**']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open changing "vendor/lib.go"
    And the workflow "go" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:3d1c0e1b7467
  Scenario: A star in a paths pattern does not stand for a slash
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          paths: ['*.go']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open changing "cmd/main.go"
    And the workflow "go" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:5b679d5ec91a
  Scenario: A question mark in a paths pattern makes the character before it optional
    Given a git repository on the branch "add-greeting"
    And a workflow file "docs.yml" committed on the branch with
      """
      name: docs
      on:
        pull_request:
          paths: ['docs?/**']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open changing "doc/guide.md"
    And the workflow "docs" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "docs", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:1a30efac8c82
  Scenario: A failed workflow whose paths-ignore takes in every file of the pull request is not expected
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          paths-ignore: ['docs/**']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open changing "docs/guide.md" and "docs/api.md"
    And the workflow "go" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:739af9c0d4ab
  Scenario: A failed workflow whose paths-ignore leaves out a file of the pull request fails the checks
    Given a git repository on the branch "add-greeting"
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          paths-ignore: ['docs/**']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open changing "docs/guide.md" and "src/main.go"
    And the workflow "go" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "go", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:790b897d140b
  Scenario: A failed workflow with paths fails the checks whatever its paths-ignore takes in
    Given a git repository on the branch "add-greeting"
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          paths: ['src/**']
          paths-ignore: ['src/**']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open changing "src/main.go"
    And the workflow "go" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "go", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:da058d91fc24
  Scenario: A failed workflow whose branches match but whose paths do not is not expected
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          branches: [master]
          paths: ['src/**']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open changing "docs/guide.md"
    And the workflow "go" has concluded "failure" in the run 1 on the branch head
    And the workflow "build" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:f010903db3f1
  Scenario: A change in PR with a workflow filter that is not a list reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on:
        pull_request:
          branches: main
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:d9568c781afc
  Scenario: A change in PR with a workflow pattern of "!" alone reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          paths: ['!']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:033735dd8acc
  Scenario Outline: A change in PR with an empty workflow pattern reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow file "release.yml" committed on the branch with
      """
      name: release
      on:
        pull_request:
          <filter>: ['']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

    Examples:
      | filter          |
      | branches        |
      | branches-ignore |
      | paths           |
      | paths-ignore    |

  @sha:3ce26c87b942
  Scenario: A change in PR with a workflow pattern that is not a regular expression reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow file "go.yml" committed on the branch with
      """
      name: go
      on:
        pull_request:
          paths: ['[a']
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @sha:fc5ba6d8edd9
  Scenario: A change in PR whose expected workflows have passed is merged
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "lint" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    And the workflow "lint" has concluded "skipped" in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "merged"
    And "aoni next" still reports the state "Merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:75e692347047
  Scenario: A change in PR with no expected workflow is merged once pushed
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:804adbaf9f7c
  Scenario: The pull request that counts is the one merged
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has an open pull request and a newer one closed without merge
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:6f2f2a2af60e
  Scenario Outline: A change in PR whose checks have passed is merged as the settings say
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      merge = "<merge>"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --<merge>" once

    Examples:
      | merge  |
      | merge  |
      | squash |
      | rebase |

  @sha:e41a661002e7
  Scenario Outline: A change that skipped HumanReview is merged with no body as the settings say
    Given a git repository with "go.sum" committed on the branch "master"
    And a settings file committed on the branch with
      """
      [orchestrator]
      merge = "<merge>"
      """
    And a rule "lock-files" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And the scope of the change has been agreed
    And "go.sum" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the pull request of the branch "update-dependencies" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --<merge>" once

    Examples:
      | merge  |
      | merge  |
      | squash |
      | rebase |

  @sha:499c4eec6b42
  Scenario: A settings file of shampoo without a merge method merges with a merge commit
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      tasks = ".shampoo/tasks.md"
      max-wait-minutes = 30

      [state-machine.harness-repair]
      max-failed-attempts = 3

      [state-machine.review]
      max-failed-attempts = 2
      max-reviews = 5
      severities = ["must", "task"]

      [state-machine.review.findings]
      max-comment-length = 400
      no-late-must = false

      [state-machine.review.requirements]
      model = "claude-opus-5-5"

      [state-machine.workflow-review]
      tasks = 20
      max-questions = 10
      max-repairs = 10
      max-failed-attempts = 3
      cost-deviations = 2.5
      min-cost-tasks = 10

      [test-sizes.small]
      max-seconds = 30

      [time-budget]
      budget = { violations = 2, runs = 20 }
      stop = { violations = 1, runs = 1 }

      [workflow-failure]
      budget = { violations = 2, runs = 20 }
      stop = { violations = 2, runs = 5 }

      [human-review]
      max-open = 3
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:ff08c631c6b6
  Scenario: A change in PR with a merge method that is not one of the three reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      merge = "fast-forward"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And aoni has run no "gh pr merge"

  @sha:550c1b4398eb
  Scenario: A change in PR with a settings file that is not TOML reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator
      merge = "squash"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And aoni has run no "gh pr merge"

  @sha:934ef167da53
  Scenario: A change in PR whose pull request cannot be merged reports its own failure
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the "gh pr merge" command fails
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "is not mergeable"

  @sha:a9c63867c6a4
  Scenario: A change in PR whose pull request conflicts with its base goes back to Editing
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request conflicts with its base
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      []
      """
    And stdout is JSON whose "conflict" is
      """
      {"base": "master"}
      """

  @sha:e878764d5977
  Scenario: A change in PR names the base its pull request conflicts with
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open against "release"
    And the pull request conflicts with its base
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "conflict" is
      """
      {"base": "release"}
      """

  @sha:9f7425032afe
  Scenario: A change in PR whose pull request conflicts with its base is not merged though its checks passed
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request conflicts with its base
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And aoni has run no "gh pr merge"

  @sha:2ec2a6959960
  Scenario: A change in PR whose pull request conflicts with its base goes back to Editing though its checks are running
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request conflicts with its base
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is []
    And aoni has run no "gh pr merge"

  @sha:12b766707db4
  Scenario: A change in PR reports its failed workflows and the conflict of its pull request together
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request conflicts with its base
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "build", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """
    And stdout is JSON whose "conflict" is
      """
      {"base": "master"}
      """

  @sha:1ee14294cb71
  Scenario: A change in PR whose pull request has a commit after the branch head goes back to Editing to take it in though it conflicts
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head
    And the pull request conflicts with its base
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "continue"

  @sha:17d7b30f57ee
  Scenario: A change in PR whose branch head is not among the commits of its conflicting pull request opens the PR
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with the commit before the branch head as its last
    And the pull request conflicts with its base
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "open-pr"

  @sha:ecd6539b8a6f
  Scenario: A change in PR whose pull request GitHub has not yet found mergeable or conflicting waits though its checks passed
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And GitHub has not yet found whether the pull request conflicts with its base
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And aoni has run no "gh pr merge"

  @sha:92b3df4bf901
  Scenario: A change in PR whose pull request GitHub has not yet found mergeable or conflicting goes back to Editing for its failed checks
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And GitHub has not yet found whether the pull request conflicts with its base
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON without "conflict"

  @sha:13cf9e96e33b
  Scenario: A change in PR whose pull request GitHub has not found mergeable or conflicting for longer than the maximum wait reports its own failure
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And GitHub has not yet found whether the pull request conflicts with its base
    And the last commit of the pull request was committed 60 minutes ago
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr names the date of the last commit of the pull request
    And aoni has run no "gh pr merge"

  @sha:b00cad67e29e
  Scenario: A change in PR whose checks passed waits for the reviewers requested on its pull request
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And a review is requested on the pull request of the user "alice"
    And a review is requested on the pull request of the team "octo/reviewers"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And stdout is JSON whose "reviewers" is
      """
      ["alice", "octo/reviewers"]
      """
    And aoni has run no "gh pr merge"

  @sha:5d8930166abd
  Scenario: A change in PR whose requested reviewer approved its head is merged
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has approved the branch head on the pull request
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And stdout is JSON whose "action" is "merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:8eb138c8b8ca
  Scenario: A change in PR waits for the requested reviewers who have not approved its head
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And a review is requested on the pull request of the user "bob"
    And "alice" has approved the branch head on the pull request
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And stdout is JSON whose "reviewers" is
      """
      ["bob"]
      """
    And aoni has run no "gh pr merge"

  @sha:b9be91df4482
  Scenario: A change in PR whose reviewer approved an earlier commit waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has approved the commit before the branch head on the pull request
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And stdout is JSON whose "reviewers" is
      """
      ["alice"]
      """
    And aoni has run no "gh pr merge"

  @sha:c483ec062444
  Scenario: A change in PR whose reviewer only commented on its head waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has commented on the branch head on the pull request with "Why a file?"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And stdout is JSON whose "reviewers" is
      """
      ["alice"]
      """
    And aoni has run no "gh pr merge"

  @sha:7a30b8cebb9c
  Scenario: A change in PR whose only requested reviewer is a bot that commented is merged once its checks passed
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And a review is requested on the pull request of the bot "copilot-pull-request-reviewer"
    And the bot "copilot-pull-request-reviewer" has commented on the branch head on the pull request with "Looks fine"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:c5f3e428666b
  Scenario: A change in PR whose author commented on its pull request is merged once its checks passed and its reviewers approved
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request has been opened by "carol"
    And "alice" has approved the branch head on the pull request
    And "carol" has commented on the branch head on the pull request with "Greeted by name in the head"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:eec88237287e
  Scenario: A change in PR whose reviews cannot be read reports its own failure
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the "gh api" command fails for the reviews
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And aoni has run no "gh pr merge"

  @sha:d6a9da4c3e62
  Scenario: A change in PR waits for its reviewers longer than the maximum wait
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And a review is requested on the pull request of the user "alice"
    And the last commit of the pull request was committed 61 minutes ago
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And aoni has run no "gh pr merge"

  @sha:4690771d29f5
  Scenario: A change in PR whose reviewer requested changes on its head goes back to Editing
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has requested changes on the branch head on the pull request with "Greet by name"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is []
    And stdout is JSON whose "reviews" is
      """
      [
        {"reviewer": "alice", "body": "Greet by name"}
      ]
      """
    And aoni has run no "gh pr merge"

  @sha:06c72dc012f2
  Scenario: A change in PR whose reviewer requested changes on its head goes back to Editing though its checks are running
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has requested changes on the branch head on the pull request with "Greet by name"
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "reviews" is
      """
      [
        {"reviewer": "alice", "body": "Greet by name"}
      ]
      """

  @sha:db24f87f7d43
  Scenario: A change in PR reports its failed workflows and the changes requested on its head together
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has requested changes on the branch head on the pull request with "Greet by name"
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "build", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """
    And stdout is JSON whose "reviews" is
      """
      [
        {"reviewer": "alice", "body": "Greet by name"}
      ]
      """

  @sha:7137fcded7d0
  Scenario: A change in PR whose reviewer requested changes on an earlier commit waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has requested changes on the commit before the branch head on the pull request with "Greet by name"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And stdout is JSON whose "reviewers" is
      """
      ["alice"]
      """
    And aoni has run no "gh pr merge"

  @sha:d056e0018b8d
  Scenario: A change in PR whose reviewer approved its head goes back to Editing for its failed checks
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has approved the branch head on the pull request
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "reviews" is []

  @sha:10635db19d13
  Scenario: A change in PR whose reviewer commented after approving its head is merged
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has approved the branch head on the pull request
    And "alice" has commented on the branch head on the pull request with "Thanks"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:c11074fbcbbd
  Scenario: A change in PR whose reviewer commented after requesting changes on its head goes back to Editing
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has requested changes on the branch head on the pull request with "Greet by name"
    And "alice" has commented on the branch head on the pull request with "See the issue"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "reviews" is
      """
      [
        {"reviewer": "alice", "body": "Greet by name"}
      ]
      """
    And aoni has run no "gh pr merge"

  @sha:4d2046eb0c8a
  Scenario: A change in PR whose request for changes on its head was dismissed waits for its reviewer
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has requested changes on the branch head on the pull request with "Greet by name"
    And the latest review of "alice" on the pull request has been dismissed
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And stdout is JSON whose "reviewers" is
      """
      ["alice"]
      """
    And aoni has run no "gh pr merge"

  @sha:400693aa894e
  Scenario: A change in PR whose reviewer approved its head after requesting changes on an earlier commit is merged
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has requested changes on the commit before the branch head on the pull request with "Greet by name"
    And "alice" has approved the branch head on the pull request
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:edb4c0ebd137
  Scenario: A change in PR whose reviewer requested changes on its head after approving it goes back to Editing
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has approved the branch head on the pull request
    And "alice" has requested changes on the branch head on the pull request with "Greet by name"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "reviews" is
      """
      [
        {"reviewer": "alice", "body": "Greet by name"}
      ]
      """
    And aoni has run no "gh pr merge"

  @sha:57ac19de6e72
  Scenario: A change in PR names once a reviewer requested again after a review
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "alice" has requested changes on the commit before the branch head on the pull request with "Greet by name"
    And a review is requested on the pull request of the user "alice"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And stdout is JSON whose "reviewers" is
      """
      ["alice"]
      """
    And aoni has run no "gh pr merge"

  @sha:ac20fdf2a6d5
  Scenario: A change in PR reports the changes its reviewers requested on its head in the order of the reviews
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And "bob" has requested changes on the branch head on the pull request with "Say hello"
    And "alice" has requested changes on the branch head on the pull request with "Greet by name"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "reviews" is
      """
      [
        {"reviewer": "bob", "body": "Say hello"},
        {"reviewer": "alice", "body": "Greet by name"}
      ]
      """
    And aoni has run no "gh pr merge"

  @sha:5e5c42d19989
  Scenario: A change that merges its base to resolve a conflict voids its approval
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the pull request conflicts with its base
    When the agent runs "aoni next"
    Then stdout is JSON whose "state" is "Editing"
    When the agent merges the base of the pull request into the branch
    Then "aoni next" reports the state "Editing"
    When the agent runs "aoni guard task"
    Then the exit code is 0
    And "aoni next" reports the state "AgentReview"

  @sha:06b6b564eb27
  Scenario: A change in PR whose pull request has a commit after the branch head that changes the tree is not merged
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head that changes the tree
    And the workflow "build" has concluded "success" in the run 1 on the last commit of the pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "continue"
    And aoni has run no "gh pr merge"

  @sha:a7d069262159
  Scenario: A change in PR whose pull request has a commit after the branch head is not merged
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head
    And the workflow "build" has concluded "success" in the run 1 on the last commit of the pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "continue"
    And aoni has run no "gh pr merge"

  @sha:d541ca717866
  Scenario: A change in PR whose pull request has a commit after the branch head goes back to Editing though its checks failed
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head
    And the workflow "build" has concluded "failure" in the run 1 on the last commit of the pull request
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "continue"

  @sha:b66e4498e60f
  Scenario: A change in PR with no expected workflow whose pull request has a commit after the branch head goes back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "continue"
    And aoni has run no "gh pr merge"

  @sha:0f9ac03a96dc
  Scenario: A change sent back to Editing by a commit pushed from elsewhere stays in Editing
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head
    And the workflow "build" has concluded "success" in the run 1 on the last commit of the pull request
    When the agent runs "aoni next"
    Then stdout is JSON whose "state" is "Editing"
    And "aoni next" still reports the state "Editing"
    And aoni has run no "gh pr merge"

  @sha:44090bb9a3e8
  Scenario: A change that takes in a commit pushed from elsewhere that keeps the tree is in PR again
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head
    And the workflow "build" is running in the run 1 on the last commit of the pull request
    When the agent runs "aoni next"
    Then stdout is JSON whose "state" is "Editing"
    When the agent takes the last commit of the pull request into the branch
    Then "aoni next" reports the state "PR"
    And "aoni next" reports as "approval" the tree of the branch head

  @sha:73c77f713778
  Scenario: A change that takes in a commit pushed from elsewhere that changes the tree stays in Editing
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open with a commit after the branch head that changes the tree
    And the workflow "build" has concluded "success" in the run 1 on the last commit of the pull request
    When the agent runs "aoni next"
    Then stdout is JSON whose "state" is "Editing"
    When the agent takes the last commit of the pull request into the branch
    Then "aoni next" reports the state "Editing"
    And aoni has run no "gh pr merge"

  @sha:00522d7edd9b
  Scenario: A change in PR whose checks have waited longer than the maximum wait reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the last commit of the pull request was committed 61 minutes ago
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "add-greeting has waited for its checks since"
    And stderr names the date of the last commit of the pull request
    And stderr contains "longer than [orchestrator] max-wait-minutes (60)"

  @sha:48297cd48afd
  Scenario: A change in PR whose checks have waited less than the maximum wait waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the last commit of the pull request was committed 59 minutes ago
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:4655fd58f856
  Scenario: A change in PR whose expected workflow has had no run for longer than the maximum wait reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the last commit of the pull request was committed 61 minutes ago
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "add-greeting has waited for its checks since"
    And stderr names the date of the last commit of the pull request
    And stderr contains "longer than [orchestrator] max-wait-minutes (60)"

  @sha:d4cbdd2695cd
  Scenario: The wait is measured from the last commit of the pull request
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the first commit of the pull request was committed 120 minutes ago
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

  @sha:359b25b3febd
  Scenario Outline: A change in PR waits less than the maximum wait the settings give
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a settings file committed on the branch with
      """
      [orchestrator]
      max-wait-minutes = <setting>
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the last commit of the pull request was committed <minutes> minutes ago
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"

    Examples:
      | setting | minutes |
      | 30      | 29      |
      | 120     | 61      |

  @sha:d22ceb2fe103
  Scenario Outline: A change in PR that has waited the maximum wait the settings give reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a settings file committed on the branch with
      """
      [orchestrator]
      max-wait-minutes = <setting>
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the last commit of the pull request was committed <minutes> minutes ago
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "add-greeting has waited for its checks since"
    And stderr names the date of the last commit of the pull request
    And stderr contains "longer than [orchestrator] max-wait-minutes (<setting>)"

    Examples:
      | setting | minutes |
      | 30      | 30      |
      | 120     | 121     |

  @sha:546dbbc45494
  Scenario: A change in PR whose maximum wait is zero reports its own failure while it waits
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a settings file committed on the branch with
      """
      [orchestrator]
      max-wait-minutes = 0
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" is running in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "add-greeting has waited for its checks since"
    And stderr names the date of the last commit of the pull request
    And stderr contains "longer than [orchestrator] max-wait-minutes (0)"

  @sha:2b443fbaaf92
  Scenario: A change in PR whose checks have failed after the maximum wait goes back to Editing
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And a workflow "lint" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the last commit of the pull request was committed 61 minutes ago
    And the workflow "build" has concluded "failure" in the run 1 on the branch head
    And the workflow "lint" is running in the run 2 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Editing"
    And stdout is JSON whose "action" is "fix-pr"
    And stdout is JSON whose "failures" is
      """
      [
        {"workflow": "build", "url": "https://github.com/octo/greeting/actions/runs/1"}
      ]
      """

  @sha:e46fda5fe651
  Scenario: A change in PR whose checks have passed after the maximum wait is merged
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the last commit of the pull request was committed 61 minutes ago
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:e92c9d0d0b3f
  Scenario: A change in PR with a negative maximum wait reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      max-wait-minutes = -1
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And aoni has run no "gh pr merge"

  @sha:15876f1d0f0e
  Scenario: A change in PR with a maximum wait that is not an integer reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      max-wait-minutes = "60"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And aoni has run no "gh pr merge"

  @sha:a879ac4bef88
  Scenario Outline: A change in PR whose merge method is not a string reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      merge = <merge>
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And aoni has run no "gh pr merge"

    Examples:
      | merge      |
      | 1          |
      | true       |
      | ["squash"] |

  @sha:6b2322549073
  Scenario Outline: A change in PR whose orchestrator settings are not a table reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      orchestrator = <orchestrator>
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And aoni has run no "gh pr merge"

    Examples:
      | orchestrator           |
      | "squash"               |
      | 1                      |
      | [{ merge = "squash" }] |

  @sha:9ae5989875bc
  Scenario: A change in PR whose orchestrator settings are an inline table is merged as they say
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      orchestrator = { merge = "squash" }
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --squash" once

  @sha:d6b6d5795e6b
  Scenario Outline: A change in PR with a maximum wait that is a float reports its own failure
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      max-wait-minutes = <minutes>
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And aoni has run no "gh pr merge"

    Examples:
      | minutes |
      | 60.5    |
      | 60.0    |

  @sha:20b1e43c27fe
  Scenario: The settings are read from the working tree, not from the branch head
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      merge = "squash"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the settings file changed in the working tree with
      """
      [orchestrator]
      merge = "rebase"
      """
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --rebase" once

  @sha:dfd6beed7679
  Scenario: A settings file deleted from the working tree is absent
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [orchestrator]
      merge = "squash"
      """
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the settings file deleted from the working tree
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "state" is "Merged"
    And aoni has run "gh pr merge 1 --merge" once

  @sha:cc5c4f24769d
  Scenario: A change in PR whose pull request cannot be read reports its own failure
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the "gh" command fails
    When the agent runs "aoni next"
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty

  @skip
  @sha:7fcd1c397055
  Scenario Outline: A change in PR whose checks complete while aoni waits is told what follows them
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" is running in the run 1 on the branch head for the first 2 times gh lists it, then has concluded "<conclusion>"
    And the intervals of the wait are scaled by 0.0001
    When the agent runs "aoni next --wait"
    Then the exit code is 0
    And stdout is JSON whose "state" is "<state>"
    And stdout is JSON whose "action" is "<action>"
    And stderr has 2 lines, each naming "build"

    Examples:
      | conclusion | state   | action |
      | success    | Merged  | merged |
      | failure    | Editing | fix-pr |

  @skip
  @sha:8f347e4746f1
  Scenario: The intervals of a wait grow to their cap
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" is running in the run 1 on the branch head for the first 7 times gh lists it, then has concluded "success"
    And the intervals of the wait are scaled by 0.0001
    When the agent runs "aoni next --wait"
    Then the exit code is 0
    And stdout is JSON whose "action" is "merged"
    And stderr names, one line per round, an interval within these bounds times the scale:
      | round | at least | at most |
      | 1     | 15s      | 30s     |
      | 2     | 30s      | 1m      |
      | 3     | 1m       | 2m      |
      | 4     | 2m       | 4m      |
      | 5     | 4m       | 8m      |
      | 6     | 5m       | 10m     |
      | 7     | 5m       | 10m     |

  @skip
  @sha:8e5ba06c724d
  Scenario: A wait that outlasts its timeout prints the last "wait"
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And a review is requested on the pull request of the user "alice"
    And the workflow "build" has concluded "success" in the run 1 on the branch head
    And the intervals of the wait are scaled by 0.0001
    When the agent runs "aoni next --wait --timeout 1s"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "wait"
    And stdout is JSON whose "reviewers" is
      """
      ["alice"]
      """
    And stderr contains "alice"
    And aoni has run no "gh pr merge"

  @skip
  @sha:448269e8a8d7
  Scenario: A wait whose first check does not wait ends at once
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the branch "add-greeting" has no pull request
    When the agent runs "aoni next --wait"
    Then the exit code is 0
    And stdout is JSON whose "state" is "PR"
    And stdout is JSON whose "action" is "open-pr"
    And stdout is what "aoni next" prints
    And stderr is empty

  @skip
  @sha:31141d104eda
  Scenario: A wait for checks longer than the maximum wait reports its own failure
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the last commit of the pull request was committed 61 minutes ago
    And the workflow "build" is running in the run 1 on the branch head
    And the intervals of the wait are scaled by 0.0001
    When the agent runs "aoni next --wait"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "add-greeting has waited for its checks since"
    And stderr contains "longer than [orchestrator] max-wait-minutes (60)"

  @skip
  @sha:39a753132287
  Scenario: A check that fails while aoni waits ends the wait with its failure
    Given a git repository on the branch "add-greeting"
    And a workflow "build" on pull requests committed on the branch
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    And the change has been approved
    And the pull request of the branch "add-greeting" is open
    And the workflow "build" is running in the run 1 on the branch head
    And the "gh run list" command fails after gh has listed the runs 2 times
    And the intervals of the wait are scaled by 0.0001
    When the agent runs "aoni next --wait"
    Then the exit code is 2
    And stdout is empty
    And stderr has 2 lines naming "build"

  @skip
  @sha:13c919f05d5f
  Scenario Outline: A malformed timeout is a usage error
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni next <arguments>"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "timeout"

    Examples:
      | arguments              |
      | --wait --timeout soon  |
      | --wait --timeout 10    |
      | --wait --timeout 0s    |
      | --wait --timeout -1m   |
      | --wait --timeout       |
      | --timeout 1m           |

  @skip
  @sha:19e27def1392
  Scenario Outline: A scale of the intervals that is not a positive number is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the intervals of the wait are scaled by <scale>
    When the agent runs "aoni next --wait"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "AONI_WAIT_SCALE"

    Examples:
      | scale |
      | fast  |
      | 0     |
      | -1    |
