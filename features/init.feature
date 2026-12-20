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
  help of aoni names aoni init, as it names every command (help.feature),
  and the description of the skill names it as the procedure. install.sh does not run aoni init (#537).

  The choices are JSON on stdin, as shampoo's are. An empty stdin gives no
  choices. This feature began as aoni init with no choices; the choices
  came after it, each its own spec and implementation, and it holds them:
  - the check commands of the recommended rules lint, small-tests,
    coverage and commit-message, as shampoo takes them, each written as
    its rule and its check, and a rule that is not recommended or a check
    without a command refused with exit 2 and nothing written
  - the file of the exceptions of the lint rule
  - the views of HumanReview, how the change is shown to the human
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
  Each holds "text", shampoo's recommended text of the policy, word for
  word as shampoo writes it (tests/acceptance/recommended_policies.toml
  holds shampoo's texts), and "review" true, as shampoo writes them, so
  each is a policy aoni policies prints and aoni next gives the reviewer
  in AgentReview (policies.feature, next.feature). It writes nothing else:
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

  The check commands are given as shampoo's init takes them (#540): stdin
  holds one JSON object {"checks": {"<rule>": {"command", "size",
  "paths"}}}, keyed by the id of a recommended rule, one of lint,
  small-tests, coverage and commit-message. For each rule given, aoni init
  writes .shampoo/rules/<rule>.toml and .shampoo/checks/<rule>.toml, byte
  for byte as shampoo's init writes them for the same input, so aoni and
  shampoo can replace each other (#72; tests/acceptance/shampoo_init and
  tests/acceptance/shampoo_init_empty_paths each hold an input, in
  input.json, and the rules and checks shampoo 0.0.9's init wrote for it):
  - the rule holds shampoo's statement of the rule as "rule", the id as
    "check", shampoo's transitions of the rule (edit, task and pr for lint
    and small-tests; task and pr for coverage; pr for commit-message), the
    "paths" given, written only when they are not empty, as shampoo
    writes them, and the judge shampoo gives every recommended rule: exit
    1 is a task failure, any other exit a workflow failure. It carries no
    human_review, as decided above
  - the check holds the "command" given and its "size": the size given,
    one of small, medium and large, or small when none is given, as
    shampoo writes it, though a check without a size is one aoni reads
    as well (guard.feature). A size given as an empty string or as null
    is no size, as in shampoo's init, which takes both as it takes a
    missing size (#550, #119): the check is written with size "small"
    (tests/acceptance/shampoo_init_empty_size holds an input of each and
    the rule and check shampoo 0.0.9's init wrote for them)
  A recommended rule whose check is not given is not written, nor its
  check. Input with no "checks", or with no rule in them, gives no check,
  so init writes only the policies, as with no input. What init writes is
  what aoni guard reads: a project set up by init is guarded by the check
  it was given (guard.feature).

  The check of lint may also be given "exceptions", the path of the file
  the check writes its exceptions to, as shampoo's init takes it (#542):
  {"checks": {"lint": {"command": "make lint", "exceptions":
  "out/exceptions/lint.txt"}}}. aoni init writes it on the rule, not on
  the check, as aoni guard and shampoo read it there (guard.feature): the
  table [exceptions] with the "file" given, after the judge, byte for byte
  as shampoo's init writes it (tests/acceptance/shampoo_init_exceptions
  holds an input and the rule and check shampoo 0.0.9's init wrote for
  it). It writes no "limit", as shampoo's init writes none, so the rule
  has the limit of 3 that aoni guard gives an absent one, as shampoo
  does. The check is written as it is without "exceptions". What init
  writes is what aoni guard reads: a check that writes more lines to that
  file than the limit moves the change to Stuck (guard.feature).

  "exceptions" given as an empty string or as null is no exceptions file,
  as in shampoo's init, which takes null as it takes the empty string
  (#119): the rule is written without [exceptions], on lint and on any
  other rule, as if "exceptions" were not given
  (tests/acceptance/shampoo_init_empty_exceptions holds both inputs and
  what shampoo 0.0.9's init wrote for each, the same rules and checks).
  Every other "exceptions" names a file, and only lint has one:
  "exceptions" on another recommended rule is refused, as shampoo's init
  refuses it, since the input aoni init parses has a place for the
  exceptions file of lint alone (the parse-dont-validate policy). A file
  that is not inside the repository is refused as well, where shampoo's
  init writes it: an absolute path, or any path that leads out of the
  repository once cleaned, not only one that starts with "..", such as
  "out/../../lint.txt", which descends before it leads out. aoni guard
  reads such a rule as malformed (guard.feature), as shampoo's guard does,
  so writing it would set up a project its guard refuses; parsing the
  input into what the rule holds refuses it where it enters, before
  anything is written (the parse-dont-validate policy).

  The views of HumanReview are chosen when aoni is set up, as the checks
  are: aoni next only follows them (next.feature). aoni init takes them
  as "views", a list of views beside "checks", each in the shape
  next.feature reads under [[state-machine.human-review.views]], with
  the same names: "show", one of "overview", "diagram", "screenshot" and
  "diff"; "in", which a view may leave out; and at most one of "paths",
  a list of patterns, "changed-lines", a whole number, and "when", a
  text:
  {"views": [{"show": "screenshot", "in": "HTML", "paths": ["web/**"]},
  {"show": "diff", "in": "difit"}]}. aoni init writes them into
  .shampoo/settings.toml, each as a table
  [[state-machine.human-review.views]] in the order given, with the keys
  the view was given and no other. The file holds the views alone, as
  aoni init writes no other setting. The aoni-init skill asks the human
  for them and explains the settings to the agent; aoni init only writes
  what it is given.

  "views" absent or given as an empty list gives no view, so aoni init
  writes no .shampoo/settings.toml, as with no choices, and HumanReview
  carries the guide alone. A .shampoo/settings.toml that exists is kept,
  whoever wrote it, as every file of .shampoo/ is: aoni init writes no
  view into it, and the report lists it in "kept". What init writes is
  what aoni next reads: a project set up by init with views is shown its
  change in them (next.feature).

  When no policy under .shampoo/policies/ is marked for review once init
  has run, aoni init says so on stderr, as shampoo's init does (#541): no
  policy is marked for review, so AgentReview has no policy to review the
  change against, and a policy is marked with review = true in its file
  under .shampoo/policies/. It does not say "no review phase", as decided
  above. Every policy there counts, those init wrote and those it kept,
  whoever wrote them and whatever their ids, as aoni next gives the
  reviewer every policy there that is marked (next.feature): a policy is
  marked when its "review" is true, and one whose "review" is false or
  absent is not. init writes each recommended policy marked for review,
  so it says so only when it kept every one of them and none of the
  policies there is marked. Nothing is said when a policy is marked.

  It is an explanation for a human, so it goes to stderr
  (docs/requirements.md), and it is no failure: init has written what it
  was given, so it exits 0, and stdout reports {"written", "kept"} as it
  does when a policy is marked, as shampoo's init does. The scenarios fix
  three things of the text, as help.feature fixes no more than the
  commands named: it names AgentReview, it gives "review = true" and
  ".shampoo/policies/", and it does not say "no review phase". Its
  wording and its layout are the implementation's.

  init reads the policies there as aoni next reads them (next.feature,
  policies.feature), so a policy aoni does not take, such as a file that
  is not TOML or a "review" that is not a boolean, is aoni's own failure,
  as it is in aoni policies and aoni next, and as shampoo's init fails on
  an invalid policy with exit 2: init exits 2, prints nothing to stdout,
  and names the file on stderr, without aoni's usage line. It reads them
  before it writes anything, as it parses its input before it writes
  anything, so it then writes nothing and leaves no setup half written:
  the agent fixes the policy and runs init again. shampoo's init writes
  its files before it reads the policies, and aoni differs there, the
  simplest order that leaves nothing behind a failure.

  aoni init parses the whole input before it writes anything, so input it
  refuses writes nothing, as shampoo's init does. It refuses, as shampoo's
  init does:
  - input that is not JSON, a key the input does not have, and a value of
    the wrong type
  - a rule that is not recommended, alone or among recommended ones
  - a check with no command, or an empty one, which aoni reads as a
    malformed check (guard.feature)
  - a size other than small, medium and large, which aoni reads as a
    malformed check as well (guard.feature), unless it is empty or null
  - "exceptions" on a rule other than lint, unless it is empty or null, and
    "exceptions" that is not a string, as above
  - "views" that aoni next cannot read as views (next.feature)
  and, where shampoo's init writes it, an exceptions file outside the
  repository, as above. A refusal exits 2, prints nothing to stdout and
  says why on stderr, without aoni's usage line, as aoni init is a
  command. Exit 2 is what #540 decides, and the decisions policy puts the
  task issue first; it is also shampoo's exit for every refusal of its
  init (#119, #72: a skill that reads shampoo's init reads aoni's). It
  differs from aoni agree, ask and review, which exit 1 for input they
  refuse (docs/requirements.md: 1 sends the work back to the agent):
  there the change keeps its state and the agent sends its step again,
  while aoni init is no step of a change.

  "tasks" is refused as any key the input does not have. shampoo's init
  takes it, but aoni has no task source and reads no "tasks" (above), so
  the input aoni init parses has no place for it (the parse-dont-validate
  policy: the input is parsed where it enters into a value of its own
  type, and a key with no place in that type is not such a value).
  Ignoring it would drop a setting the agent gave without a word, so the
  agent would believe its task source written; refusing it says so, as
  aoni refuses a key it does not know in every input it reads
  (thread.feature, review.feature, policies.feature).

  A rule or a check that exists is kept, whoever wrote it, as a policy is
  and as shampoo's init does, and the other file of the rule is still
  written. The report lists the rules and checks with the policies, each
  in "written" or "kept" by its path from the root of the repository, in
  no order this feature decides.

  @sha:f60e407c9864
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

  @sha:3ddef7976ef0
  Scenario: The recommended policies hold shampoo's texts and are marked for review
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And every policy under ".shampoo/policies/" holds shampoo's recommended text and is marked for review

  @sha:b14a559fd91d
  Scenario: The recommended policies are the ones aoni policies prints
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And "aoni policies" prints every policy under ".shampoo/policies/"

  @sha:ee63d81ede37
  Scenario: init reports the files it wrote
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And stdout is JSON whose "written" lists the files under ".shampoo/"
    And stdout is JSON whose "kept" is empty

  @sha:014026523dfe
  Scenario: A file that exists is kept
    Given a git repository on the branch "add-greeting"
    And a policy "functions" written by hand
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And the policy "functions" is the one written by hand
    And stdout is JSON whose "kept" is ".shampoo/policies/functions.toml" alone
    And stdout is JSON whose "written" has ".shampoo/policies/tests.toml"

  @sha:2010444d431e
  Scenario: Nothing is written outside .shampoo/
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And nothing is written outside ".shampoo/"

  @sha:06eaa0cddcd3
  Scenario: Run from a directory of the repository, init writes at its root
    Given a git repository with "docs/guide.md" committed on the branch "master"
    When the agent runs "aoni init" with no input from the directory "docs"
    Then the exit code is 0
    And the file ".shampoo/policies/tests.toml" exists
    And the file "docs/.shampoo" does not exist

  @sha:402a98225159
  Scenario: Outside a git repository nothing is written
    Given a directory that is not a git repository
    When the agent runs "aoni init" with no input
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And stderr does not contain "usage: aoni"
    And nothing is written in the directory

  @sha:f4063c5d249b
  Scenario: Each recommended rule given is written with its check as shampoo writes them
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the checks shampoo's init was given in "shampoo_init"
    Then the exit code is 0
    And the rules and checks under ".shampoo/" are byte for byte the ones shampoo's init wrote in "shampoo_init"
    And stderr is empty

  @sha:036df562483a
  Scenario: Paths given empty are not written, as shampoo writes them
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the checks shampoo's init was given in "shampoo_init_empty_paths"
    Then the exit code is 0
    And the rules and checks under ".shampoo/" are byte for byte the ones shampoo's init wrote in "shampoo_init_empty_paths"
    And stderr is empty

  @sha:c731ce5535dd
  Scenario Outline: A size given empty is small, as shampoo writes it
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the checks shampoo's init was given in "shampoo_init_empty_size" as "<input>"
    Then the exit code is 0
    And the rules and checks under ".shampoo/" are byte for byte the ones shampoo's init wrote in "shampoo_init_empty_size"
    And stderr is empty

    Examples:
      | input           |
      | input.json      |
      | null-input.json |

  @sha:84acb74bdc0c
  Scenario: A recommended rule whose check is not given is not written
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the input {"checks": {"lint": {"command": "make lint"}}}
    Then the exit code is 0
    And the files under ".shampoo/" are
      """
      .shampoo/checks/lint.toml
      .shampoo/rules/lint.toml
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

  @sha:ba2a38762127
  Scenario Outline: Input that gives no check writes only the policies
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the input <input>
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

    Examples:
      | input          |
      | {}             |
      | {"checks": {}} |

  @sha:06547a7c7022
  Scenario: init reports the rule and the check it wrote
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the input {"checks": {"lint": {"command": "make lint"}}}
    Then the exit code is 0
    And stdout is JSON whose "written" lists the files under ".shampoo/"
    And stdout is JSON whose "written" has ".shampoo/rules/lint.toml"
    And stdout is JSON whose "written" has ".shampoo/checks/lint.toml"
    And stdout is JSON whose "kept" is empty

  @sha:59c78ff9fab6
  Scenario: A rule that exists is kept and its check is written
    Given a git repository on the branch "add-greeting"
    And a rule "lint" written by hand
    When the agent runs "aoni init" with the input {"checks": {"lint": {"command": "make lint"}}}
    Then the exit code is 0
    And the rule "lint" is the one written by hand
    And stdout is JSON whose "kept" is ".shampoo/rules/lint.toml" alone
    And stdout is JSON whose "written" has ".shampoo/checks/lint.toml"

  @sha:b6f7cbfc2123
  Scenario: A check that exists is kept and its rule is written
    Given a git repository on the branch "add-greeting"
    And a check "lint" written by hand
    When the agent runs "aoni init" with the input {"checks": {"lint": {"command": "make lint"}}}
    Then the exit code is 0
    And the check "lint" is the one written by hand
    And stdout is JSON whose "kept" is ".shampoo/checks/lint.toml" alone
    And stdout is JSON whose "written" has ".shampoo/rules/lint.toml"

  @sha:69c2604ce1a8
  Scenario Outline: A project set up by init is guarded by the check it was given
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And "aoni init" has been run with the input {"checks": {"lint": {"command": "<command>"}}}
    When the agent runs "aoni guard task"
    Then the exit code is <code>
    And "aoni next" reports the state "<state>"

    Examples:
      | command | code | state       |
      | true    | 0    | AgentReview |
      | false   | 1    | Editing     |

  @sha:60adb49327df
  Scenario Outline: Input that is refused writes nothing
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the input <input>
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And stderr does not contain "usage: aoni"
    And nothing is written in the repository

    Examples:
      | input                                                                             |
      | {"checks": {"style": {"command": "make style"}}}                                  |
      | {"checks": {"lint": {"command": "make lint"}, "style": {"command": "make style"}}} |
      | {"checks": {"lint": {"command": ""}}}                                             |
      | {"checks": {"lint": {}}}                                                          |
      | {"checks": {"lint": {"command": "make lint", "size": "huge"}}}                    |
      | {"checks": {"lint": {"command": "make lint", "timeout": 60}}}                     |
      | {"checks": {"lint": {"command": 3}}}                                              |
      | {"checks": {"lint": {"command": "make lint", "size": 1}}}                         |
      | {"checks": {"small-tests": {"command": "go test ./...", "paths": "**/*.go"}}}     |
      | {"tasks": "todo.md", "checks": {"lint": {"command": "make lint"}}}                |
      | {"checks": ["lint"]}                                                              |
      | not JSON                                                                          |

  @sha:0413c99d9f23
  Scenario Outline: With no policy marked for review init says so on stderr
    Given a git repository on the branch "add-greeting"
    And every recommended policy written by hand with <review>
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And stderr contains "AgentReview"
    And stderr contains "review = true"
    And stderr contains ".shampoo/policies/"
    And stderr does not contain "no review phase"

    Examples:
      | review           |
      | no "review"      |
      | "review" false   |

  @sha:0a54faace6be
  Scenario: With no policy marked for review the report is unchanged
    Given a git repository on the branch "add-greeting"
    And every recommended policy written by hand with no "review"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And stdout is JSON whose "kept" lists the files under ".shampoo/"
    And stdout is JSON whose "written" is empty

  @sha:e2d176a29eb8
  Scenario: A recommended policy init writes is marked for review
    Given a git repository on the branch "add-greeting"
    And every recommended policy but "tests" written by hand with no "review"
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And stdout is JSON whose "written" is ".shampoo/policies/tests.toml" alone
    And stderr is empty

  @sha:d22f69d04314
  Scenario Outline: A policy kept from before init that is marked for review counts
    Given a git repository on the branch "add-greeting"
    And every recommended policy written by hand with no "review"
    And a policy "<policy>" written by hand marked for review
    When the agent runs "aoni init" with no input
    Then the exit code is 0
    And stderr is empty

    Examples:
      | policy    |
      | functions |
      | naming    |

  @sha:dada69e54773
  Scenario Outline: A policy aoni does not take is its own failure and nothing is written
    Given a git repository on the branch "add-greeting"
    And a policy "naming" <shape>
    When the agent runs "aoni init" with no input
    Then the exit code is 2
    And stdout is empty
    And stderr contains ".shampoo/policies/naming.toml"
    And stderr does not contain "usage: aoni"
    And the files under ".shampoo/" are
      """
      .shampoo/policies/naming.toml
      """

    Examples:
      | shape                     |
      | that is not TOML          |
      | whose review is a string  |

  @sha:eaf952ae7f97
  Scenario: The exceptions of lint are written on its rule as shampoo writes them
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the checks shampoo's init was given in "shampoo_init_exceptions"
    Then the exit code is 0
    And the rules and checks under ".shampoo/" are byte for byte the ones shampoo's init wrote in "shampoo_init_exceptions"
    And stderr is empty

  @sha:38e7af155098
  Scenario Outline: Exceptions given empty are not written, as shampoo writes them
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the checks shampoo's init was given in "shampoo_init_empty_exceptions" as "<input>"
    Then the exit code is 0
    And the rules and checks under ".shampoo/" are byte for byte the ones shampoo's init wrote in "shampoo_init_empty_exceptions"
    And stderr is empty

    Examples:
      | input           |
      | input.json      |
      | null-input.json |

  @sha:e02ce45401c1
  Scenario Outline: A project set up by init counts the exceptions of lint
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a script "lint.sh" that writes <lines> lines to "out/exceptions/lint.txt"
    And "aoni init" has been run with the input {"checks": {"lint": {"command": "sh lint.sh", "exceptions": "out/exceptions/lint.txt"}}}
    When the agent runs "aoni guard task"
    Then the exit code is <code>
    And "aoni next" reports the state "<state>"

    Examples:
      | lines | code | state       |
      | 3     | 0    | AgentReview |
      | 4     | 1    | Stuck       |

  @sha:54946e3c8493
  Scenario Outline: Exceptions that are refused write nothing
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the input <input>
    Then the exit code is 2
    And stdout is empty
    And stderr is not empty
    And stderr does not contain "usage: aoni"
    And nothing is written in the repository

    Examples:
      | input                                                                                              |
      | {"checks": {"small-tests": {"command": "go test ./...", "exceptions": "out/exceptions/lint.txt"}}} |
      | {"checks": {"lint": {"command": "make lint", "exceptions": 3}}}                                    |
      | {"checks": {"lint": {"command": "make lint", "exceptions": ["out/exceptions/lint.txt"]}}}          |
      | {"checks": {"lint": {"command": "make lint", "exceptions": {"file": "out/exceptions/lint.txt"}}}}  |
      | {"checks": {"lint": {"command": "make lint", "exceptions": "/tmp/lint.txt"}}}                      |
      | {"checks": {"lint": {"command": "make lint", "exceptions": "../lint.txt"}}}                        |
      | {"checks": {"lint": {"command": "make lint", "exceptions": "out/../../lint.txt"}}}                 |

  @skip
  @sha:e91d22a0afbb
  Scenario: The views given are written to the settings
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the input {"views": [{"show": "screenshot", "in": "HTML", "paths": ["web/**"]}, {"show": "diagram", "when": "the change alters the flow of a process"}, {"show": "diff", "in": "difit"}]}
    Then the exit code is 0
    And the settings file holds the views [{"show": "screenshot", "in": "HTML", "paths": ["web/**"]}, {"show": "diagram", "when": "the change alters the flow of a process"}, {"show": "diff", "in": "difit"}] alone
    And stdout is JSON whose "written" lists the files under ".shampoo/"
    And stdout is JSON whose "written" has ".shampoo/settings.toml"
    And stdout is JSON whose "kept" is empty

  @skip
  @sha:5c54a36e7eea
  Scenario: A project set up by init with views is shown its change in them
    Given a git repository on the branch "add-greeting"
    And "aoni init" has been run with the input {"views": [{"show": "overview"}, {"show": "screenshot", "in": "HTML", "changed-lines": 1000}, {"show": "diagram", "when": "the change alters the flow of a process"}, {"show": "diff", "in": "difit"}]}
    And the scope of the change has been agreed
    And "greeting.txt" changed and committed on the branch
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni next"
    Then the exit code is 0
    And stdout is JSON whose "action" is "human-review"
    And the "prompt" on stdout contains "- overview"
    And the "prompt" on stdout contains "- diff in difit"
    And the "prompt" on stdout has "- overview" before "- diff in difit"
    And the "prompt" on stdout contains "- diagram, when the change alters the flow of a process"
    And the "prompt" on stdout does not contain "- screenshot in HTML"

  @skip
  @sha:969805e37312
  Scenario: An empty list of views writes no settings
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni init" with the input {"views": []}
    Then the exit code is 0
    And the file ".shampoo/settings.toml" does not exist

  @skip
  @sha:9d1d4c630177
  Scenario: Settings that exist are kept and no view is written into them
    Given a git repository on the branch "add-greeting"
    And a settings file committed on the branch with
      """
      [state-machine.human-review]
      guide = "Open the change in difit and walk the human through each file"
      """
    When the agent runs "aoni init" with the input {"views": [{"show": "diff", "in": "difit"}]}
    Then the exit code is 0
    And the settings file is the one committed on the branch
    And stdout is JSON whose "kept" is ".shampoo/settings.toml" alone
