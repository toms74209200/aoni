---
name: aoni-init
description: >-
  Set up aoni in a repository: inspect existing lint, test, coverage, commit, and CI
  conventions (plus any reference repository), agree on the scope with the human
  (`aoni agree`), asking only what remains open, run `aoni init` (which writes the
  choices it is given into `.shampoo/`), wire agent hooks (`aoni hook edit`,
  `aoni hook task`, `aoni policies --json`), verify that `aoni guard task` passes,
  and open a setup PR. Use when asked to initialize, install, or adopt aoni in a
  project, or to move a project from shampoo to aoni.
---

# Setting up aoni

Configure aoni in the target repository: infer what the repository (and any reference repository) already establishes, agree on the setup scope with the human (asking only about choices that remain open), write `.shampoo/` with `aoni init`, wire agent hooks, verify that `aoni guard task` passes, and open a setup PR.

`aoni init` never inspects the repository and never asks: it writes what it is given. This skill is the other half.

## aoni and shampoo

aoni reads the same `.shampoo/` directory as shampoo, using shampoo's layout and formats, so the two can replace each other.

If the repository already has `.shampoo/` from shampoo (or from a reference repository), keep it: `aoni init` does not overwrite existing files and reports them as `kept`. Then wire the hooks from Step 6 by replacing each shampoo command with the corresponding aoni command:

| shampoo | aoni |
|---|---|
| `shampoo hook edit` | `aoni hook edit` |
| `shampoo hook task` | `aoni hook task` |
| `shampoo policies --json` | `aoni policies --json` |

aoni has no task source: it does not read a `tasks` setting and does not loop from task to task. A change is one branch, driven by `aoni next` (see the `aoni-start` skill).

## 1. Inspect the repository

Inspect the target repository first, then any reference repository the human provided:

- Linter, its configuration, and how it is run
- Test runner and which tests are small (no network, no filesystem writes outside temp directories, no external processes)
- Small-test coverage command and threshold
- `.github/workflows/` and how pull requests are checked and merged
- Commit message conventions (`git log`, commit hooks, or CI checks)

If a reference repository already uses aoni or shampoo, copy and adapt its `.shampoo/` rules, checks, and policies into the target repository first — `aoni init` preserves all existing files. When adapting a policy, follow "Writing a policy" in the `aoni-start` skill.

## 2. Prepare the check commands

Build a check command for each recommended rule the project supports (omit unsupported rules; `aoni init` skips rules without a check):

| Rule | Transitions | Command behavior |
|---|---|---|
| `lint` | edit, task, pr | Runs the linter; exits `1` on violation. If inline lint suppressions are allowed, have the command write one line per suppression to a file and set `exceptions` to that file path |
| `small-tests` | edit, task, pr | Runs small tests; exits `1` on test failure |
| `coverage` | task, pr | Checks small-test coverage; exits `1` below threshold (`80%` is a good starting point) |
| `commit-message` | pr | Validates commit `<commit>` (`shampoo` substitutes the SHA); exits `1` on format violation |

`aoni guard` runs the `edit` and `task` transitions (`aoni guard edit`, `aoni guard task`); the `pr` transition is used by shampoo. Configure `commit-message` anyway when the project has a commit message convention, so that shampoo can read the same `.shampoo/`.

Check command requirements:

- **Exit codes**: `0` on pass, `1` on a violation in the agent's work, and any other non-zero exit code when the check itself malfunctions.
- **Avoid `make`**: Invoke tools or `scripts/` directly rather than `make` targets (`make` exits `2` on recipe failure, which aoni treats as a check malfunction).
- **Fields**: Each check takes `command` (required, non-empty), and optionally `size` (`"small"` by default, `"medium"`, or `"large"`) and `paths` (a list of globs, for example, `["**.go", "go.mod"]`). `exceptions` is supported on `lint` only and must be a path inside the repository.

### The views of HumanReview

In HumanReview, `aoni next` tells the agent to show the change to the human in each applicable project view. Views are configured once, at setup:

- `show`: what the human gets.
  - `overview`: what changed, why, and the order to read it in
  - `diagram`: the structure or the flow the change touches
  - `screenshot`: how the change looks when it runs
  - `diff`: the changed lines, to comment on
- `in` (optional): free text naming where to show it, such as a diff viewer (`difit`), a generated HTML page, a Claude artifact, or a Claude project. If omitted, it defaults to the conversation. aoni passes it to the agent without interpreting it.
- When it applies: exactly one of these, or none.

| When | Effect | Downside |
|---|---|---|
| none (always) | Made for every change | Costs time and tokens even on a one-line fix |
| `paths` (list of globs) | Made when the change touches a matching file | Goes stale when files move |
| `changed-lines` (whole number) | Made when the change has at least that many changed lines | The threshold is a guess |
| `when` (text) | The agent judges the condition from the change | Judged by the agent, so it varies and costs tokens |

Configuring no views is fine: HumanReview then follows the default guide alone. Configure only what the human wants, using as few views as possible.

## 3. Create the setup branch

`aoni next` and `aoni guard task` work only on a branch other than the default branch: a change is one branch. Create a setup branch from the default branch:

```sh
git switch -c <branch>
```

## 4. Agree on the scope

The setup is a change like any other: it is scoped before anything is written. Run `aoni next`; the new branch is a change in Scoping.

Propose the scope of the setup to the human in a single message: the scope (the rules and checks from Step 2, the policies, and the agents whose hooks you will wire), the done-when (such as `aoni guard task` exiting `0`), the approach, the commit plan, why this setup, and what else was considered and why not. Include your questions in the same message, each paired with a concrete recommendation. Do not ask about conventions the repositories already establish. Ask the human only when:

- Multiple valid choices remain open, or
- Setup would change `.github/workflows/` or how pull requests merge.

Always ask how the human wants changes shown in HumanReview, and include a recommended set of views (see "The views of HumanReview") or recommend none.

If asked for a hands-off setup, ask nothing: choose sensible defaults and state them in the proposed scope, so the human only needs to agree to it.

Once the human agrees, record their decisions with `aoni agree` (as described in the `aoni-start` skill) and run `aoni next`: the change is now in Editing.

## 5. Run `aoni init`

Pass the check definitions and the agreed views as JSON on stdin:

```sh
echo '{"checks": {"lint": {"command": "...", "exceptions": "..."}, "small-tests": {"command": "..."}, "coverage": {"command": "..."}, "commit-message": {"command": "... <commit>"}}, "views": [{"show": "screenshot", "in": "HTML", "paths": ["web/**"]}, {"show": "diff", "in": "difit"}]}' | aoni init
```

- Writes the recommended policies to `.shampoo/policies/<id>.toml`, each marked for review (`review = true`), and writes `.shampoo/rules/<rule>.toml` and `.shampoo/checks/<rule>.toml` for each check given. If views are provided, it writes them to `.shampoo/settings.toml` as `[[state-machine.human-review.views]]` in order; if none are provided, it does not create `settings.toml`. It does not overwrite existing files, so add views to an existing `settings.toml` manually. It writes nothing outside `.shampoo/` and does **not** modify agent configuration files; wire hooks in Step 6.
- Prints `{"written": [...], "kept": [...]}` on stdout and exits `0`.
- To write a policy of the project's own beside the recommended ones, or to change one, follow "Writing a policy" in the `aoni-start` skill.
- With no input or `{}`, it writes only the recommended policies.
- It exits `2`, writes nothing, and explains why on stderr for any of the following: non-JSON input; an unknown key (including `tasks`); a value of the wrong type; a rule that is not recommended; a check with a missing or empty `command`; a `size` other than `small`, `medium`, or `large`; `exceptions` on a rule other than `lint`; an `exceptions` file outside the repository; a view with a `show` other than the four allowed values, an unknown key, or more than one of `paths`, `changed-lines`, and `when`; or an existing policy it cannot read. Fix the input or the policy and run `aoni init` again.
- If stderr warns that no policy is marked for review, AgentReview has no policy to review the change against. Leave it that way only if the project intends this; otherwise set `review = true` in a policy under `.shampoo/policies/`.

## 6. Wire agent hooks

Merge three hooks into the agent's project settings (preserving existing settings):

1. **After every tool call**: `aoni hook edit`
2. **On agent stop**: `aoni hook task`
3. **On session start**: `aoni policies --json`

Each command prints one JSON object containing the fields expected by all supported agents and exits `0`, so the hook passes stdout through unchanged.

| Agent | Settings file | After tool use | On stop | Session start |
|---|---|---|---|---|
| Claude Code | `.claude/settings.json` | `PostToolUse`, matcher `*` | `Stop` | `SessionStart`, matcher `startup\|clear\|compact` |
| Codex CLI | `.codex/hooks.json` | `PostToolUse`, no matcher | `Stop` | `SessionStart`, matcher `startup\|resume\|clear\|compact` |
| Gemini CLI | `.gemini/settings.json` | `AfterTool`, matcher `*` | `AfterAgent` | `SessionStart`, matcher `startup\|resume\|clear` |
| Cursor | `.cursor/hooks.json` (`"version": 1`) | `postToolUse` | `stop` (`"loop_limit": null`) | `sessionStart` |

Configuration notes:

- **Hook structure**: Claude Code, Codex CLI, and Gemini CLI wrap each entry as `{"matcher": "...", "hooks": [{"type": "command", "command": "..."}]}` under the event key (omit `"matcher"` where none applies). Cursor lists `{"command": "..."}` directly under the event key, with `"loop_limit": null` on `stop` so aoni's budgets — rather than Cursor's default limit of 5 — govern retries.
- **Trust requirements**: Codex CLI and Gemini CLI run project hooks only after a human trusts them (`/hooks`), and Cursor requires a trusted workspace; mention this in the setup PR description.
- **Compaction**: Cursor and Gemini CLI do not re-run the session-start hook after context compaction; `aoni-start` instructs the agent to run `aoni policies` and `aoni next` itself.

## 7. Verify and open a setup PR

1. Run every configured check command on the clean repository and fix any check that fails. Run `commit-message` with a commit SHA in place of `<commit>`.
2. Commit the setup on the setup branch according to the agreed commit plan.
3. Run `aoni guard task`. It must exit `0`, which moves the change to AgentReview; on exit `1`, fix what stderr reports and run it again.
4. Run `aoni next` and continue following the `aoni-start` skill. The setup touches `.shampoo/`, so a human reviews it after the agent review. When `aoni next` returns `open-pr`, push the branch and open a pull request summarizing your configuration choices (the defaults you chose in a hands-off setup) and any hook-trust steps required.
