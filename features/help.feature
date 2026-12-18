Feature: Printing what the commands do
  aoni help prints what each command of aoni does, to stdout, and exits 0.
  shampoo has it as `shampoo help` (its features/help.feature), and a
  command shampoo already has keeps shampoo's name and shape in aoni
  (#119: what shampoo has, aoni does the same way; the decisions policy),
  so aoni takes the three spellings shampoo takes: `help`, `-h` and
  `--help`. Today aoni takes none of them: `aoni help` is an unknown
  command and `-h` and `--help` are flags it does not define, and each
  exits 2 with an error on stderr.

  The help goes to stdout with exit 0, as shampoo's does: asking for help
  is not a failure, so it is not exit 2, which docs/requirements.md keeps
  for aoni's own failure; and it is plain text, for a human or an agent to
  read, as aoni policies prints plain text on stdout (policies.feature)
  and shampoo's help is not JSON. Nothing goes to stderr.

  The help names every command aoni has, each as it is typed: aoni next,
  agree, ask, answer, guard task, guard edit, hook task, hook edit,
  review, approve, screen, policies, init and version, and aoni help
  itself, as shampoo's help names each of shampoo's commands, `shampoo
  version` among them. aoni version (version.feature) and aoni init
  (init.feature) are commands too, so the help names them. The scenarios
  check that each command is named, and fix nothing else of the text:
  what each line says of its command, the order and the layout are the
  implementation's, as shampoo's help.feature fixes no more than the
  commands named.

  aoni help is the only behaviour this feature adds. What aoni version
  prints is not part of it: version.feature fixes that. A usage error
  stays as it is today: an unknown command and an unknown flag exit 2,
  print nothing to stdout and say so on stderr, an unknown command with
  aoni's usage line, as an error of aoni itself
  (docs/requirements.md). No scenario covered them before this feature;
  the guards below keep them, so that taking `help`, `-h` and `--help`
  does not turn every unknown command or flag into the help.

  @skip
  @sha:30bc072bdb83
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
    And stdout contains "aoni screen"
    And stdout contains "aoni policies"
    And stdout contains "aoni init"
    And stdout contains "aoni version"
    And stdout contains "aoni help"
    And stderr is empty

    Examples:
      | argument |
      | help     |
      | -h       |
      | --help   |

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
