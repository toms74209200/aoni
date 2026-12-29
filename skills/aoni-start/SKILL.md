---
name: aoni-start
description: >-
  Runbook for driving a change through `aoni next` in a repository with `.shampoo/`.
  Covers every state (`Scoping`, `Asking`, `Editing`, `AgentReview`, `HumanReview`,
  `Stuck`, `PR`, `Merged`, `Abandoned`), every `aoni next` action (`review`,
  `human-review`, `hand-to-human`, `open-pr`, `wait`, `fix-pr`, `merged`,
  `review-workflow`), and the commands for each state: `aoni agree`,
  `aoni ask`/`aoni answer`, `aoni guard task`, `aoni review` (`--resolve`, `--dispute`,
  `--reply`), and `aoni approve`. Load at session start, when asked to start or
  continue a change, after context compaction, or whenever these instructions are not
  in context before acting on `aoni next` or `aoni` hook output.
---

# Working with aoni

Drive each change through `aoni next`. A change is one branch.

1. Run `aoni next` and read the JSON object it prints: its `state`, and its `action` when present.
2. Perform the exact procedure below for that state and action.
3. Run `aoni next` again, repeating until a section below tells you to **stop**.

## Rules of the loop

- **Do not track state or skip ahead.** aoni derives the state from its ledger and git each time. Never open a PR, merge, or launch a review unless `aoni next` returned that action. aoni merges the PR itself.
- **Stop for the human in four states only:** Scoping, Asking, Stuck, and HumanReview. Everywhere else, continue without waiting.
- **Relay the human; never speak for them.** `aoni agree`, `aoni answer`, and `aoni approve` record the human's words. Run them only once the human has said so in the conversation.
- **Do not decide what has not been agreed on.** If neither the agreed scope nor the policies settle a design choice, ask it with `aoni ask`.
- **Commit before you declare the work done.** Only the committed tree at the branch head is reviewed and approved; uncommitted changes are not.
- **Read the exit code.** Every command prints its result for you on stdout as JSON (or nothing) and explanations on stderr.
  - `0`: succeeded.
  - `1`: your work, your input, or the context you are running in is wrong (for example, the wrong state or the default branch). Read stderr, fix the issue, and run the command again.
  - Anything else: aoni or a check itself failed. Do not guess; report stderr to the human.
- **Recover after compaction.** If the conversation was compacted — or if the policies or this runbook are no longer in context — re-read this skill, run `aoni policies`, and run `aoni next`.

## Hooks

The project's agent hooks call aoni:

- `aoni hook edit` after every tool call (Claude Code's `PostToolUse`). It runs `aoni guard edit`.
- `aoni hook task` when you stop (Claude Code's `Stop`). It runs `aoni guard task`.
- `aoni policies --json` at session start (Claude Code's `SessionStart`).

A hook always exits 0 and prints `{"code", "report", ...}`, where `code` is the exit code the guard would have had and `report` is its stderr.

- `"decision": "block"` with a `reason`: act on the `reason`. On a violation, fix what it reports. When `aoni hook task` passes, the change has moved to AgentReview: run `aoni next`.
- `"systemMessage"`: shown to the human, not to you; it does not block. It reports a misbehaving check, a failure in aoni itself, a transition to Stuck, or a stop where no check runs (outside Editing).

## States and actions from `aoni next`

`aoni next` exits 1 on the default branch and on a detached HEAD: neither represents a change. To start a change, switch to the default branch, `git pull`, and create a branch (`git switch -c <branch>`); do not take the default branch in after that until `fix-pr` reports `conflict`, and then merge it, never rebase. A branch with no recorded change starts in Scoping.

### `Scoping`
- Agree with the human on the scope, the done-when, the approach, the commit plan, why this scope and approach, and what else was considered and why not (G1).
- Once the human agrees, record their decisions:
  ```sh
  echo '{"scope": "...", "done_when": ["..."], "approach": "...", "commit_plan": ["..."], "why": "...", "why_not": "..."}' | aoni agree
  ```
  - Every decision is required and must be non-empty; `done_when` and `commit_plan` are lists of strings.
  - Add `"skip_human_review": true` only when the human agreed to it. It lowers only the rules whose `human_review` is `"agreed"`.
- If a choice comes up that the human must settle first, ask it with `aoni ask` (see Asking a human).
- Until the human agrees, **stop** and wait for them. After recording their decisions with `aoni agree`, run `aoni next`.

### `Asking`
- A question asked with `aoni ask` is open.
- **Stop**: show the human the question in the conversation and wait. Do not work on the change while it is in Asking.
- Once the human answers, record their words and then run `aoni next`. The change returns to the state it was in when the question was asked.
  ```sh
  echo '{"answer": "..."}' | aoni answer
  ```

### `Editing`
- Work on the change until its done-when holds, in commits that follow the agreed commit plan; when fixing commits already on the branch (from review or a failed check), follow Fixing commits. The edit hook checks each edit.
- If `findings` is present, the latest review sent the change back with `must` findings. Handle every `must` finding by its `id`:
  - Fix the code or commit so its `policy` holds, or
  - Dispute it if you disagree that the change violates `policy`, or if it is on a commit message that cannot be changed (see Fixing commits):
    ```sh
    echo '{"reason": "..."}' | aoni review --dispute <id>
    ```
    The next review keeps or withdraws it. A finding can be disputed only once; a finding listed with `"kept": true` was kept after a dispute and must be fixed, unless it is on a commit message that cannot be changed (then use `aoni ask`; see Fixing commits).
- If a review changes a recorded decision, such as the approach, raise it with `aoni ask` before making the fix (see Asking a human), even if the human already stated it in a thread. The answer is recorded as a decision alongside the Scoping decisions, and the pull request body states it.
- Commit, then declare the work done:
  ```sh
  aoni guard task
  ```
  It runs the checks this change requires, skipping any that need a failed one. Exit 0 moves the change to AgentReview; exit 1 sends the work back with the report on stderr. Fix the reported issues and run `aoni guard task` again. Failed runs count against a budget; once it is exceeded, the change moves to Stuck.
- Then run `aoni next`.

### `fix-pr` (Editing)
- If the pull request has commits after the branch head (for example, ones CI pushed), incorporate them into the branch first (for example, with `git pull`); otherwise the push of the fix is rejected.
- Fix the pull request on the branch:
  - Each run in `failures` (`workflow`, `url`) failed; inspect it (for example, with `gh run view --log-failed`) and fix its cause.
  - If `conflict` is present, the pull request conflicts with its base `conflict.base`; merge the base into the branch and resolve the conflict.
  - Each entry in `reviews` (`reviewer`, `body`) is a review requesting changes on the branch head or on a commit of the pull request after it; fix what the reviewer requested, and read the rest of each review on the pull request (for example, with `gh pr view --comments`).
- Any change to the tree voids the approval. Commit as an ordinary commit (never `fixup!`, `squash!`, or `git rebase` — the branch is already pushed), declare the work done with `aoni guard task` (the change goes through AgentReview again), and run `aoni next`.

### `review` (AgentReview)
- If a `fixup!` or `squash!` commit is on the branch, squash it before launching the reviewer (see Fixing commits); otherwise `aoni review` exits 1 and records nothing when the change would move straight to PR.
- Launch a separate reviewing agent that satisfies `requirements`, when given (such as the model or who the reviewer is).
- Give the reviewer `prompt` **verbatim as its entire prompt** — add nothing, reword nothing, and summarize nothing. (`prompt` already includes the branch, the policies marked for review, the `git diff` of the change, the severities and their fields, the findings of the latest review, and how to record them.)
- Let the reviewer run `aoni review` itself:
  ```sh
  echo '{"findings": [...]}' | aoni review
  ```
  Do not ask it to return findings to you, and do not run `aoni review` on its behalf.
- Once the reviewer finishes, run `aoni next`.

### `AgentReview` with `findings` and no action
- The review is recorded, and its `task`, `imo`, and `nit` findings await settlement. Settle every one by `id`:
  - Accept a `task` finding: add the task to the task source first, then run `aoni review --resolve <id> accepted`.
  - Accept an `imo` or `nit` finding: make and commit the change first (following Fixing commits), then run `aoni review --resolve <id> accepted`.
  - Decline: run `aoni review --resolve <id> declined`, only when you judge the finding unnecessary or it is on a commit message that cannot be changed (see Fixing commits).
  - An `imo` finding that would change a recorded decision has not been agreed on: do not implement it in AgentReview. Decline it, or, to leave it to the human, file it as a task and accept it.
  - To leave a `task` finding to the human, accept it: the task you file is where the human decides it, so the record does not read as your own judgment against it. Do not use `aoni ask`: it is refused in AgentReview.
- Squash any `fixup!` or `squash!` commits before resolving the last finding (see Fixing commits); if one remains when the change would move to PR, `aoni review --resolve` exits 1 and names it.
- Once none remain, the change moves to HumanReview, or to PR when the rules in `.shampoo/rules/` do not require human review of its files. aoni decides this, not you.
- Then run `aoni next`.

### `human-review` (HumanReview)
- No thread has been opened in this round yet. Follow `prompt` yourself: make and open the form it asks for, and guide the human through the change in it. `prompt` refers to `change`, `decisions`, and `findings` alongside it.
- Then relay the human's comments and reply to the threads as in `HumanReview` below.

### `HumanReview`
- The human reviews the diff from `change` (`from`, `to`) and comments line by line. `threads` lists the open threads, each with its `id`, `at`, and `entries`; `tasks` lists the threads to file.
- Relay what the human says in the conversation through `aoni answer`:
  - A comment on lines of the diff opens a thread:
    ```sh
    echo '{"answer": "...", "at": {"file": "...", "side": "new", "start": 1, "end": 1}}' | aoni answer
    ```
    `side` is `old` or `new`; `start` and `end` are the 1-based first and last line numbers.
  - An answer in an open thread: `{"answer": "...", "thread": <id>}`
  - The human resolves a thread: `{"answer": "...", "thread": <id>, "choice": "resolve"}`. Only the human may resolve a thread.
- Reply to every thread whose last entry is from the human:
  ```sh
  echo '{"stance": "agree", "grounds": "..."}' | aoni review --reply <thread>
  ```
  - `stance`: `agree` (what you will fix and how), `push-back` (based on the recorded decisions, the policies, the existing code, or trade-offs), or `ask` (when the comment's intent is unclear).
  - Classify the thread with `"severity"`: `must`, `imo`, `nit`, or `task`. With `must`, you may name the violated `"policy"`.
  - Add `"shift-right": true` when the thread started a design discussion that the recorded decisions do not cover.
  - The human may correct `severity`, `shift-right`, or `policy` in an answer or a resolution; relay those as well.
- Do not make fixes during the round; wait until the human resolves the threads. A commit that changes the tree ends the round once no thread is open, returning the change to Editing.
- For each thread in `tasks`: add the task to the task source first, then run `aoni review --resolve <thread> accepted`.
- Once every thread is resolved and every task is filed, the change returns to Editing if any thread needs a fix (your last reply in it was `agree`). Otherwise, it waits for approval.
- When the human approves in the conversation, run `aoni approve`. It is refused while any thread is open, while any task remains unfiled, or while a `fixup!` or `squash!` commit is on the branch (squash it first, which preserves the tree; see Fixing commits).
- If the human abandons the change, record it with `{"answer": "...", "choice": "abandon"}` through `aoni answer`.
- While waiting for the human, **stop**. Then run `aoni next`.

### `hand-to-human` (Stuck)
- The checks or reviews for the change exceeded their budget. `policies`, when given, names the policies of the `must` findings that did not converge.
- **Stop** and report that `branch` requires human intervention.
- Once the human decides, record their words through `aoni answer`:
  - Direction to continue: `{"answer": "..."}` returns the change to Editing.
  - Rescope: `{"answer": "...", "choice": "rescope"}` returns it to Scoping, where `aoni agree` records the new scope.
  - Abandon: `{"answer": "...", "choice": "abandon"}` ends it.
- Then run `aoni next`.

### `open-pr` (PR)
- The change is approved, and the branch head has not been pushed. Push `branch` to the remote and open a pull request if one does not already exist (`gh pr create`).
- Follow `prompt`: write the `decisions` into the pull request body in prose, in your own words, alongside what you write yourself.
- Then run `aoni next`.

### `wait` (PR)
- Run `aoni next --wait` in the background (optionally with `--timeout <duration>`) and wait for it to finish instead of polling, then follow the JSON it prints.
- If `aoni next --wait` fails because waiting for the checks exceeded `max-wait-minutes`, report it to the human.
- `aoni next --wait` keeps waiting while reviewers are awaited, so it returns with `reviewers` only when `--timeout` ran out: the checks have passed and the pull request is still waiting for each listed reviewer to approve the branch head or a commit of the pull request after it. This wait has no time limit; run `aoni next --wait` again.

### `merged` (Merged)
- aoni merged the pull request or found it already merged. Switch back to the default branch and `git pull`.
- The change is done: **stop**, or start the next change with a new branch.

### `review-workflow` (Merged)
- The change is an outlier on the process measures. `outliers` lists each as `{"change", "measure", "value", "limit"}`; `must-threads`, when given, lists the `must` findings caught only by a human; `effect`, when given, shows how the latest workflow review changed the measures.
- Switch back to the default branch, `git pull`, and create a branch for the fix (`git switch -c <branch>`).
- Look for the special cause in the process, such as how tasks are sliced, `.shampoo/policies/`, or `.shampoo/checks/`. For each `must` thread, add or clarify a check that would have caught it, clarify the policy that covers it, or add a policy when none covers it. For a policy, follow Writing a policy.
- Take the fix through the loop like any other change: run `aoni next`.

### `Abandoned`
- The human abandoned the change; there is nothing left to do on it. **Stop.**

## Asking a human

When a design choice is not settled by the agreed scope or the policies, do not decide it alone. Ask in Scoping or Editing:

```sh
echo '{"decision": "...", "alternatives": "...", "tradeoffs": "..."}' | aoni ask
```

- `decision`: what you propose
- `alternatives`: how else it could be done
- `tradeoffs`: what each costs

The change stays in Asking until the human answers (see `Asking`).

## Fixing commits

- **Before the branch is pushed** (no remote branch for `<branch>` yet), commit each fix to a commit already on the branch with `git commit --fixup=<commit>`, targeting the planned commit it belongs to. Squash before `aoni guard task`, before launching the reviewer, before resolving the last finding, and before `aoni approve`:
  ```sh
  git -c sequence.editor=: -c core.editor=: rebase -i --autosquash $(git merge-base HEAD <default-branch>)
  ```
  Use the branch's creation commit (`merge-base`), never `<default-branch>` itself: rebasing onto a moved default branch changes the tree and voids the review or approval. Before every rebase (autosquash or your own todo list), note `<head>` with `git rev-parse HEAD`. If a rebase stops, restore the branch with `git rebase --abort`. After it finishes, check the tree with `git diff --quiet <head> HEAD` (exits `0`); if the tree differs, restore the branch with `git reset --hard <head>` (everything is committed, so nothing is lost).
  - **Rebase with your own todo list:** write `<todo-file>`, an absolute path outside the work tree, from `git log --reverse --format='pick %h' $(git merge-base HEAD <default-branch>)..HEAD` (an omitted commit is dropped without warning), apply any number of these edits in one run, and rebase:
    - Fold a commit into another (any subject, anywhere on the branch): move its line to right after the other's and change `pick` to `fixup`. Do so for every `fixup!` commit on the branch: this rebase does not autosquash.
    - Change a commit's message: add `exec git commit --amend -F <message-file>` after its line, with `<message-file>` outside the work tree too (the commit-message hook runs on it; if it refuses the message, the rebase stops).
    ```sh
    git -c sequence.editor="cp <todo-file>" -c core.editor=: rebase -i $(git merge-base HEAD <default-branch>)
    ```
  - **Cases that use it:**
    - **If the autosquash stops on a conflict** (a later commit on the branch changed the same lines as the fix), run `git rebase --abort` (leaving the `fixup!` commit on `<head>`), then fold the `fixup!` commit into the latest commit on the branch that changed those lines. If that conflicts too, run `git rebase --abort`, then keep the fix as a commit of its own: leave its `pick` where it is and change its message to an ordinary one.
    - **If a finding is on the message of an unpushed commit** (`--fixup` keeps it as it is), change the message.
    - **If the commit-message hook refuses `fixup!`** (`git commit --fixup=<commit>` fails), never skip the hook (`--no-verify`). Commit the fix with an ordinary message and fold it.
- **Once the branch has been pushed**, commit fixes as ordinary commits. Never create `fixup!` or `squash!` commits and never rebase: aoni blocks moving to PR while one is on the branch, and rewriting pushed commits would require a force push.
  - **If a finding is on a commit message:**
    - If it is on the latest commit and that commit is not pushed itself, change its message: `git commit --amend -m "<message>"`.
    - Otherwise, the message cannot be changed. Decline an `imo`, `nit`, or `task` finding on it: `aoni review --resolve <id> declined`. Dispute a `must` finding with that reason: `echo '{"reason": "..."}' | aoni review --dispute <id>`. If the next review keeps it (`"kept": true`), ask the human with `aoni ask` how to go on (see Asking a human).

## Writing a policy

A policy is a design principle that no check can decide mechanically. It lives in `.shampoo/policies/<id>.toml`.

- **If a command can decide it from the files or the commits** (a banned call, a naming pattern, a size, a format), write a check with a rule, not a policy. A check costs no judgment and gives the same answer every time.
- **If an existing policy is about the same principle** and was missed or read in two ways, change that policy. Add a policy only for a principle that none covers: two policies on one principle let the author follow one and the reviewer judge by the other.

Name the file `<id>.toml`, using words of lowercase letters and digits joined by single hyphens (such as `dead-code`). Findings and the project's records name the policy by `<id>`.

```toml
text = "..."
example = "..."
review = true
```

- `text` (required): the principle.
- `example` (optional): shown after `text`.
- `review` (optional boolean): with `review = true`, the policy is given to the reviewer in AgentReview, whose `must` findings can name only such a policy. Without it, the policy guides only the agent that writes the code.

Every policy, marked or not, is given to the agent that writes the code at session start, so each one costs context in every session.

Write `text` so the agent that writes the code and the reviewer that judges it read it the same way — a `must` finding stops the change until it is fixed:

- State one general principle. Do not describe the single file or incident that led to it (naming one file or incident catches only that one); put that case in `example` instead.
- Say what must hold in the code, not how to feel about it, and how a violation is recognized in a diff.
- Say where the principle stops, so cases that look alike but are fine are not reported.
- Use no words of degree (such as "clean", "appropriate", "too long", or "where possible") without stating what decides them.
- When giving `example`, show the violation beside the wanted form in the project's language, as short as it can be. Do not rely on an example alone: without the principle in `text`, the reader does not know which part of it matters.

| Weak | Better |
|---|---|
| Handle errors appropriately. | Every error is handled or returned: none is ignored or only logged. Handled means that the caller gets what it was promised in spite of the error. An error that cannot happen by construction needs no handling, and the code says why. |

Take a change to a policy through the loop like any other change: run `aoni next`. A human always reviews a change under `.shampoo/`.
