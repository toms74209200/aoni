# aoni: A Software Factory with Humans in the Loop — Design Doc

> よぐきたねし

- Status: Draft
- Created: 2026-12-13
- Name: `aoni`

## 1. Overview

aoni is a CLI for running a development workflow with coding agents and humans together. Humans set the scope of the work, answer questions that come up during it, and review the code before it is merged. Every other step is carried out by the agent without waiting for a human.

The target is business product development. What needs deciding is agreed with a human before and during the work, so that code review becomes the place to check that the code does what was agreed.

## 2. Background and Scope

### 2.1 Problem

When coding agents are given implementation work, human involvement tends toward one of two extremes.

- **A human directs every step.** Progress is visible only when the human goes to look. Check and review criteria live in the human's memory.
- **Humans are taken out of the loop (Humans out of the Loop, HOOTL).** Agents alone carry the work from implementation to merge. This works where the specification is clear and almost no human judgment is needed.

Business products have properties that rule out HOOTL as a premise.

- Requirements are ambiguous, and humans decide what to build.
- Development happens on an existing codebase.
- Humans are accountable for the code that ships.

A further problem is decisions drifting later (shift right). When design discussion starts only at the pull request, rework is extensive and discussions are slow to converge.

### 2.2 Existing Alternatives

- **HOOTL software factories** (e.g. [shampoo](https://github.com/toms74209200/shampoo)): determine the workflow's state, run checks through hooks, bound convergence with budgets, and have agents review each other. Questions to humans are asynchronous, and merges happen automatically without waiting for approval. aoni inherits these mechanisms and adds human gates.
- **Human review on the pull request**: decisions drift back to the pull request. Humans read large diffs written by an agent without knowing how they came about.

### 2.3 Approach

Shift left is the axis of the design. What needs deciding is agreed between humans and agents before and during the work. The idea of mobbing, where humans and agents share decisions continuously, is applied to the whole workflow. Code review becomes the place to confirm that what was agreed is implemented as agreed.

## 3. Goals and Non-Goals

### 3.1 Goals

- Limit where humans decide to four places: agreeing on scope, questions during the work, decisions when a budget is exceeded, and code review. Everywhere else, the agent does not wait for a human.
- When a design decision has not been agreed, the agent never makes it alone.
- All merged code has been reviewed and approved by a human.
- In code review, the agent does not simply give in to human comments; it argues its case with grounds.
- Findings that only humans caught are tallied and fed back into checks and policies.
- What the workflow costs and what it catches can be analyzed across people and machines, so that an organization can see what to improve.

### 3.2 Non-Goals

- **An agent runner**: aoni does not start sessions, prepare worktrees or sandboxes, or move from task to task. The agent the project already runs calls aoni from its skills and hooks.
- **Division of roles across multiple agents**: aoni does not organize agents by role.
- **Task and pull request size, and the definition of done**: these belong to people and organizations. aoni takes no part in them.
- **The form of HumanReview**: how the change is shown to the human — as a diff viewer, a generated HTML page, a Claude artifact, a Claude project or anything else — is the project's choice. aoni neither builds nor serves it.
- **Judging the numbers**: aoni does not judge them; it records and hands out what it measured. What is too slow, too costly or worth changing is the organization's to decide.

## 4. Design

### 4.1 Architecture

aoni is a CLI that holds the state and the telemetry of each change. The agent (Claude Code or similar) calls it through skills and hooks.

- **CLI**: determines the current state from the ledger and git, and tells the agent what to do next. It enforces human gates and checks through hooks.
- **Ledger**: records kept under `.git`. It holds the state, decisions, review rounds and threads, and budget consumption.
- **Telemetry**: the records of what aoni measured, kept for analysis (4.8). The state of a change is never determined from it.

### 4.2 Terminology

| Term | Meaning |
| --- | --- |
| Change | The unit that receives review. One branch = one pull request. The state machine runs once per change |
| Authoring agent | The agent that wrote the code of the change |
| Reviewer | The subagent that performs AgentReview. One that did not write the change's code is used |
| Check | A rule that can be decided mechanically, such as lint or tests. Run by hooks |
| Policy | A design principle that cannot be decided mechanically. The viewpoint of AgentReview |
| Decision | What was agreed with a human in Scoping or Asking. Recorded in the ledger |
| Budget | A limit, such as the number of check failures or of non-converging reviews. Exceeding it sends the change to Stuck. shampoo's budgets are inherited, except the budget for questions to humans (Asking stops until answered) |
| Finding kinds | must (violates a criterion; work cannot proceed until fixed), task (work outside this change), imo (opinion), nit (small fix) |

### 4.3 State Machine

The state machine runs once per change. How many changes one task becomes is decided in Scoping. Humans stop work in Scoping, Asking, Stuck and HumanReview only.

```mermaid
stateDiagram-v2
    [*] --> Scoping: change started
    Scoping --> Editing: scope agreed (G1)
    Scoping --> Asking: question
    Editing --> Asking: undecided design choice
    Asking --> Scoping: answered
    Asking --> Editing: answered
    Editing --> Editing: edit checks
    Editing --> AgentReview: done / task checks
    AgentReview --> Editing: must findings
    AgentReview --> HumanReview: no must findings, human review required
    AgentReview --> PR: no must findings, human review not required
    Editing --> Stuck: budget exceeded
    AgentReview --> Stuck: must findings do not converge
    Stuck --> Editing: human gives direction
    Stuck --> Scoping: human rescopes
    Stuck --> [*]: abandoned
    HumanReview --> Editing: threads call for changes
    HumanReview --> PR: approved
    HumanReview --> [*]: abandoned
    PR --> Editing: CI fails / conflicts / a requested reviewer requests changes
    PR --> Merged: auto-merge
    Merged --> [*]
```

Send-backs from AgentReview, HumanReview and PR all return to Editing. In Editing, checks run on every edit, and run again together when the agent declares the work done.

| State | Who acts | What happens | Exit condition |
| --- | --- | --- | --- |
| Scoping | Agent → human | The agent investigates and proposes scope, done-when, approach and commit plan, giving the reasons for the scope and approach, and which alternatives it considered and why it rejected them, then discusses them with a human until agreed. A small on-the-spot request takes one round trip | Human approval (G1). What was agreed is recorded as decisions |
| Asking | Human | Answer a design question that was not agreed in Scoping. Work stops until it is answered | An answer, recorded as a decision; return to the previous state |
| Editing | Agent | Implement, committing as in the commit plan; a fix made during review is a `fixup!` commit, squashed with `git rebase --autosquash` before approval, so the history reads as if the change had been made that way from the start. Hooks run checks on every edit, and again together when the agent declares the work done | The agent declares the work done and the checks pass |
| AgentReview | Subagent | A subagent that did not write the code reviews it against the policies. must findings send it back to Editing | No must findings, and imo and nit findings settled. HumanReview if the change requires human review (4.7), otherwise PR with the approval recorded as in HumanReview |
| Stuck | Human | A budget is exceeded, so a human decides: give direction and return to Editing, rescope in Scoping, or abandon | The human's decision |
| HumanReview | Human ⇄ authoring agent | Discuss the diff line by line (4.5) | The human resolves every thread. Editing if anything is to be fixed, otherwise approval and PR. Can also be abandoned |
| PR | CI, requested reviewers | Push, open a pull request and wait for CI and for the reviewers requested on it | Auto-merge when CI passes and every requested reviewer has approved the head. Editing if the code changes to fix a failure, a conflict or what a requested reviewer asked for |
| Merged | ― | Done | ― |

### 4.4 Invariants

1. **The authoring agent does not decide what has not been agreed.** When a design decision not agreed in Scoping comes up during Editing, the agent enters Asking and stops. What counts as a decision is whatever the policies do not settle.
2. **Decisions are recorded.** What is agreed in Scoping and Asking is kept in the ledger as decisions. HumanReview shows them beside the change.
3. **Approval is bound to a tree hash.** On approval, the hash of the tree of the branch head is recorded. Approval comes from HumanReview, or from AgentReview when the change does not require human review (4.7). Any change to that tree voids the approval (invariant 4); a rewrite of history that leaves the tree unchanged, such as an autosquash, preserves the approval.
   - **What enforces it.** aoni reads the state from the tree of the branch head at every command, not from a hook. Whatever moves that tree away from the approved one — a commit, or a pull of one pushed from elsewhere — sends the change back to Editing, its approval void, until the tree is the approved one again.
   - **Outside the approval.** A change in the index or the working tree that is not committed is not in the approval, and is not pushed on approval.
   - **A fix after the push.** A fix for CI, a conflict or a requested reviewer is an ordinary commit: a `fixup!` or `squash!` commit blocks approval until it is autosquashed, and an autosquash after the push would need a force push. The fix goes through AgentReview again, as invariant 4 says.
4. **Any change after approval voids the approval.** If the code changes to fix CI, resolve a conflict or answer a requested reviewer, the change goes back through AgentReview, where aoni decides again from its new diff whether it requires human review; in HumanReview only the interdiff from the last approved tree is shown. A rebase that changes nothing does not need another review.
5. **Humans stop work in four places only.** Scoping (G1), Asking, Stuck and HumanReview, which a change enters only when it requires human review (4.7). Everywhere else, the agent goes on without waiting for a human. Waiting in PR for the reviewers requested on the pull request is not a fifth: they review outside the change's lifecycle, as the project's GitHub settings specify, and aoni waits for their verdict as it waits for CI.
6. **Merging is automatic.** The code has already been reviewed in HumanReview, or needs no human review by the rules (4.7), so the pull request is merged automatically once CI passes and every reviewer requested on it has approved its head. Who is requested, and when, is set by the project's GitHub settings (CODEOWNERS, automatic assignment), not aoni's; a pull request with no reviewer requested waits for CI alone.
7. **AgentReview always comes before HumanReview.** Code that no agent has reviewed is never shown to a human.
8. **Whether a change requires human review is decided by aoni from its diff and the rules, never by the agent.** The agent takes part only through a decision agreed at G1, which can lower only what the rules allow.

### 4.5 HumanReview

In HumanReview, the authoring agent shows the change to the human in the form the project chooses (4.6), and the two discuss it. The human is not asked to write in any particular form; structuring is done on the agent's side.

#### What the Human Sees

Whatever the form, the human sees:

- The change; from the second round on, only the interdiff from the previous round.
- AgentReview findings and how they were settled.
- The decisions recorded in Scoping and Asking.

#### How a Thread Proceeds

1. The human comments on the change, in free form, without choosing a kind.
2. The authoring agent replies. A reply takes exactly one stance, with grounds:
    - Agree: what will be fixed and how.
    - Push back: grounded in the recorded decisions, the policies, existing code, or trade-offs.
    - Ask: when the comment's intent is unclear.
3. The CLI rejects a reply without a stance and grounds. A reply that only says "understood" is not possible.
4. The human answers and the discussion continues in the thread. Only the human can resolve a thread.
5. Once every thread is resolved, the change moves on. If any thread concluded that something is to be fixed, the change returns to Editing with all those fixes together. Otherwise the human approves and it moves to PR.

#### Classification and Measurement

- The agent classifies each thread's conclusion as must, imo, nit or task and writes it to the ledger. The human sees the classification ("read as must") and can correct it.
- Threads classified as task become issues.
- must findings that AgentReview missed and only a human caught are tallied. They are candidates for new checks (lint, ast-grep) and policies.
- A thread where a design discussion not covered by the recorded decisions started is marked as shift right. The count is material for improving how Scoping is run.

### 4.6 The Form of HumanReview

The project chooses in its HumanReview settings how the change is shown to the human: a diff viewer such as difit, a generated HTML page, a Claude artifact, a Claude project, or anything else. aoni does not know the form. When the change enters HumanReview, `aoni next` gives the agent its instruction, built from those settings and the change: its decisions, its findings and the range to show. The agent makes and opens the form, and guides the human through it. Whatever the form, the human's words reach the ledger as threads through the same commands.

### 4.7 Review Requirement

A team states in its rules (`.shampoo/rules/<rule>.toml`) which changes a human must review. A rule's `paths` are the files the rule concerns: its check runs when one of them changes, and its `human_review` applies to them while its check finds the rule applies.

| human_review | Meaning |
| --- | --- |
| always | A human reviews the file. No agreement skips it |
| agreed | A human reviews the file, unless skipping was agreed at G1 |
| never | No human review |

```toml
# .shampoo/rules/dependency-updates.toml
rule = "Patch and minor dependency updates need no human review."
check = "dependency-bump"
paths = ["go.mod", "go.sum"]
human_review = "never"
judge = { exit = { 0 = "applies", 1 = "not-applies", other = "workflow-failure" } }
```

The check `dependency-bump` reads the lock file's diff and exits 1 on a major bump, so a rule can distinguish what paths alone cannot.

- **Decided from the diff.** When the change leaves AgentReview, aoni decides the requirement as a pure function of the diff and the checks' outcomes. A file's requirement is the strictest `human_review` among the rules that concern it and apply; a file that no such rule concerns counts as `always`. The change's requirement is the strictest among its files.
- **Decided again on every pass.** The requirement is not kept as state. A dependency update that needs no review becomes one that does the moment the agent edits source code to adapt to it, even after approval, since invariant 4 sends the change back through AgentReview.
- **Agreement at G1.** `aoni agree` may record that human review is skipped. It lowers `agreed` to `never` and never lowers `always`; at the end of AgentReview, the diff decides regardless of what was agreed.
- **Rules guard themselves.** Changes to the rules, the checks and CI (`.shampoo/**`, `.github/**`) are `always`, so nothing loosens what is checked without a human.
- **Measured.** When a change is merged, aoni records with its measures how it was approved: by a human, or with HumanReview skipped under the rules it names. The ratio of skipped changes, and the reverts and follow-up fixes for them, are read from these records. Whether a change skipped HumanReview is telemetry, not history: its commits carry no mark of it. For a later audit, the pull request keeps the decisions and the approval beside the diff, written in prose for its reader, so a skipped change leaves the same page as any other.

### 4.8 Telemetry

The purpose of telemetry is analysis. The questions it is to answer are where the policies have holes, where work waits, where tokens go, which checks earn their cost, and whether a change to the process helped.

- A telemetry record states something that has happened, and never changes. The same record received twice counts once.
- People, agents and CI each record independently; none waits for another. Everyone who holds the same records reads the same result, whatever order the records arrived in. It is not promised that everyone holds the latest records at every moment.
- Records about the same change can be put together, wherever each was made.
- Sharing telemetry is the project's choice and is off by default. Whoever can read the repository can read what is shared.
- Shared telemetry holds only counts, times, classifications, and the names of what they are about, such as a change, a policy, a rule or a check. It never holds what people said, neither the conversation nor a summary of it. What is learned from a conversation reaches others as a change to a check or a policy, which is reviewed like any other change.
- Old records are archived, not lost.

## 5. Alternatives Considered

| Alternative | Adopted | Reason |
| --- | --- | --- |
| Build aoni as an agent runner | No | Conversation with humans already happens inside the agent's own session. Being called from the existing agent's skills and hooks is enough |
| Make questions to humans asynchronous (open an issue and keep working) | No | Undecided choices enter the code and are argued over for the first time in review |
| Have humans write comments as must / task / imo / nit | No | Too much burden on humans. The agent classifies them, and the human can correct the classification |
| Have the agent decide which changes skip human review | No | The agent that wrote the change would judge its own risk. The rules and the diff decide instead (4.7) |
| Skip AgentReview and have only humans review | No | Code no agent has reviewed is low in quality and wastes human time |
| Have humans review on the pull request in place of HumanReview | No | Decisions drift to after the code is written. With approval placed before the pull request, merging can be automated. Any reviewers a project requests on the pull request provide an additional review outside the change's lifecycle (invariant 6) |
| Share the database file itself | No | Two copies written independently cannot be merged by git |
| Collect the records in an issue or a pull request | No | These are not a place to store records, and concurrent writes can lose some |
| Share an AI-written summary of the conversations | No | A summary loses information, and nothing guarantees that it holds nothing sensitive |

## 6. Open Questions

None at present.
