# Tasks

The goal is aoni as `docs/design.md` and `docs/requirements.md` describe it. Work goes straight toward it.

- A task is an open issue of https://github.com/toms74209200/aoni/issues labelled `task`. Its body says what makes it done under `## Done when`. Issues without the label, such as the questions `shampoo ask` opens, are not tasks.
- A task's `## Done when` says what the change holds, not that a human is asked: whether to ask follows the decisions policy.
- A task names each task it needs first on a line `Depends on #<n>`. A task whose prerequisites are not all closed is not taken.
- Take the oldest open task that can be taken. When none can be taken, because none is open or every open one waits on its prerequisites, cut the next smallest step toward the goal that one PR can finish, open it as a task issue with `gh issue create --label task`, and take it.
- A task too large for one PR is split into smaller task issues, each with its `Depends on #<n>` lines and its `## Done when`. Before the original issue is closed, every open task with a `Depends on #<n>` line naming it gets a `Depends on #<n>` line for each of the pieces, so that it is not taken before they are done. The original issue is then closed with a comment that links them.
- Every step of a split adds what it introduces together with its reader, so that no step leaves dead code.
- The PR of a task closes its issue: its body carries `Closes #<number>`.
- An accepted `task` finding is opened as a task issue.
- No task remains when everything the two documents describe is built, and no task issue is open.
