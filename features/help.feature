Feature: Printing what the commands do
  aoni help prints what each command of aoni does, to stdout, and exits 0.
  shampoo has it as `shampoo help` (its features/help.feature), and a
  command shampoo already has keeps shampoo's name and shape in aoni
  (#119: what shampoo has, aoni does the same way; the decisions policy),
  so aoni takes the three spellings shampoo takes: `help`, `-h` and
  `--help`. Before this feature aoni took none of them: `aoni help` was
  an unknown command and `-h` and `--help` were flags it did not define,
  and each exited 2 with an error on stderr.

  The help goes to stdout with exit 0, as shampoo's does: asking for help
  is not a failure, so it is not exit 2, which docs/requirements.md keeps
  for aoni's own failure; and it is plain text, for a human or an agent to
  read, as aoni policies prints plain text on stdout (policies.feature)
  and shampoo's help is not JSON. Nothing goes to stderr.

  The help names every command aoni has, each as it is typed: aoni next,
  agree, ask, answer, guard task, guard edit, hook task, hook edit,
  review, approve, policies, telemetry, telemetry sync, telemetry archive,
  init and version, and aoni help itself, as shampoo's help names each of
  shampoo's commands, `shampoo version` among them. aoni version
  (version.feature) and aoni init (init.feature) are commands too, so the
  help names them. The scenarios check that each command is named, and fix
  nothing else of the text: what each line says of its command, the order
  and the layout are the implementation's, as shampoo's help.feature fixes
  no more than the commands named.

  The help also names the flags of aoni next, --wait and --timeout
  (next.feature), as it names the flags of aoni review: an agent learns
  from the help that aoni next can wait for it. The scenario checks that
  each flag is named, and fixes nothing else of the text.

  aoni help is the only behaviour this feature adds. What aoni version
  prints is not part of it: version.feature fixes that. A usage error
  stays as it is today: an unknown command and an unknown flag exit 2,
  print nothing to stdout and say so on stderr, an unknown command with
  aoni's usage line, as an error of aoni itself
  (docs/requirements.md). No scenario covered them before this feature;
  the guards below keep them, so that taking `help`, `-h` and `--help`
  does not turn every unknown command or flag into the help.

  A help flag after a command, such as `aoni next -h`, `aoni review
  --help` or `aoni help -h`, is a usage error, as it is in shampoo 0.0.9:
  `shampoo <command> -h` and `shampoo <command> --help` exit 2, print
  nothing to stdout and print shampoo's usage line on stderr, for every
  command shampoo has, and print no help of the command, whole or its own.
  shampoo takes `help`, `-h` and `--help` only alone (#119: what shampoo
  has, aoni does the same way). shampoo does so before it reads stdin: its
  ask, review and init exit 2 at once with stdin left open and write
  nothing, so aoni agree, ask, answer, review and init do not wait for
  stdin either; the scenario leaves stdin open, so that a command that
  read it would not end. aoni does so for every command, aoni review
  among them, which once exited 1 for its own usage error; 1 is for the
  agent's work (docs/requirements.md), and a flag aoni does not take is
  aoni's usage, exit 2, as for every other command. Of stderr the
  scenario fixes only that it is aoni's usage, as the guards above do.

  @sha:89ae6bc61e87
  Scenario Outline: The help names every command for each of its spellings
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni <argument>"
    Then the exit code is 0
    And stdout contains "aoni next"
    And stdout contains "aoni agree"
    And stdout contains "aoni ask"
    And stdout contains "aoni answer"
    And stdout contains "aoni guard task"
    And stdout contains "aoni guard edit"
    And stdout contains "aoni hook task"
    And stdout contains "aoni hook edit"
    And stdout contains "aoni review"
    And stdout contains "aoni approve"
    And stdout contains "aoni policies"
    And stdout contains "aoni telemetry"
    And stdout contains "aoni init"
    And stdout contains "aoni version"
    And stdout contains "aoni help"
    And stderr is empty

    Examples:
      | argument |
      | help     |
      | -h       |
      | --help   |

  @sha:cd93004988f4
  Scenario: The help names the flags of aoni next
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni help"
    Then the exit code is 0
    And stdout contains "--wait"
    And stdout contains "--timeout"

  @skip
  @sha:d3f02aa34776
  Scenario: The help names the command that shares the telemetry
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni help"
    Then the exit code is 0
    And stdout contains "aoni telemetry sync"

  @skip
  @sha:fc2e35481aa9
  Scenario: The help names the command that archives the telemetry
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni help"
    Then the exit code is 0
    And stdout contains "aoni telemetry archive"

  @sha:dac2f3fd5999
  Scenario: An unknown command is a usage error
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni greet"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "usage: aoni"

  @sha:e7831c7cf5ba
  Scenario: An unknown flag is a usage error
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni --greet"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "-greet"

  @sha:718518f3d3b2
  Scenario Outline: A help flag after a command is a usage error
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni <command> <flag>" leaving stdin open
    Then the exit code is 2
    And stdout is empty
    And stderr contains "usage: aoni"

    Examples:
      | command    | flag   |
      | next       | -h     |
      | next       | --help |
      | agree      | -h     |
      | agree      | --help |
      | ask        | -h     |
      | ask        | --help |
      | answer     | -h     |
      | answer     | --help |
      | guard task | -h     |
      | guard task | --help |
      | guard edit | -h     |
      | guard edit | --help |
      | hook task  | -h     |
      | hook task  | --help |
      | hook edit  | -h     |
      | hook edit  | --help |
      | review     | -h     |
      | review     | --help |
      | approve    | -h     |
      | approve    | --help |
      | policies   | -h     |
      | policies   | --help |
      | telemetry  | -h     |
      | telemetry  | --help |
      | init       | -h     |
      | init       | --help |
      | version    | -h     |
      | version    | --help |
      | help       | -h     |
      | help       | --help |
