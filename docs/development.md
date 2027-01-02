# aoni Development Guide

How aoni itself is developed. What aoni is and how it works are in the [design doc](design.md) and the [technical requirements](requirements.md).

aoni is built by coding agents driven by [shampoo](https://github.com/toms74209200/shampoo): `.shampoo/` holds the rules, their checks and the policies, and `.shampoo/tasks.md` says where the tasks are. docs/ holds the basic development policy and is written by humans: no agent commit stages it (`.shampoo/rules/no-docs-staged.toml`). Rules are kept here and in executable checks; CLAUDE.md, agent memory, and Claude Code settings are not used to carry them. Claude Code settings hold only the hooks that run shampoo, the permissions that deny commands the agent must not run, and `"autoMemoryEnabled": false`, so that rules cannot drift into agent memory.

## 1. Setup
The devcontainer runs `make setup` on creation, which enables the git hooks in `.githooks`. Outside the devcontainer, run it once by hand.

| Command | What it does |
|---|---|
| `make check` | Every check guarding a commit: lint, small tests, coverage and rule checks |
| `make lint` | golangci-lint, including format checks |
| `make fmt` | Apply formatters |
| `make test-small` | Small tests (`-tags=small`), recording coverage and tracing syscalls |
| `make test-medium` | Medium tests (`-tags=medium`) |
| `make test-acceptance` | Acceptance tests in `tests/acceptance` (pytest-bdd, run with uv) |
| `make test-tools` | Small tests of the AST checks in `tools/` |
| `make build` | Build the binary |

The golangci-lint version is pinned in `scripts/golangci-lint.sh`, which installs it so local runs and CI use the same version regardless of what the environment has installed.

## 2. Checks
| Hook | Runs |
|---|---|
| `pre-commit` | `scripts/check-no-docs-staged.sh`, then `make check` on what is staged, in a clean worktree |
| `commit-msg` | `scripts/check-commit.sh --msg-file` |
| Claude Code `PostToolUse` on every tool, and `Stop` (`.claude/settings.json`) | `shampoo hook edit` and `shampoo hook task`, which run the checks for the rules in `.shampoo/rules/` at the edit and task transitions |
| Claude Code `SessionStart` on `startup`, `clear` and `compact` (`.claude/settings.json`) | `shampoo policies --json`; the policies enter the agent's context |

Claude Code permissions in `.claude/settings.json` deny making a branch with `git checkout -b`; branches are made with `git switch -c`.

Checks report by exit code: 0 for pass, 1 for a task failure (the work is wrong), and anything else for a workflow failure (the check itself misbehaved) (docs/requirements.md). `scripts/check-commit.sh` exits 1 on a rule violation and 2 on its own errors. A check's command calls a script or tool directly, not a make target: make exits 2 whenever a recipe fails, which would turn every task failure into a workflow failure. A rule's judge command reports the same way, and may also exit 3 to charge the rule's budget without failing the transition (as `scripts/judge-coverage.sh` does).

Lint has no warnings: any finding fails the check. A sum type is a sealed interface marked `//sumtype:decl`, and `gochecksumtype` fails any type switch over it that misses a case — a check Go's compiler does not perform (see `.shampoo/policies/sum-types.toml`). The side-effect packages (`scripts/side-effect-packages.txt`) contain statements only: `scripts/check-side-effect-statements.sh` fails any choice in them other than handling an error or matching a sum type, since their behavior belongs to the underlying libraries or OS and leaves nothing of ours to unit-test. Choices belong in pure code, whose share and small-test coverage the coverage job reports. A false positive passes only through `//nolint:<linter> // <reason>`; `nolintlint` rejects a directive without a specific linter or a reason, so exceptions stay countable from the code. `scripts/lint.sh` writes them to `out/exceptions/lint.txt`, which the lint rule declares as its exceptions.

## 3. Commits
### 3.1 Minimal commits
A task (a PR) is made of minimal commits. "Minimal" is defined by what can be tried, not by judgment:

> One commit, one subject. Everything staged is needed either for the subject to be true or for the checks to pass.
>
> To try it: take out any file or hunk. If the subject is still true and the checks still pass, that part belongs in another commit.

This gives two bounds:
- **Lower bound: every commit passes the checks on its own.** A change and the white-box tests it needs or breaks are one commit, since either alone fails. The pre-commit hook checks this bound
- **Upper bound: one subject per commit.** The subject's conjunction rule (§3.2) catches the most common sign of two changes in one commit; the rest is judgment, an open problem for HOOTL (§6)

Examples from shampoo's history, which aoni follows:
- Creating the Go project is `go.mod` and `main.go` only. Dependencies, `.gitignore`, the Makefile, and the lint config each come in their own commit
- A Makefile target and the devcontainer change that calls it are two commits, the target first, so each commit works on its own
- Acceptance tests and feature specs never share a commit with the implementation they judge (§6)

Which kinds of files a commit touches says nothing about minimality, so it is not checked.

### 3.2 Message format
```
:<gitmoji>: <Verb> <what>

<optional body: why, not what>

<optional trailers>
```

- The subject is at most 72 characters and does not end with a period
- The subject describes one change: outside `code spans` it contains no `and`, `,` or `&`. Two changes in one subject mean two commits. A single change that reads naturally with them is rephrased: `drag-and-drop` passes, as does an identifier such as `` `andThen` ``
- The message has no directive that skips CI: `[skip ci]`, `[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]`, or a `skip-checks: true` trailer. A commit that skips CI is never checked, and the PR view cannot tell it from one that needs no checks
- A body, if any, is separated from the subject by a blank line, and explains why the change is made; the diff already shows what changed
- Emoji are written as `:code:`, not as Unicode characters
- These rules apply to commits written by people and agents. Merge commits are written by GitHub from the PR title and are not checked

`scripts/check-commit.sh` enforces this format and holds the authoritative lists of emoji and verbs. The tables below explain how to choose; change both together.

### 3.3 Emoji
| Emoji | Use for |
|---|---|
| `:sparkles:` | New feature |
| `:bug:` | Bug fix |
| `:recycle:` | Refactoring |
| `:art:` | Code structure or format |
| `:white_check_mark:` | Tests |
| `:memo:` | Documentation |
| `:hammer:` | Development scripts and tooling (Makefile, hooks, devcontainer) |
| `:construction_worker:` | CI |
| `:rotating_light:` | Linter config or lint fixes |
| `:see_no_evil:` | `.gitignore` |
| `:wrench:` | Configuration |
| `:heavy_plus_sign:` | Add a dependency |
| `:heavy_minus_sign:` | Remove a dependency |
| `:arrow_up:` | Upgrade a dependency |
| `:fire:` | Remove code or files |
| `:truck:` | Move or rename |
| `:zap:` | Performance |
| `:pencil2:` | Typo |
| `:rewind:` | Revert |

### 3.4 Verbs
The subject starts with one of the verbs below, in the imperative. Other verbs are vaguer forms of these, so the list is kept small to keep the choice predictable.

| Verb | Use for | Instead of |
|---|---|---|
| Add | Something that did not exist: a feature, file, test, target, section | Implement, Introduce, Support, Enable, Create |
| Change | Different behavior or content of something that exists | Modify, Adjust, Disable, Use |
| Update | Bringing something up to date with something else, such as docs to match code | Upgrade, Pin, Sync |
| Bump | Raising a dependency's version. Lowercase `bump` is also allowed, as Dependabot writes it after a prefix | |
| Fix | Correcting wrong behavior | Correct, Resolve |
| Remove | Deleting something | Delete, Drop, Disable |
| Rename | A new name, nothing else | |
| Move | A new location, nothing else | |
| Refactor | New structure, same behavior | Split, Extract, Simplify, Improve, Reorganize |
| Clean | Tidying without changing structure or behavior | Tidy |
| Replace | Swapping one thing for another | Use, Switch |
| Apply | The mechanical output of a tool, such as a formatter | |
| Revert | Undoing an earlier commit | |

## 4. Branches and merging
- **Tasks:** one task per branch and PR, made of minimal commits. Branches are made from the current `master` with `git switch -c`; no edit happens on `master` (`.shampoo/rules/no-edits-on-default-branch.toml`)
- **No merge commit on a task branch:** a task branch consists of ordinary commits on `master`; `scripts/check-merge-commits.sh` fails a branch holding a merge commit
- **Merging:** the PR is merged with a merge commit, titled with the PR title, once the checks called for by its changes pass, so each task's commits stay on `master` as they are. `shampoo next` merges it

## 5. CI
Each workflow is triggered by the changes it checks, as in earlier repositories:

| Workflow | Starts when | Checks |
|---|---|---|
| `on-pullrequest-commit.yml` | Every PR, since every PR has commits | That the branch holds no merge commit, that each commit follows the message format, and that no commit mixes scenario changes with production code |
| `on-pullrequest-go.yml` | Go-related or workflow files change (its `paths`) | Build; apply formatters and commit the result, then lint and rule checks; small, medium and acceptance tests; coverage and pure-code baseline |
| `on-pullrequest-python.yml` | Acceptance tests, the `aoni-telemetry` skill (whose queries they run) or workflow files change | Acceptance tests |
| `on-pullrequest-features.yml` | Feature specs change | Scenario annotations statically, then records and commits missing `@sha` tags and verifies the result; acceptance tests only when the PR enforces a scenario that `master` does not (§6) |
| `on-pullrequest-release.yml` | The modules, the telemetry store or the release workflows change | That the binary of each platform builds, runs and passes the tests of the store |

The `job-*.yml` workflows hold the steps, and the `on-*.yml` workflows decide when they run.

Rules for CI:
- **A run that pushes verifies what it pushed.** A run may change the code before checking it (apply a formatter, generate, build, bundle) and may push what it produced; it then checks the pushed code in the same run, after the push. The runs GitHub creates on such a commit do not execute and do not count as results
- **Changes made by automation arrive as PRs.** Whatever makes them — an agent, a scheduled workflow or a bot — opens its own PR rather than pushing to another PR's branch, and that PR runs CI like any other. A PR opened with the workflow token starts no workflows, so automation uses a token that does (e.g. a GitHub App's)
- **Nothing skips CI.** Commit messages cannot skip it (§3.2)
- **Tool versions are pinned in the scripts that run them, and CI runs `make`**, whose targets call those scripts, so local runs and CI judge the same way

No check is required on `master`. GitHub's required checks are a fixed list on the head commit, while the checks a PR needs depend on its changes, and the commits CI pushes run no checks of their own. shampoo instead decides from the changed paths which workflows must have passed, counting the latest run of each on any of the PR's commits.

Dependabot, when added, uses the commit prefix `:arrow_up:` so that its commits follow the commit rules, with `bump` as an allowed verb. The exact message it produces is to be verified then.

## 6. Acceptance tests
Tests come in two kinds, and only one of them belongs to the implementation:

| Kind | Role | In the same task as the implementation |
|---|---|---|
| White-box (small) tests | The implementer's own design artifacts; they depend on internal structure | Yes |
| Feature specs and black-box (acceptance) tests | The spec, made executable: checks that judge the implementation | No |

- **An implementation task never changes acceptance tests.** This follows from the rule above: an implementation that may rewrite its acceptance tests can pass anything
- **A behavior change starts with a spec-change task.** It updates the feature specs and acceptance tests, and asks a human where the policies say so. Implementation tasks follow it
- **A scenario's content is its name and steps.** Its tags are not content
- **A scenario carries `@sha:<hash>`**, a hash of its content, which identifies the scenario as defined. A scenario without `@sha`, or whose `@sha` does not match its content, is new or changed, and carries `@skip`, written by whoever changes the spec: it is not run, so a spec change can land before its implementation. The implementation removes `@skip`, changing tags only. `@sha` is recorded by CI, never by hand: when feature files change, CI writes it to every scenario whose `@sha` is missing or does not match, after the check below, and commits
- **A change to feature files is checked on its own, statically**: every scenario whose `@sha` is missing or does not match carries `@skip`. Acceptance tests run for it only when the PR enforces a scenario that `master` does not, as when a change removes `@skip` alone. An enforced scenario has a matching `@sha` and no `@skip`
- **A commit that changes scenario content changes no production code**
- **A failing scenario with a matching `@sha` and no `@skip` is a regression**: a task failure, sent back
- **Acceptance coverage shows what skipped scenarios leave untested.** Acceptance tests run against a binary built with `-cover`
- **When a spec change has missed something** (e.g. a format change also breaks another command's tests), the implementation cannot satisfy both, so its violations exceed the rule's budget and send it to harness repair. The repair is another spec-change task. An implementation agent that finds the spec wrong does not edit it; it escapes and proposes the spec change
