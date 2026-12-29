# aoni Technical Requirements

## Dependencies

- Implement in Go and distribute as a single binary.
- Keep external dependencies to a minimum.
  - git and GitHub: call the `git` and `gh` commands; use no libraries for them.
  - Configuration files: TOML
  - Telemetry: SQLite, embedded in the binary
  - Command-line arguments: the standard library's `flag` package

## Architecture

- Implement state determination as referentially transparent pure functions.
  - Keep input and output with git, gh and files inside explicit boundaries.
- Represent states and finding kinds as sum types, and detect missing cases with lint.
- Keep state in text files under `.git` (the ledger). Keep telemetry in a local embedded database (SQLite). No server.

## Implementation

- aoni is called from the edit hook, so keep startup fast. Make no network calls inside the edit hook.
- Use exit codes as follows.
  - 0: pass
  - 1: task failure (the work is wrong; send it back to the agent)
  - Anything else: workflow failure (the check itself misbehaved; tell the human)
- Write results the agent reads to stdout as JSON. Write explanations for humans to stderr.
- Take the approval hash from the tree of the branch head (`HEAD^{tree}`): the change as committed on the branch. A change in the index or the working tree that is not committed is not in it. Touch neither the developer's index nor the history.
- Keep the tree of each review and each approval reachable under a ref of aoni's own (`refs/aoni/changes/<branch>/<change>/`) that points to the commit of the branch head it was taken from, so that it outlives a rebase or an autosquash. Produce the interdiff as the diff between those commits.
- Never send code or review content off the local machine, except in the push after approval. Telemetry leaves the machine only when the project has chosen to share it, and what is shared holds no code and no review content.
- For sharing and archiving telemetry, use git alone and depend on no feature of a particular hosting service or of CI.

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

- Supporting agents other than Claude Code needs a layer that absorbs the differences in hook input and output.
