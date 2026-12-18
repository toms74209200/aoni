Feature: Writing the recommended settings of a project with no choices
  aoni init is the command that writes .shampoo/ from the choices it is
  given. It never inspects the repository and never asks: it does not
  read the linter, the tests or the commits of the project, and writes the
  same files whatever the repository holds. Given no choices, it writes
  the recommended settings. The aoni-init skill is the other half, the
  procedure an agent follows: it inspects the repository, asks the human
  only what stays open, calls aoni init with the result, wires the hooks,
  checks aoni guard task and opens the setup pull request (#537). shampoo
  splits them the same way, `shampoo init` and its shampoo-init skill
  (#119: what shampoo has, aoni does the same way; the decisions policy:
  a command shampoo already has keeps shampoo's name and shape). So the
  help of aoni names aoni init as the command that writes .shampoo/ from
  the choices given, and the description of the skill names it as the
  procedure. install.sh does not run aoni init (#537).

  The choices are JSON on stdin, as shampoo's are. An empty stdin gives no
  choices. This feature is aoni init with no choices; later features give
  it the choices, each its own spec and implementation:
  - the check commands of the recommended rules lint, small-tests,
    coverage and commit-message, as shampoo takes them, each written as
    its rule and its check, and a rule that is not recommended or a check
    without a command refused with exit 2 and nothing written
  - what aoni says on stderr when no policy is marked for review
  - the file of the exceptions of the lint rule
  - the aoni-init skill, with its description
  Its choices hold no task source: shampoo's init takes "tasks" and writes
  it as "tasks" under [orchestrator], but aoni has no task source and
  reads no "tasks", so aoni init takes none and writes none (the
  dead-code policy: no setting is left that production code does not
  read).

  With no choices, aoni init writes into .shampoo/ the recommended
  policies, shampoo's recommended set, one file each:
  .shampoo/policies/<id>.toml for assertions, comments, dead-code,
  errors, functions, overfitting, pull-requests, reuse, scope and tests.
  Each holds "text", shampoo's recommended text of the policy, and
  "review" true, as shampoo writes them, so each is a policy aoni policies
  prints and aoni next gives the reviewer in AgentReview (policies.feature,
  next.feature). It writes nothing else:
  - no rule and no check: a recommended rule is written only with the
    check command it is given, as in shampoo, and no choice gives one
  - no .shampoo/settings.toml: shampoo writes it for "tasks" alone, which
    aoni does not read, and every setting aoni reads keeps, while absent,
    the value shampoo gives it (guard.feature, next.feature), so a file
    would hold nothing aoni acts on
  - no rule for the files that are always reviewed: aoni moves a change
    that touches .shampoo/ or .github/ to HumanReview whatever rule
    concerns them (review.feature, docs/design.md 4.7), so a rule for them
    would change nothing
  - no hook of any agent: aoni init writes nothing outside .shampoo/, as
    shampoo's init leaves the hooks to its skill, and the aoni-init skill
    wires them
  The settings are written at the root of the repository, wherever in it
  aoni init runs, as every command of aoni reads .shampoo/ there.

  Decided here for the features that follow, by the same lines:
  - the recommended rules carry no human_review. shampoo refuses a key of
    a rule it does not know, so a rule with human_review is not one shampoo
    reads (#72: aoni and shampoo can replace each other), and a rule
    without it reads as "always" in aoni, the strictest; the judges of the
    recommended rules map no exit to "applies", so a human_review on them
    would never be read
  - aoni does not say "no review phase" when no policy is marked for
    review: AgentReview always comes before HumanReview (docs/design.md
    4.4, invariant 7), so the review still runs, against no policy; aoni
    says that no policy is marked for review, so AgentReview has no policy
    to review against, and how to mark one
  - aoni init writes no hook, and the aoni-init skill wires them, as
    shampoo's does

  aoni init keeps a file that exists: it writes none of .shampoo/ over a
  file already there, whoever wrote it, as shampoo's init does. It reports
  on stdout, as JSON, {"written": [...], "kept": [...]}, the paths from
  the root of the repository of the files it wrote and of the files it
  kept, as shampoo's init does (docs/requirements.md: what the agent reads
  goes to stdout as JSON), and exits 0.

  Outside a git repository there is no root to write .shampoo/ at, so aoni
  init writes nothing, prints nothing to stdout, says why on stderr and
  exits 2, as every command of aoni that reads the repository refuses
  there: aoni next exits 2 outside a git repository as the failure of aoni
  itself (next.feature), and aoni policies, guard task, agree and review
  exit 2 there the same way. It is not a usage error: aoni init is a
  command, so stderr does not give aoni's usage line.

  @skip
  Scenario Outline: With no choices only the recommended policies are written, whatever the repository holds
    Given <repository>
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And the files under ".shampoo/" are
      """
      .shampoo/policies/assertions.toml
      .shampoo/policies/comments.toml
      .shampoo/policies/dead-code.toml
      .shampoo/policies/errors.toml
      .shampoo/policies/functions.toml
      .shampoo/policies/overfitting.toml
      .shampoo/policies/pull-requests.toml
      .shampoo/policies/reuse.toml
      .shampoo/policies/scope.toml
      .shampoo/policies/tests.toml
      """
    And stderr is empty

    Examples:
      | repository                                                                                 |
      | a git repository on the branch "add-greeting"                                              |
      | a git repository with "go.mod" and ".golangci.yml" and "Makefile" committed on the branch "master" |

  @skip
  Scenario: The recommended policies are marked for review
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And every policy under ".shampoo/policies/" has a text and is marked for review

  @skip
  Scenario: The recommended policies are the ones aoni policies prints
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And "aoni policies" prints every policy under ".shampoo/policies/"

  @skip
  Scenario: init reports the files it wrote
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And stdout is JSON whose "written" lists the files under ".shampoo/"
    And stdout is JSON whose "kept" is empty

  @skip
  Scenario: A file that exists is kept
    Given a git repository on the branch "add-greeting"
    And a policy "functions" written by hand
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And the policy "functions" is the one written by hand
    And stdout is JSON whose "kept" is ".shampoo/policies/functions.toml" alone
    And stdout is JSON whose "written" has ".shampoo/policies/tests.toml"

  @skip
  Scenario: Nothing is written outside .shampoo/
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And nothing is written outside ".shampoo/"

  @skip
  Scenario: Run from a directory of the repository, init writes at its root
    Given a git repository with "docs/guide.md" committed on the branch "master"
    When the agent runs "aoni init" with no input from the directory "docs"
    Then the exit code is 0
    And the file ".shampoo/policies/tests.toml" exists
    And the file "docs/.shampoo" does not exist

  @skip
  Scenario: The help names aoni init as the command that writes the choices given
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni help"
    Then the exit code is 0
    And the line of stdout that names "aoni init" contains "from the choices given"

  @skip
  Scenario: Outside a git repository nothing is written
    Given a directory that is not a git repository
    When the agent runs "aoni init" with no input
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And stderr does not contain "usage: aoni"
    And nothing is written in the directory
