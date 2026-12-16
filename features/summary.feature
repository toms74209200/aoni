Feature: Summarizing the change for its pull request
  In PR, while the branch head is not pushed, aoni next gives the "action"
  "open-pr" and the agent opens the pull request (next.feature). Beside it
  aoni next gives the "summary", a text the agent puts in the body of the
  pull request, so that what the change rests on outlives the ledger. The
  ledger is kept under .git and is lost with the clone, while the pull
  request stays on GitHub with the diff. This answers docs/design.md §6,
  where the decisions of a change whose HumanReview was skipped are to be
  shown for a later audit: the pull request is the one page every change
  leaves behind anyway, so it needs no page of aoni's own
  (docs/design.md 3.2, #119).

  aoni gives the "summary" with every "open-pr", whoever approved the
  change. A change a human reviewed loses its decisions and its threads
  with the clone too, and a summary given on a skip alone would leave the
  reader of a pull request to infer a skip from an absence; the approver
  in the summary tells the two apart. An "open-pr" given while a pull
  request is already open, as when the branch head is not among its
  commits, gives the "summary" as well. With any other "action", and in
  any other state, aoni next gives no "summary": the pull request is
  opened on "open-pr" alone.

  aoni neither opens nor edits the pull request, as it is no agent runner
  (docs/design.md 3.2) and sends no review content off the machine itself
  (thread.feature). The agent opens the pull request as before and writes
  its body, with the "summary" in it unchanged beside what the agent
  writes itself.

  The "summary" is a JSON string, as all of stdout is JSON, and holds
  Markdown, as GitHub reads the body of a pull request: one fenced code
  block of notes, and nothing else. The notes are those of the review
  screen (screen.feature), in the same form, so one rendering serves both:
  a note opens with a line that says what it is, followed by one line
  "<key>: <value>" for each field the ledger holds and one for each item
  of a field that is a list, the keys written as aoni reads them (#368).
  The notes are separated by an empty line. A code block shows its lines
  as they are written, so Markdown in the words of the human or of the
  agent is not rendered, and each "<key>: <value>" stays on its own line,
  where plain lines would run together into one paragraph. Headings and
  lists of Markdown would be a second rendering beside the notes, and a
  JSON object of the fields would leave each agent to render it in its own
  way. The fence is a run of backticks one longer than the longest run of
  backticks in the notes, and at least three: a fence is closed only by a
  run at least as long as the one that opened it, so no line of the notes
  ends the block early. The "summary" is the opening fence, a line break,
  the notes, a line break and the closing fence.

  The notes come in this order:
  - The decisions, as the review screen shows them: the note "Scoping" of
    the decisions aoni agree recorded last, with "skip_human_review" only
    when it is true, then a note "Asking" for each question the human has
    answered, in the order they were asked. The directions of Stuck are
    left out, as the screen leaves them out.
  - The findings of the approved round, as the review screen shows them:
    those of the review whose tree the approval binds, the latest review,
    each in a note that opens with "AgentReview <severity>, <resolution>",
    in the order of their ids. The findings of earlier reviews are
    superseded (review.feature), and concern trees that are not merged.
  - The threads of the approved round of HumanReview, those of the review
    the round entered HumanReview from, in the order of their ids. The
    note of a thread opens with "HumanReview" and holds the "file",
    "side", "start" and "end" of its "at", then each entry in the order it
    was recorded, with its fields: the human's words as "answer", followed
    by "choice" when they resolve the thread, and the agent's replies as
    "stance" and "grounds"; each entry is followed by its "severity" and
    its "shift-right" when it gives them. The latest of each is what the
    thread concluded, as thread.feature reads them. Every thread of the
    approved round is resolved, since aoni approve is refused while one is
    open. The threads of earlier rounds are left out, as the findings of
    earlier reviews are: they concern trees changed since, while the
    threads of the approved round are what the human said of the tree
    that is merged.
  - The note "Approval", with the "tree" the approval binds and its "by",
    "human" or "rule", as the ledger records them. An approval recorded
    before aoni recorded who gave it has no "by" (thread.feature), and its
    note has no line "by", as a note has a line only for a field the ledger
    holds: the missing "by" is how an unknown approver reads.

  A part with nothing in it shows no note: a change with no question
  answered has no note "Asking", one whose approved review found nothing
  has no note "AgentReview", and one that skipped HumanReview, or whose
  approved round had no thread, has no note "HumanReview". A line saying
  that a part is empty would be a wording of aoni's own, in one language,
  for what the absence of the note already says. A change in PR always has
  its decisions of Scoping, as no change leaves Scoping without them, and
  its approval.

  The "summary" is read from the ledger alone, as the notes are: it holds
  no time, no count and nothing read from GitHub, so two aoni next in the
  same state give the same "summary".

  The approval by a rule names no rule: the ledger records "by" "rule"
  and not which rule applied, so the "summary" names none. The rules
  themselves stay in .shampoo/rules/ of the merged tree.
