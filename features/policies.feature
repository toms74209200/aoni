Feature: Giving the agent the policies of the project
  aoni policies prints every policy of .shampoo/policies/ for the agent at
  the start of a session, with how to ask a human. docs/design.md 4.4
  invariant 1 rests on it: the agent does not decide what has not been
  agreed, and what counts as a decision is whatever the policies do not
  settle, so the agent must know the policies to know what it may decide.
  shampoo gives them with `shampoo policies`, and with
  `shampoo policies --json` from the SessionStart hook of Claude Code
  (its features/policies.feature); aoni does the same under the same name
  and in the same shapes (#119: what shampoo has, aoni does the same way;
  the decisions policy: a command shampoo already has keeps shampoo's name
  and shape), so the hook of a project moves from one to the other by its
  command alone.

  aoni policies prints plain text, for a human or an agent to read, as
  shampoo does: the heading "# Policies of this project
  (.shampoo/policies/)", then each policy under "## <id>", its id being
  the name of its file without ".toml", with its "text" and, when it has
  one, its "example" after it; then the part on asking a human. The
  heading is printed only when there is a policy, as in shampoo. Every
  policy is printed, whether it is marked for review or not: shampoo
  prints them all the same, and marks none, since the agent that does the
  work follows every policy, and the policies marked for review are given
  to the reviewer by aoni next in AgentReview (next.feature). The text is
  for the agent and for a human, so it is not JSON, as shampoo's is not.

  aoni policies --json prints one JSON object on stdout for the
  SessionStart hook of Claude Code: {"hookSpecificOutput":
  {"hookEventName": "SessionStart", "additionalContext": <the text>}},
  the text being what aoni policies prints, as in shampoo
  (docs/requirements.md: what the agent reads goes to stdout as JSON).
  Next to it the object has "additional_context", the same text, for the
  sessionStart hook of Cursor, as shampoo 0.0.9 gives it, and nothing
  else: Codex CLI and Gemini CLI read "hookSpecificOutput" as Claude Code
  does, so one command answers the hooks of every agent the aoni-init
  skill wires, as hook.feature answers theirs (docs/requirements.md:
  supporting other agents needs a layer that absorbs the differences in
  hook input and output).

  The part on asking a human is aoni's, not shampoo's, as the way of
  asking differs. shampoo tells the agent to decide, go on and ask with
  `shampoo ask` without waiting for the answer. In aoni the agent does not
  decide what the policies and the agreed scope leave open: it asks with
  `aoni ask`, giving on stdin {"decision", "alternatives", "tradeoffs"}
  as ask.feature reads them, and the change stays in Asking, where work
  stops until a human answers (docs/design.md 4.3, Asking, and 4.4
  invariants 1 and 5). So the part is headed "# Asking a human (aoni)",
  names `aoni ask` and the three fields with what each holds, says that
  the change waits in Asking until the answer comes, and says nothing of
  shampoo ask nor of going on without waiting.

  aoni reads the policies, .shampoo/policies/*.toml, from the working
  tree, in the order of their names, as shampoo does and as aoni next does
  in AgentReview. A policy is a "text", a string that is not empty, with
  an optional "example", a string, and an optional "review", a boolean,
  as shampoo reads them. aoni policies acts on "text" and "example", and
  accepts and ignores "review", which aoni next acts on. A policy file
  that is not TOML, a "text" that is absent, empty or not a string, an
  "example" that is not a string, a "review" that is not a boolean, a key
  other than these three and an id not of the form shampoo takes are
  aoni's own failure, as an invalid policy is shampoo's workflow failure
  and a malformed .shampoo/ file is aoni's own failure everywhere else:
  aoni exits 2, prints nothing on stdout, with or without --json, and
  names the file on stderr (docs/requirements.md: anything but 0 and 1
  when aoni itself fails, explanations for humans on stderr). The last
  two are failures because shampoo fails on them: it rejects a key it
  does not know ("invalid policy: <id>: unknown fields [<key>]") and an id
  that is not words of lowercase letters and digits joined by single
  hyphens (^[a-z0-9]+(-[a-z0-9]+)*$), each with exit 2, so a policy aoni
  takes is one shampoo takes too. A missing
  .shampoo/policies/ and one that holds no policy are no failure: aoni
  policies prints the part on asking a human alone and exits 0, as
  shampoo does, since a project may have no policies yet and asking still
  applies.

  The policies belong to the project, not to a change, so aoni policies
  prints them on any branch and in any state, on the default branch and
  on a detached HEAD among them, as a session starts wherever the agent
  is, and it records nothing in the ledger. It does not read the input of
  the hook on stdin: no behaviour here needs it, as the text is the same
  whatever started the session and whichever agent runs the hook.

  @sha:ab75340ea912
  Scenario: Every policy is printed with its id and its text
    Given a git repository on the branch "add-greeting"
    And a policy "layout"
    And a policy "tests" for review
    And a policy "naming" not for review
    When the agent runs "aoni policies"
    Then the exit code is 0
    And stdout has the line "# Policies of this project (.shampoo/policies/)"
    And stdout has the line "## layout"
    And stdout has the line "The policy layout."
    And stdout has the line "## tests"
    And stdout has the line "The policy tests."
    And stdout has the line "## naming"
    And stdout has the line "The policy naming."
    And stderr is empty
    And "aoni next" still reports the state "Scoping"

  @sha:30d9350ee885
  Scenario: The policies are printed in the order of their names
    Given a git repository on the branch "add-greeting"
    And a policy "tests"
    And a policy "layout"
    And a policy "functions"
    When the agent runs "aoni policies"
    Then the exit code is 0
    And stdout has the lines "## functions", "## layout" and "## tests" in this order

  @sha:0c583d2ef0ee
  Scenario: A policy is printed with its example
    Given a git repository on the branch "add-greeting"
    And a policy "functions" with an example
    When the agent runs "aoni policies"
    Then the exit code is 0
    And stdout has the line "The policy functions."
    And stdout has the line "fmt.Println(greeting)"

  @sha:19f111f97093
  Scenario: Asking a human with aoni ask follows the policies
    Given a git repository on the branch "add-greeting"
    And a policy "layout"
    When the agent runs "aoni policies"
    Then the exit code is 0
    And stdout has the lines "## layout" and "# Asking a human (aoni)" in this order
    And stdout contains "aoni ask"
    And stdout contains the JSON key "decision"
    And stdout contains the JSON key "alternatives"
    And stdout contains the JSON key "tradeoffs"
    And stdout contains "in Asking"
    And stdout contains "until the answer comes"
    And stdout does not contain "shampoo ask"
    And stdout does not contain "without waiting"

  @sha:0729a9e3bb07
  Scenario Outline: Without a policy only asking a human is printed
    Given a git repository on the branch "add-greeting"
    And <policies>
    When the agent runs "aoni policies"
    Then the exit code is 0
    And stdout has the line "# Asking a human (aoni)"
    And stdout contains "aoni ask"
    And stdout does not contain "# Policies of this project"
    And stderr is empty

    Examples:
      | policies                                  |
      | no directory ".shampoo/policies/"         |
      | an empty directory ".shampoo/policies/"   |

  @skip
  @sha:db194566b8eb
  Scenario: The policies answer the SessionStart hook in JSON
    Given a git repository on the branch "add-greeting"
    And a policy "layout"
    And a policy "functions" for review with an example
    When the agent runs "aoni policies --json"
    Then the exit code is 0
    And stdout is JSON with the keys "hookSpecificOutput" and "additional_context" alone
    And stdout is JSON whose "hookSpecificOutput" is the SessionStart context of what "aoni policies" prints
    And stdout is JSON whose "additional_context" is what "aoni policies" prints

  @sha:5edbd7d3bfc3
  Scenario: Without a policy the SessionStart hook is given asking a human
    Given a git repository on the branch "add-greeting"
    And no directory ".shampoo/policies/"
    When the agent runs "aoni policies --json"
    Then the exit code is 0
    And stdout is JSON whose "hookSpecificOutput" is the SessionStart context of what "aoni policies" prints

  @sha:2563ccd21cbf
  Scenario Outline: The policies are printed outside a change
    Given <repository>
    And a policy "layout"
    When the agent runs "aoni policies"
    Then the exit code is 0
    And stdout has the line "## layout"

    Examples:
      | repository                                             |
      | a clone of a repository whose default branch is "trunk" |
      | a git repository on a detached HEAD                    |

  @sha:fbc4e09e9e81
  Scenario Outline: A malformed policy is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And a policy "layout"
    And a policy "tests" <shape>
    When the agent runs "aoni <command>"
    Then the exit code is 2
    And stdout is empty
    And stderr contains ".shampoo/policies/tests.toml"

    Examples:
      | shape                          | command         |
      | that is not TOML               | policies        |
      | that is not TOML               | policies --json |
      | without a text                 | policies --json |
      | whose text is empty            | policies --json |
      | whose text is not a string     | policies --json |
      | whose example is not a string  | policies --json |
      | whose review is a string       | policies --json |
      | with an unknown key            | policies        |
      | with an unknown key            | policies --json |

  @sha:00b8a3ebf4d7
  Scenario: A policy whose id joins words with hyphens is printed
    Given a git repository on the branch "add-greeting"
    And a policy "unit-tests"
    When the agent runs "aoni policies"
    Then the exit code is 0
    And stdout has the line "## unit-tests"
    And stdout has the line "The policy unit-tests."
    And stderr is empty

  @sha:c4a382f7dbd0
  Scenario Outline: A policy whose id is not of shampoo's form is aoni's own failure
    Given a git repository on the branch "add-greeting"
    And a policy "layout"
    And a policy "<id>"
    When the agent runs "aoni policies --json"
    Then the exit code is 2
    And stdout is empty
    And stderr contains ".shampoo/policies/<id>.toml"

    Examples:
      | id          |
      | Tests       |
      | unit_tests  |
      | unit--tests |
      | -tests      |
      | tests-      |
