---
name: aoni-init
description: >-
  The procedure an agent follows to set aoni up in a repository: inspect the existing
  lint, test, coverage, commit and CI conventions (plus any reference repository), agree
  the scope with the human (`aoni agree`), asking only what stays open, call `aoni init`
  (the command that writes the choices it is given into `.shampoo/`), wire the agent hooks (`aoni hook edit`, `aoni hook task`,
  `aoni policies --json`), check that `aoni guard task` passes, and open the setup PR.
  Use when asked to initialize, install or adopt aoni in a project, or to move a project
  from shampoo to aoni.
---

# Setting up aoni

Configure aoni in the target repository: infer what the repository (and any reference repository) already establishes, agree the scope of the setup with the human, asking only about choices that stay open, write `.shampoo/` with `aoni init`, wire the agent hooks, check that `aoni guard task` passes, and open a setup PR.

`aoni init` never inspects the repository and never asks: it writes what it is given. This skill is the other half.

## aoni and shampoo

aoni reads the same `.shampoo/` as shampoo, in shampoo's layout and shapes, so the two can replace each other.

If the repository already has `.shampoo/` from shampoo (or from a reference repository), keep it: `aoni init` writes no file over one that exists and reports it as `kept`. Then wire the hooks of Step 6 by replacing each shampoo command with its aoni command:

| shampoo | aoni |
|---|---|
| `shampoo hook edit` | `aoni hook edit` |
| `shampoo hook task` | `aoni hook task` |
| `shampoo policies --json` | `aoni policies --json` |

aoni has no task source: it reads no `tasks` setting and drives no loop from task to task. A change is one branch, driven by `aoni next` (see the aoni-start skill).

## 1. Inspect the repository

Inspect the target repository first, then any reference repository the human provided:

- Linter, its configuration, and how it is run
- Test runner, and which tests are small (no network, no filesystem writes outside temp directories, no external processes)
- Small-test coverage command and threshold
- `.github/workflows/` and how pull requests are checked and merged
- Commit message conventions (`git log`, commit hooks, or CI checks)

If a reference repository already uses aoni or shampoo, copy and adapt its `.shampoo/` rules, checks and policies into the target repository first: `aoni init` keeps every existing file.

## 2. Prepare the check commands

Build a check command for each recommended rule the project supports. Leave out a rule the project does not support: `aoni init` writes a rule only with its check.

| Rule | Transitions | Command behavior |
|---|---|---|
| `lint` | edit, task, pr | Runs the linter; exits `1` on a violation. If inline lint suppressions are allowed, have the command write one line per suppression to a file and give that path as `exceptions` |
| `small-tests` | edit, task, pr | Runs the small tests; exits `1` on a test failure |
| `coverage` | task, pr | Checks small-test coverage; exits `1` below the threshold (`80%` is a good start) |
| `commit-message` | pr | Validates commit `<commit>` (shampoo substitutes the SHA); exits `1` on a format violation |

`aoni guard` runs the edit and task transitions (`aoni guard edit`, `aoni guard task`); the pr transition is shampoo's. Write `commit-message` anyway when the project has a convention, so that shampoo can read the same `.shampoo/`.

Check command requirements:

- **Exit codes**: `0` on a pass, `1` on a violation by the agent's work, and any other non-zero code when the check itself malfunctions.
- **Avoid `make`**: Run the tools or `scripts/` directly rather than `make` targets (`make` exits `2` when a recipe fails, which aoni reads as the check malfunctioning).
- **Fields**: each check takes `command` (required, not empty), and optionally `size` (`"small"` by default, `"medium"` or `"large"`) and `paths` (a list of globs, such as `["**.go", "go.mod"]`). `exceptions` is taken on `lint` only, as a path inside the repository.

### The views of HumanReview

In HumanReview, `aoni next` tells the agent to show the change to the human in each view of the project that applies. A view is set once, at setup:

- `show`: what the human gets.
  - `overview`: what changed, why, and the order to read it in
  - `diagram`: the structure or the flow the change touches
  - `screenshot`: how the change looks when it runs
  - `diff`: the changed lines, to comment on
- `in` (optional): free text naming where to show it, such as a diff viewer (`difit`), a generated HTML page, a Claude artifact or a Claude project. Left out, it is the conversation. aoni passes it to the agent unread.
- When it applies: exactly one of these, or none.

| When | Effect | Downside |
|---|---|---|
| none (always) | Made for every change | Costs time and tokens even on a one-line fix |
| `paths` (list of globs) | Made when the change touches a matching file | Goes stale when files move |
| `changed-lines` (whole number) | Made when the change has at least that many changed lines | The threshold is a guess |
| `when` (text) | The agent judges the condition from the change | Judged by the agent, so it varies and costs tokens |

No views is fine: HumanReview then follows the default guide alone. Write only what the human wants, in the fewest views.

## 3. Create the setup branch

`aoni next` and `aoni guard task` work on a branch other than the default branch: a change is one branch. Create one for the setup from the default branch:

```sh
git switch -c <branch>
```

## 4. Agree the scope

The setup is a change like any other: it is scoped before anything is written. Run `aoni next`; the new branch is a change in Scoping.

Propose the scope of the setup to the human in a single message: the scope (the rules and checks from Step 2, the policies, the agents whose hooks you wire), the done-when (such as `aoni guard task` exits `0`), the approach and the commit plan. Put in it your questions too, each with a concrete recommendation. Do not ask about conventions the repositories already establish. Ask only when:

- Several valid choices stay open, or
- The setup would change `.github/workflows/` or how pull requests merge.

Always ask how the human wants changes shown in HumanReview, with a recommendation in views (see "The views of HumanReview"), or none.

If asked for a hands-off setup, ask nothing: choose sensible defaults, and the scope you propose states them, so that agreeing to it is all the human does.

Once the human agrees, record their decisions with `aoni agree`, as the aoni-start skill says, and run `aoni next`: the change is in Editing.

## 5. Run `aoni init`

Pass the check definitions and the agreed views as JSON on stdin:

```sh
echo '{"checks": {"lint": {"command": "...", "exceptions": "..."}, "small-tests": {"command": "..."}, "coverage": {"command": "..."}, "commit-message": {"command": "... <commit>"}}, "views": [{"show": "screenshot", "in": "HTML", "paths": ["web/**"]}, {"show": "diff", "in": "difit"}]}' | aoni init
```

- Writes the recommended policies to `.shampoo/policies/<id>.toml`, each marked for review (`review = true`), and `.shampoo/rules/<rule>.toml` and `.shampoo/checks/<rule>.toml` for each check given. Given views, it writes them to `.shampoo/settings.toml` as `[[state-machine.human-review.views]]`, in order; given none, it writes no `settings.toml`. It writes no file over one that exists, so add views to an existing `settings.toml` by hand. It writes nothing outside `.shampoo/`: no hooks (wire them in Step 6).
- Prints `{"written": [...], "kept": [...]}` on stdout and exits `0`.
- With no input, or `{}`, it writes the recommended policies only.
- It refuses with exit `2`, writing nothing, and says why on stderr: input that is not JSON, an unknown key (including `tasks`), a value of the wrong type, a rule that is not recommended, a check with no or an empty `command`, a `size` other than `small`, `medium` and `large`, `exceptions` on a rule other than `lint`, an `exceptions` file outside the repository, a view with a `show` other than the four, an unknown key or more than one of `paths`, `changed-lines` and `when`, and an existing policy it cannot read. Fix the input or the policy and run it again.
- If stderr says that no policy is marked for review, AgentReview has no policy to review the change against. Leave it so only if the project intends it; otherwise set `review = true` in a policy under `.shampoo/policies/`.

## 6. Wire the agent hooks

Merge three hooks into the agent's project settings, keeping the existing settings:

1. **After every tool call**: `aoni hook edit`
2. **On agent stop**: `aoni hook task`
3. **On session start**: `aoni policies --json`

Each command prints one JSON object holding the fields every supported agent reads and exits `0`, so the hook passes stdout through unchanged.

| Agent | Settings file | After tool use | On stop | Session start |
|---|---|---|---|---|
| Claude Code | `.claude/settings.json` | `PostToolUse`, matcher `*` | `Stop` | `SessionStart`, matcher `startup\|clear\|compact` |
| Codex CLI | `.codex/hooks.json` | `PostToolUse`, no matcher | `Stop` | `SessionStart`, matcher `startup\|resume\|clear\|compact` |
| Gemini CLI | `.gemini/settings.json` | `AfterTool`, matcher `*` | `AfterAgent` | `SessionStart`, matcher `startup\|resume\|clear` |
| Cursor | `.cursor/hooks.json` (`"version": 1`) | `postToolUse` | `stop` (`"loop_limit": null`) | `sessionStart` |

Configuration notes:

- **Hook structure**: Claude Code, Codex CLI and Gemini CLI wrap each entry as `{"matcher": "...", "hooks": [{"type": "command", "command": "..."}]}` under the event key (leave out `"matcher"` where none applies). Cursor lists `{"command": "..."}` directly under the event key, with `"loop_limit": null` on `stop` so that aoni's budgets, rather than Cursor's default limit of 5, bound the retries.
- **Trust**: Codex CLI and Gemini CLI run project hooks only after a human trusts them (`/hooks`), and Cursor runs them only in a trusted workspace. State these steps in the setup PR description.
- **Compaction**: Cursor and Gemini CLI do not run the session-start hook again after context compaction; the aoni-start skill has the agent run `aoni policies` and `aoni next` itself.

## 7. Verify and open the setup PR

1. Run every configured check command on the clean repository and fix any check that fails. Run `commit-message` with a commit SHA in place of `<commit>`.
2. Commit the setup on the setup branch, as the agreed commit plan says.
3. Run `aoni guard task`. It must exit `0`, which moves the change to AgentReview; on exit `1`, fix what stderr names and run it again.
4. Go on as the aoni-start skill says from `aoni next`. The setup touches `.shampoo/`, so a human reviews it after the agent review. When `aoni next` gives `open-pr`, push the branch and open the pull request, its description summarizing your configuration choices (the defaults you chose, on a hands-off setup) and any hook-trust steps.
