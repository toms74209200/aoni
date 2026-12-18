# aoni

> よぐきたねし — welcome, you made it.

A software factory that keeps coding agents and humans in the loop together (HITL), at just the right temperature.

aoni is named after a lamp-lit mountain hot spring whose open-air bath runs at about 38°C: not too hot, not too cold, the kind you can stay in for a long time. aoni aims for the same balance between automation and people: agents work on their own where they can, and stop where a person should decide.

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
    AgentReview --> HumanReview: no must findings
    Editing --> Stuck: budget exceeded
    AgentReview --> Stuck: must findings do not converge
    Stuck --> Editing: human gives direction
    Stuck --> Scoping: human rescopes
    HumanReview --> Editing: threads call for changes
    HumanReview --> Committing: approved (human)
    Committing --> PR: commits pushed
    PR --> Editing: CI fails / conflicts
    PR --> Merged: auto-merge
    Merged --> [*]
```

- **Shift left**: Scope, approach and done-when are agreed with a human before editing starts. A design choice that was not agreed stops the agent and asks, instead of being decided alone and argued over in review.
- **Human code review before commit**: Agent review always comes first. Then a human reviews the diff line by line, and the authoring agent answers every comment with a stance (agree, push back, or ask) and its grounds. Only the human resolves a thread.
- **Approval bound to the tree**: Approval is recorded against the hash of the working tree. Any later change voids it and is reviewed again as an interdiff. Once approved, commits, the PR and the merge go on without a human.
- **Bounded retries**: As in [shampoo](https://github.com/toms74209200/shampoo), check failures and non-converging reviews are counted against budgets; running out stops the work and hands it to a human.

## What aoni is not

- **An agent runner**: aoni starts no sessions and prepares no worktrees. The agent the project already runs calls aoni from its skills and hooks.
- **A team of agents**: aoni adds no planner, coder or reviewer roles.
- **A process template**: task size, PR size and the definition of done belong to the people and the organization.
- **A visual review tool**: aoni centres on code review. A review screen is pluggable; aoni ships with no domain-specific visualizations.

## Prerequisites

- `git` (a GitHub repository with GitHub Actions)
- GitHub CLI (`gh`), authenticated
- Linux (`x86_64`, `aarch64`) or macOS (Apple silicon)
- Node.js, when [difit](https://github.com/yoshiko-pg/difit) is chosen as the review screen

## Installation

```bash
curl -fsSL https://raw.githubusercontent.com/toms74209200/aoni/master/install.sh | bash
```

This installs the binary to `~/.local/bin/aoni` and the skills of the same release to `~/.claude/skills/` (set `INSTALL_DIR` and `SKILLS_DIR` to change the directories). It overwrites only the skills aoni installs. To build from source instead, run `go install github.com/toms74209200/aoni@latest`.

Make sure `aoni` is on your `PATH`. Once `aoni init` is released, run it in each repository.

## Usage

Run `/aoni-init` to set aoni up in a repository: the agent inspects its conventions, writes `.shampoo/` with `aoni init`, wires the hooks and opens the setup pull request.

Run `/aoni-start` in a repository with `.shampoo/`.

The agent follows the skill and drives the change through `aoni next`: it agrees the scope with you, asks when a design choice is not agreed, has the change reviewed by another agent and then by you, and opens the pull request once the change is approved. aoni merges it when its checks pass. It stops and waits for you in Scoping, Asking, Stuck and HumanReview only.

## Documentation

- [Design Document](docs/design.md)
- [Technical Requirements](docs/requirements.md)

## License

[MIT License](LICENSE)

## Author

[toms74209200](https://github.com/toms74209200)
