---
name: aoni-start
description: >-
  Runbook for driving a change through `aoni next` in a repository with `.shampoo/`.
  Covers every state (`Scoping`, `Asking`, `Editing`, `AgentReview`, `HumanReview`,
  `Stuck`, `PR`, `Merged`, `Abandoned`) and every `aoni next` action (`review`, `human-review`, `hand-to-human`,
  `open-pr`, `wait`, `fix-pr`, `continue`, `merged`, `review-workflow`),
  with the commands of each state: `aoni agree`, `aoni ask`/`aoni answer`, `aoni guard task`,
  `aoni review` (`--resolve`, `--dispute`, `--reply`) and `aoni approve`.
  Load at session start, when asked to start or continue a change, after context
  compaction, or whenever these instructions are not in context before acting on
  `aoni next` or `aoni` hook output.
---

# Working with aoni

Drive each change through `aoni next`. A change is one branch.

1. Run `aoni next` and read the JSON object it prints: its `state`, and its `action` when it gives one.
2. Perform the exact procedure below for that state and action.
3. Run `aoni next` again, repeating until a section below tells you to **stop**.

## Rules of the loop

- **Do not track state or skip ahead.** aoni derives the state from its ledger and git each time. Never open a PR, merge, or launch a review unless `aoni next` returned that action. aoni merges the PR itself.
- **Humans stop the work in four places only:** Scoping, Asking, Stuck and HumanReview. Everywhere else, go on without waiting.
- **Relay the human; never speak for them.** `aoni agree`, `aoni answer` and `aoni approve` record the human's words. Run them only once the human has said so in the conversation.
- **Do not decide what has not been agreed.** A design choice that neither the agreed scope nor the policies settle goes to `aoni ask`.
- **Commit before you declare the work done.** Only the tree of the branch head is reviewed and approved; what is not committed is not.
- **Read the exit code.** Every command prints its result for you on stdout as JSON (or nothing) and explanations on stderr.
  - `0`: done.
  - `1`: your work, your input, or the place you run in is wrong (for example, the wrong state, or the default branch). Read stderr, fix it, and run again.
  - Anything else: aoni or a check itself failed. Do not guess; report stderr to the human.
- **Recover after compaction.** If the conversation was compacted, or the policies or this runbook are no longer in context, re-read this skill, run `aoni policies`, and run `aoni next`.

## Hooks

The project's agent hooks call aoni:

- `aoni hook edit` after every tool call (Claude Code's `PostToolUse`). It runs `aoni guard edit`.
- `aoni hook task` when you stop (Claude Code's `Stop`). It runs `aoni guard task`.
- `aoni policies --json` at session start (Claude Code's `SessionStart`).

A hook always exits 0 and prints `{"code", "report", ...}`, where `code` is the exit code the guard would have had and `report` its stderr.

- `"decision": "block"` with a `reason`: act on the `reason`. On a violation, fix what it names. On a pass of `aoni hook task`, the change has moved to AgentReview: run `aoni next`.
- `"systemMessage"`: shown to the human, not to you; it does not block. It tells of a misbehaving check, aoni's own failure, a move to Stuck, or a stop where no check runs (outside Editing).

## States and actions from `aoni next`

`aoni next` exits 1 on the default branch and on a detached HEAD: there is no change there. To start one, create a branch for it from the default branch (`git switch -c <branch>`); a branch with no recorded change is in Scoping.

### `Scoping`
- Agree with the human on the scope, the done-when, the approach and the commit plan (G1).
- Once the human agrees, record their decisions:
  ```sh
  echo '{"scope": "...", "done_when": ["..."], "approach": "...", "commit_plan": ["..."]}' | aoni agree
  ```
  - Every decision is required and not empty; `done_when` and `commit_plan` are lists of strings.
  - Add `"skip_human_review": true` only when the human agreed to it. It lowers only the rules whose `human_review` is `"agreed"`.
- If a choice comes up that the human must settle first, ask it with `aoni ask` (see Asking a human).
- Until the human agrees, **stop** and wait for them. Then run `aoni next`.

### `Asking`
- A question asked with `aoni ask` is open.
- **Stop**: show the human the question in the conversation and wait. Do no work on the change while it is in Asking.
- Once the human answers, record their words, then run `aoni next`. The change returns to the state it was asked from.
  ```sh
  echo '{"answer": "..."}' | aoni answer
  ```

### `Editing`
- Work on the change until its done-when holds, in commits that follow the agreed commit plan. The edit hook checks each edit.
- If `findings` is present, the latest review sent the change back with must findings. Handle every `must` finding by its `id`:
  - Fix the code or commit so that its `policy` holds, or
  - Dispute it, if you read the policy otherwise:
    ```sh
    echo '{"reason": "..."}' | aoni review --dispute <id>
    ```
    The next review keeps or withdraws it. A finding is disputed once. A finding listed with `"kept": true` was kept after a dispute: fix it.
- If a review changes a recorded decision, such as the approach, ask it again with `aoni ask` before the fix (see Asking a human), even when the human already said it in a thread. The answer is recorded as a decision beside those of Scoping, and the summary of the pull request shows it.
- Commit, then declare the work done:
  ```sh
  aoni guard task
  ```
  It runs every check. Exit 0 moves the change to AgentReview; exit 1 sends the work back with the report on stderr. Fix it and run it again. Failed runs are counted against a budget, past which the change moves to Stuck.
- Then run `aoni next`.

### `continue` (Editing)
- A commit was pushed to the pull request after the branch head. Take it into the branch (for example, `git pull`), then run `aoni next`.
- If the tree is the approved one, the change is in PR again. Otherwise it stays in Editing: declare the work done with `aoni guard task`.

### `fix-pr` (Editing)
- Fix the pull request on the branch:
  - Each run in `failures` (`workflow`, `url`) failed; inspect it (for example, `gh run view --log-failed`) and fix its cause.
  - With `conflict`, the pull request conflicts with its base `conflict.base`; take the base into the branch and resolve the conflict.
  - Each entry of `reviews` (`reviewer`, `body`) requested changes on the head; fix what the reviewer requested, and read the rest of each review on the pull request (for example, `gh pr view --comments`).
- Any change to the tree voids the approval. Commit, declare the work done with `aoni guard task` (it goes through AgentReview again), and run `aoni next`.

### `review` (AgentReview)
- Launch a separate reviewing agent that satisfies `requirements`, when given (such as the model or who the reviewer is).
- Give the reviewer `prompt` **verbatim as its entire prompt**: add nothing, reword nothing, summarize nothing. It already holds the branch, the policies marked for review, the `git diff` of the change, the severities and their fields, the findings of the latest review, and how to record them.
- Let the reviewer run `aoni review` itself:
  ```sh
  echo '{"findings": [...]}' | aoni review
  ```
  Do not ask it to return findings to you, and do not run `aoni review` on its behalf.
- Once the reviewer finishes, run `aoni next`.

### `AgentReview` with `findings` and no action
- The review is recorded, and its `task`, `imo` and `nit` findings await settlement. Settle every one by `id`:
  - Accept a `task` finding: add the task to the task source first, then run `aoni review --resolve <id> accepted`.
  - Accept an `imo` or `nit` finding: make and commit the change first, then run `aoni review --resolve <id> accepted`.
  - Decline: run `aoni review --resolve <id> declined`, only when you judge the finding unneeded.
  - An `imo` finding that would change a recorded decision is a decision not agreed: do not make it in AgentReview. Decline it, or, to leave it to the human, file it as a task and accept it.
  - To leave a `task` finding to the human, accept it: the task you file is where the human decides it, so the record does not read as your own judgment against it. Do not use `aoni ask`: it is refused in AgentReview.
- `aoni review --resolve` exits 1 and names the commit while a `fixup!` or `squash!` commit is on the branch and the change would move to PR; squash it with `git rebase --autosquash`.
- Once none is left, the change moves to HumanReview, or to PR when the rules of `.shampoo/rules/` do not require human review of its files. aoni decides this, not you.
- Then run `aoni next`.

### `human-review` (HumanReview)
- No thread of the round has been opened yet. Follow `prompt` yourself: make and open the form it asks for, and guide the human through the change in it. It refers to `change`, `decisions` and `findings` beside it.
- Then relay the human's comments and answer the threads as in `HumanReview` below.

### `HumanReview`
- The human reviews the diff from `change` (`from`, `to`) and comments line by line. `threads` lists the open threads, each with its `id`, `at` and `entries`; `tasks` lists the threads to file.
- Relay what the human says in the conversation through `aoni answer`:
  - A comment on lines of the diff opens a thread:
    ```sh
    echo '{"answer": "...", "at": {"file": "...", "side": "new", "start": 1, "end": 1}}' | aoni answer
    ```
    `side` is `old` or `new`; `start` and `end` are the first and last lines, from 1.
  - An answer in an open thread: `{"answer": "...", "thread": <id>}`
  - The human resolves a thread: `{"answer": "...", "thread": <id>, "choice": "resolve"}`. Only the human resolves a thread.
- Reply to every thread whose last entry is the human's:
  ```sh
  echo '{"stance": "agree", "grounds": "..."}' | aoni review --reply <thread>
  ```
  - `stance`: `agree` (what you will fix and how), `push-back` (on the recorded decisions, the policies, the existing code or trade-offs), or `ask` (when the comment's intent cannot be read).
  - Classify the thread with `"severity"`: `must`, `imo`, `nit` or `task`. With `must`, you may name the broken `"policy"`.
  - Add `"shift-right": true` when the thread started a design discussion that the recorded decisions do not cover.
  - The human may correct `severity`, `shift-right` or `policy` in an answer or a resolution; relay those as well.
- Do not fix during the round: fix after the human resolves the threads. A commit that changes the tree ends the round once no thread is open, and the change returns to Editing.
- For each thread in `tasks`: add the task to the task source first, then run `aoni review --resolve <thread> accepted`.
- Once every thread is resolved and every task filed, the change returns to Editing when a thread is to be fixed (your last reply in it agreed). Otherwise it waits for the approval.
- When the human approves in the conversation, run `aoni approve`. It is refused while a thread is open, while a task is not filed, and while a `fixup!` or `squash!` commit is on the branch (squash it with `git rebase --autosquash`, which keeps the tree).
- If the human abandons the change, record it with `{"answer": "...", "choice": "abandon"}` through `aoni answer`.
- While waiting for the human, **stop**. Then run `aoni next`.

### `hand-to-human` (Stuck)
- The checks or the reviews of the change ran over their budget. `policies`, when given, names the policies of the must findings that did not converge.
- **Stop** and report that `branch` needs a human.
- Once the human decides, record their words through `aoni answer`:
  - Direction to go on: `{"answer": "..."}` returns the change to Editing.
  - Rescope: `{"answer": "...", "choice": "rescope"}` returns it to Scoping, where `aoni agree` records the new scope.
  - Abandon: `{"answer": "...", "choice": "abandon"}` ends it.
- Then run `aoni next`.

### `open-pr` (PR)
- The change is approved, and the branch head is not pushed. Push `branch` and open a pull request if there is none (`gh pr create`).
- Put `summary` in the pull request body unchanged, beside what you write yourself.
- Then run `aoni next`.

### `wait` (PR)
- Wait for the pull request's workflows to finish, or for GitHub to find whether it conflicts, without tight polling (for example, `gh run watch` or spaced checks matching CI duration), then run `aoni next`.
- If `aoni next` fails because the checks waited longer than `max-wait-minutes`, report it to the human.
- With `reviewers`, the checks passed and the pull request waits for each of them to approve its head. This wait has no time limit; wait without tight polling, then run `aoni next`.

### `merged` (Merged)
- aoni merged the pull request, or found it merged. Switch back to the default branch and `git pull`.
- The change is done: **stop**, or start the next change with a new branch.

### `review-workflow` (Merged)
- The change is an outlier on the measures of the process. `outliers` lists each as `{"change", "measure", "value", "limit"}`; `must-threads`, when given, lists the must findings only a human caught; `effect`, when given, shows how the latest workflow review changed the measures.
- Switch back to the default branch, `git pull`, and create a branch for the fix (`git switch -c <branch>`).
- Look for the special cause in the process, such as how the tasks are cut, `.shampoo/policies/` or `.shampoo/checks/`. For each must thread, add or clarify a check that would have caught it, or the policy it names.
- Take the fix through the loop as a change like any other: run `aoni next`.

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
