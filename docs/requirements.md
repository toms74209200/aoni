# aoni Technical Requirements

## Dependencies

- Implement in Go and distribute as a single binary.
- Keep external dependencies to a minimum.
  - git and GitHub: call the `git` and `gh` commands; use no libraries for them.
  - Configuration files: TOML
  - Command-line arguments: the standard library's `flag` package
- Make the review screen pluggable. Start by calling [difit](https://github.com/yoshiko-pg/difit) as an external command.

## Architecture

- Implement state determination as referentially transparent pure functions.
  - Keep input and output with git, gh, files and the review screen inside explicit boundaries.
- Represent states and finding kinds as sum types, and detect missing cases with lint.
- Keep state in text files under `.git` (the ledger). No server and no database.

## Implementation

- aoni is called from the edit hook, so keep startup fast. Make no network calls inside the edit hook.
- Use exit codes as follows.
  - 0: pass
  - 1: the work is wrong; send it back to the agent
  - Anything else: the check itself misbehaved; tell the human
- Write results the agent reads to stdout as JSON. Write explanations for humans to stderr.
- Compute the approval hash by adding the working tree (including untracked files, following `.gitignore`) to a temporary index and running `git write-tree`. Touch neither the developer's index nor the history.
- Keep each round's working tree as a commit on no branch, under a ref of aoni's own. Produce the interdiff as the diff between those commits.
- Never send code or review content off the local machine, except the push after approval.

## Tests

- Small tests: no side effects. All state determination is verified here.
- Medium tests: use git, files and external commands.
- Acceptance tests: describe behavior in `.feature` files and verify the CLI as a black box.

## CI

- Run the following automatically with GitHub Actions.
  - Lint (golangci-lint, version pinned)
  - Small and medium tests
  - Acceptance tests
- Measure and report test coverage.

## Concerns

- difit stores comments in the browser. Comments may be lost before the CLI fetches them and writes them to the ledger.
- Supporting agents other than Claude Code needs a layer that absorbs the differences in hook input and output.
