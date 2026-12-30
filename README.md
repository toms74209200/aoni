# aoni

> よぐきたねし

A software factory that sits between humans out of the loop (HOOTL) and humans in the loop (HITL), for ordinary organizations where HOOTL alone is too extreme. Coding agents work on their own where they can, and stop where a person should decide.

## How It Works

```mermaid
stateDiagram-v2
    [*] --> Scoping: change started
    Scoping --> Editing: scope agreed (human)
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

- **Agreement before editing**: A gap easily opens between what a human asks for and what an agent builds, so scope, approach and what counts as done are agreed before editing starts. When an undecided design choice comes up, the agent stops and asks instead of deciding alone and pushing the debate into review.
- **Human code review before the pull request**: Agent review always comes first. Then, when the diff and the project's rules call for it, a human reviews the diff line by line, and the authoring agent answers every comment with a stance (agree, push back, or ask) and its grounds. Only the human resolves a thread.
- **Approval bound to the tree**: Approval is recorded against the tree of the branch head. Any later change voids it and is reviewed again as an interdiff. After approval, aoni does not stop for a human again: the PR merges once CI passes and every reviewer requested on it has approved.
- **Bounded retries**: As in [shampoo](https://github.com/toms74209200/shampoo), check failures and non-converging reviews are counted against budgets; exceeding a budget stops the work and hands it to a human.

## What aoni is not

- **An agent runner**: aoni starts no sessions and prepares no worktrees. The agent the project already runs calls aoni from its skills and hooks.
- **A team of agents**: aoni adds no planner, coder or reviewer roles.
- **A process template**: the organization decides task size, PR size and the definition of done. aoni does not set them.
- **A review tool**: how the change is shown to the human in review is the project's choice. aoni neither builds nor serves it.

## Prerequisites

- `git` (a GitHub repository with GitHub Actions)
- GitHub CLI (`gh`), authenticated
- Linux (`x86_64`, `aarch64`) or macOS (Apple silicon)

## Installation

```bash
curl -fsSL https://raw.githubusercontent.com/toms74209200/aoni/master/install.sh | bash
```

This installs the binary to `~/.local/bin/aoni` and the skills from the same release to `~/.claude/skills/` (set `INSTALL_DIR` and `SKILLS_DIR` to change the directories). It overwrites only the skills aoni installs. To build from source instead, run `go install github.com/toms74209200/aoni@latest`, with a C compiler installed: a binary built without one keeps no telemetry.

Make sure `aoni` is on your `PATH`.

## Usage

Run `/aoni-init` to set aoni up in a repository: the agent inspects the repository's conventions, writes `.shampoo/` with `aoni init`, wires the hooks and opens the setup pull request.

Run `/aoni-start` in a repository with `.shampoo/`.

The agent follows the skill and drives the change through `aoni next`: it agrees on the scope with you, asks when a design choice is not agreed, has the change reviewed by another agent and then by you, and opens the pull request once the change is approved. aoni merges it when its checks pass. It stops and waits for you in Scoping, Asking, Stuck and HumanReview only.

Run `/aoni-telemetry` to ask what the records of the past changes tell: where the policies have holes, where work waits, where tokens go, which checks earn their cost, and whether a change to the process helped. The agent answers from `aoni telemetry`, says what the records leave open, and proposes what to change. The queries need `jq`.

## Documentation

- [Design Document](docs/design.md)
- [Technical Requirements](docs/requirements.md)

## License

[MIT License](LICENSE)

## Author

[toms74209200](https://github.com/toms74209200)
