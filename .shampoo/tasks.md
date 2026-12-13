# Tasks

The goal is aoni as `docs/design.md` and `docs/requirements.md` describe it. Work goes straight toward it.

- A task is an open issue of https://github.com/toms74209200/aoni/issues labelled `task`. Its body says what makes it done under `## Done when`. Issues without the label, such as the questions `shampoo ask` opens, are not tasks.
- A task's `## Done when` says what the change holds, not that a human is asked: whether to ask follows the decisions policy.
- A task names each task it needs first on a line `Depends on #<n>`. A task whose prerequisites are not all closed is not taken.
- Take the oldest open task that can be taken. When none can be taken, because none is open or every open one waits on its prerequisites, cut the next smallest step toward the goal that one PR can finish, open it as a task issue with `gh issue create --label task`, and take it.
- A task too large for one PR is split into smaller task issues, each with its `Depends on #<n>` lines and its `## Done when`. Before the original issue is closed, every open task with a `Depends on #<n>` line naming it gets a `Depends on #<n>` line for each of the pieces, so that it is not taken before they are done. The original issue is then closed with a comment that links them.
- Every step of a split adds what it introduces together with its reader, so that no step leaves dead code.
- A task brings in at most one new side effect: a new side-effect package, or a write to a place aoni only read before. A task that would bring in more is cut into steps that bring in one each, such as `aoni next` reading a new record before the command that writes it, and the pure parse and state that a side effect needs come in the step that first reads them.
- The PR of a task closes its issue: its body carries `Closes #<number>`.
- An accepted `task` finding is opened as a task issue, unless it is a chore.
- A chore is a fix that changes no behavior of aoni and touches no production code, feature spec or acceptance test, such as an ignore rule, a tracked generated file or a line of `.shampoo/`. A chore found during a task, as a finding or on the way (such as a check that leaves the tree dirty), is folded into that task: it is made on the task's branch as a commit of its own, and the PR body names it. It is part of that task, so the PR stays one task. A chore found outside a task is opened as an issue labelled `chore` (`gh label create chore` makes the label if it is missing), not `task`, and is folded into the next task taken, whose PR closes it too. When no task can be taken and a chore is open, whether no task is open or every open one waits on its prerequisites, the oldest chore is relabelled `task` and taken as a task of its own, before any new task is cut; so a newly cut task finds no chore open.
- No task remains when everything the two documents describe is built, and no task issue is open.
- A task issue names the documents and sections its change rests on, such as `docs/design.md §4.3` or the decision issues it follows. The implementer reads those sections and the policies, and opens other documents only when the change needs them.
- A task issue the loop cuts, from a review finding or when no task remains, carries such a list too.
