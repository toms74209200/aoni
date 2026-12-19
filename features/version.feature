Feature: Printing the version
  aoni version prints the version of the build, to stdout, and exits 0.
  shampoo has it as `shampoo version` (its features/help.feature), and a
  command shampoo already has keeps shampoo's name and shape in aoni
  (#119: what shampoo has, aoni does the same way; the decisions policy),
  so aoni takes the three spellings shampoo takes: `version`, `-v` and
  `--version`. Before this feature aoni took none of them: `aoni version`
  was an unknown command and `-v` and `--version` were flags it did not
  define, and each exited 2 with an error on stderr.

  The version goes to stdout with exit 0, as shampoo's does: asking for
  the version is not a failure, as asking for help is not
  (help.feature). It is the version alone on one line, as shampoo prints
  it, so that a script reads it as it is. Nothing goes to stderr.

  A release build prints its tag, and any other build prints `dev`, as
  shampoo does. The version is set when aoni is built, not read at run
  time: aoni has a variable `Version` in internal/cli whose value is
  `dev`, and a release sets it through the linker,
  `-ldflags "-X github.com/toms74209200/aoni/internal/cli.Version=<tag>"`,
  as shampoo's release sets its own `internal/cli.Version` to the tag
  (github.ref_name) in its .github/workflows/job-release.yml. The tag is
  printed as it is given: shampoo's tags, such as 0.0.9, have no leading
  v, and the scenario's tag 1.2.3 has none either. The scenarios build
  aoni as a release in that same way, with the tag given to the linker,
  and every other scenario runs the binary built with no tag, which is
  any other build. aoni's release workflow,
  .github/workflows/job-release.yml, sets that variable to the tag
  (github.ref_name) as shampoo's does; making it was not this feature,
  which fixes only the variable a release sets.

  aoni version is the only behaviour this feature adds. Since the help
  names every command aoni has (help.feature), the help names aoni
  version too, and that scenario of help.feature changes with this
  feature.

  @sha:622612cb1708
  Scenario Outline: The version of a release build is printed for each of its spellings
    Given a git repository on the branch "add-greeting"
    And aoni built as the release "1.2.3"
    When the agent runs "aoni <argument>"
    Then the exit code is 0
    And stdout is "1.2.3"
    And stderr is empty

    Examples:
      | argument  |
      | version   |
      | -v        |
      | --version |

  @sha:b887c4356dd9
  Scenario: A build that is not a release prints dev as its version
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni version"
    Then the exit code is 0
    And stdout is "dev"
    And stderr is empty
