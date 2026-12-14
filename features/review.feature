Feature: Recording the findings of AgentReview
  aoni review reads the findings of the reviewer from stdin, as
  {"findings": [...]}, and records them for the change on the current
  branch in AgentReview. Each finding has a severity and the fields of its
  severity: a must finding its policy, at, evidence and fix; a task finding
  its title and cases; an imo finding its alternative and tradeoff; a nit
  finding its fix. Each place in at is a line of a file, {"file", "line"},
  with "side": "old" for a removed line, or a commit, {"commit"}, with
  "body-line" for a line of its message. A must finding may name in
  caused_by the places of the change that cause it, in the same shape.
  An error in at or caused_by names its path, such as findings[0].at. A
  must finding sends the change back to Editing. With no
  must finding, the change leaves AgentReview once no task, imo or nit
  finding is left to settle. It moves to Committing, with the approval
  of its working tree recorded as aoni approve records it, when for
  every file it changes from the commit its branch was created from
  the strictest human_review among the applying rules of
  .shampoo/rules/<rule>.toml that concern the file is "never";
  otherwise it moves to HumanReview. A file no applying rule concerns
  counts as "always". A rule concerns the files of its paths, and
  applies when the judge of the rule maps the exit code of its check,
  .shampoo/checks/<check>.toml, run once after the checks it needs, to
  "applies". A rule whose check or judge exits with a code mapped to
  "workflow-failure", directly or through "other", misbehaved and does
  not apply: it is told to the human on stderr, with the rule and what
  it printed. Files under .shampoo/ or .github/ always move the change
  to HumanReview, whatever rule concerns them. aoni reads the rules in the order of their names, as
  shampoo does, and the order does not change the requirement.
  In AgentReview, aoni next lists the findings
  of the latest review under "findings", each with its "id", its
  position in the review counted from 1, and with its "resolution" once
  settled. The agent that did the work settles a task, imo or nit finding
  with aoni review --resolve <id> accepted|declined. A new review in
  AgentReview supersedes the latest one, as in shampoo: its findings take
  the place of the findings of the latest review and their settlements,
  whether they were settled or not.

  @sha:7c6ce833f766
  Scenario: On the default branch there is no change to review
    Given a clone of a repository whose default branch is "trunk"
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:cb96dfb7ab07
  Scenario: On a detached HEAD there is no change to review
    Given a git repository on a detached HEAD
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty

  @sha:aab5ebdb1a8e
  Scenario: A review with no findings moves the change to HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:82352175d2c0
  Scenario: A review with a must finding sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:0a82dc92f045
  Scenario: A review with a must finding among other findings sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding and a nit finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

  @sha:9fd3afae6f0d
  Scenario Outline: A review with only a finding to settle keeps the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"

    Examples:
      | severity |
      | task     |
      | imo      |
      | nit      |

  @sha:688bb9fd97e0
  Scenario: Reviewing in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:4da5f3744e9b
  Scenario: Reviewing in Editing leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:e1ddf827cda4
  Scenario: Reviewing in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni review" with no findings
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:932b3491df36
  Scenario: Reviewing again in HumanReview leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found no findings
    When the agent runs "aoni review" with a must finding
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"

  @sha:14de7d57e2b4
  Scenario: Reviewing with no input leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no input
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"

  @sha:23602223894e
  Scenario: Reviewing with input that is not JSON leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with findings that are not JSON
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"

  @sha:73cbabbf0039
  Scenario: Reviewing with JSON that is not an object leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with findings inside a JSON array
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"

  @sha:4c43474aa697
  Scenario: Reviewing without the list of findings leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with an empty JSON object
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings"
    And "aoni next" still reports the state "AgentReview"

  @sha:b1ef8d0b3b06
  Scenario: Reviewing with a finding of an unknown severity leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a "should" finding
    Then the exit code is 1
    And stdout is empty
    And stderr contains "should"
    And "aoni next" still reports the state "AgentReview"

  @sha:0d20ee361fb5
  Scenario: Reviewing with a finding without a severity leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a finding without a severity
    Then the exit code is 1
    And stdout is empty
    And stderr contains "severity"
    And "aoni next" still reports the state "AgentReview"

  @sha:29691b8fe5b1
  Scenario Outline: Reviewing with a finding without a field of its severity leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding but no <field>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<field>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity | field       |
      | must     | policy      |
      | must     | at          |
      | must     | evidence    |
      | must     | fix         |
      | task     | title       |
      | task     | cases       |
      | imo      | alternative |
      | imo      | tradeoff    |
      | nit      | fix         |

  @sha:e42243a81968
  Scenario Outline: Reviewing with a finding with an empty field leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding but an empty <field>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<field>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity | field       |
      | must     | policy      |
      | must     | at          |
      | must     | evidence    |
      | must     | fix         |
      | task     | title       |
      | task     | cases       |
      | imo      | alternative |
      | imo      | tradeoff    |
      | nit      | fix         |

  @sha:0a5bd08cfcc9
  Scenario Outline: Reviewing with a finding with a field of the wrong type leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding but <field> of the wrong type
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<field>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity | field       |
      | must     | policy      |
      | must     | at          |
      | must     | evidence    |
      | must     | fix         |
      | task     | title       |
      | task     | cases       |
      | imo      | alternative |
      | imo      | tradeoff    |
      | nit      | fix         |

  @sha:564019796621
  Scenario Outline: Reviewing with a finding with a field not of its severity leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding with an extra <field>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "<field>"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity | field    |
      | must     | title    |
      | task     | fix      |
      | imo      | evidence |
      | nit      | title    |

  @sha:cb4ddc098cc5
  Scenario: Reviewing with findings that are not a list leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with findings in an object
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings"
    And "aoni next" still reports the state "AgentReview"

  @sha:90405f5f7bb4
  Scenario: Reviewing with a finding that is not an object leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a finding that is a string
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings"
    And "aoni next" still reports the state "AgentReview"

  @sha:240038be7cc4
  Scenario: Reviewing with a severity of the wrong type leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a finding whose severity is a number
    Then the exit code is 1
    And stdout is empty
    And stderr contains "severity"
    And "aoni next" still reports the state "AgentReview"

  @sha:55cf0b83e167
  Scenario Outline: A review with a must finding at any kind of place sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding at <place>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | place                      |
      | a line                     |
      | a removed line             |
      | a commit                   |
      | a line of a commit message |

  @sha:8a7080c8cb74
  Scenario Outline: Reviewing with a must finding at a place of the wrong shape leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding at <place>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].at"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | place                                           |
      | an empty object                                 |
      | a file without a line                           |
      | a line without a file                           |
      | a line that is not a number                     |
      | a line on an unknown side                       |
      | a line with a commit                            |
      | a commit with a side                            |
      | a line of a commit message that is not a number |
      | a string                                        |

  @sha:2f2934df3d4a
  Scenario Outline: A review with a must finding caused by any kind of place sends the change back to Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding caused by <cause>
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Editing"

    Examples:
      | cause                      |
      | a line                     |
      | a removed line             |
      | a commit                   |
      | a line of a commit message |

  @sha:68f9b0781744
  Scenario Outline: Reviewing with a must finding with caused_by of the wrong shape leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a must finding caused by <cause>
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].caused_by"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | cause                     |
      | no place                  |
      | a line outside a list     |
      | an empty object           |
      | a file without a line     |
      | a line on an unknown side |
      | a line with a commit      |
      | a string                  |

  @sha:722548b97663
  Scenario Outline: Reviewing with caused_by on a finding other than must leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a <severity> finding caused by a line
    Then the exit code is 1
    And stdout is empty
    And stderr contains "findings[0].caused_by"
    And "aoni next" still reports the state "AgentReview"

    Examples:
      | severity |
      | task     |
      | imo      |
      | nit      |

  @sha:ef417d9f7618
  Scenario: aoni next lists the findings of the review with their ids
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with a task finding, an imo finding and a nit finding
    Then the exit code is 0
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists the task finding with id 1 unsettled
    And "aoni next" lists the imo finding with id 2 unsettled
    And "aoni next" lists the nit finding with id 3 unsettled

  @sha:303c510ff033
  Scenario Outline: Settling the only finding moves the change to HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a <severity> finding
    When the agent runs "aoni review --resolve 1 <resolution>"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

    Examples:
      | severity | resolution |
      | task     | accepted   |
      | task     | declined   |
      | imo      | accepted   |
      | imo      | declined   |
      | nit      | accepted   |
      | nit      | declined   |

  @sha:a57f02508164
  Scenario Outline: Settling one of two findings keeps the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    When the agent runs "aoni review --resolve 1 <resolution>"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists the imo finding with id 1 settled as <resolution>
    And "aoni next" lists the nit finding with id 2 unsettled

    Examples:
      | resolution |
      | accepted   |
      | declined   |

  @sha:80f1b552ec5e
  Scenario: Settling the last finding moves the change to HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni review --resolve 2 declined"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:ffe2c702fdb3
  Scenario: Settling a settled finding again records the new settlement
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni review --resolve 1 declined"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists the imo finding with id 1 settled as declined
    And "aoni next" lists the nit finding with id 2 unsettled

  @sha:e930460cf477
  Scenario Outline: Settling an id that names no finding leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    When the agent runs "aoni review --resolve <id> <resolution>"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"
    And "aoni next" lists the imo finding with id 1 unsettled
    And "aoni next" lists the nit finding with id 2 unsettled

    Examples:
      | id | resolution |
      | 3  | accepted   |
      | 0  | accepted   |

  @sha:bb764b5cab59
  Scenario Outline: Settling with malformed arguments leaves the change in AgentReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    When the agent runs "aoni review --resolve <arguments>"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "AgentReview"
    And "aoni next" lists the imo finding with id 1 unsettled
    And "aoni next" lists the nit finding with id 2 unsettled

    Examples:
      | arguments    |
      | one accepted |
      | -1 accepted  |
      | 1 rejected   |
      | 1            |
      | accepted     |

  @sha:b0f23f0dd7fe
  Scenario: Settling a must finding leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr contains "must"
    And "aoni next" still reports the state "Editing"

  @sha:fc3e1efba6af
  Scenario: Settling a finding in Scoping leaves the change in Scoping
    Given a git repository on the branch "add-greeting"
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Scoping"

  @sha:cb964d77cc27
  Scenario: Settling a finding in Editing leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:9a66118a6d54
  Scenario: Settling a finding sent back with a must finding leaves the change in Editing
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a must finding and a nit finding
    When the agent runs "aoni review --resolve 2 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Editing"

  @sha:5c7029385615
  Scenario: Settling a finding in Asking leaves the change in Asking
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And a question has been asked
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "Asking"

  @sha:4fbc35fc8326
  Scenario: Settling a finding again in HumanReview leaves the change in HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni review --resolve 1 declined"
    Then the exit code is 1
    And stdout is empty
    And stderr is not empty
    And "aoni next" still reports the state "HumanReview"

  @sha:414a0ca483e8
  Scenario: A new review with findings supersedes the findings of the latest review and their settlements
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    And the finding 1 has been settled as accepted
    When the agent runs "aoni review" with a task finding
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "AgentReview"
    And "aoni next" lists only the task finding with id 1 unsettled

  @sha:f3fe3b9a8930
  Scenario: A new review with no findings moves the change past the unsettled findings of the latest review to HumanReview
    Given a git repository on the branch "add-greeting"
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found an imo finding and a nit finding
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:c25908b27556
  Scenario: A review with no findings of a change only to the files of an applying never rule moves it to Committing
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Committing"
    And "aoni next" reports as "approval" the tree of the working tree

  @sha:fff95c45be4b
  Scenario: Settling the last finding of a change only to the files of an applying never rule moves it to Committing
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the review has found a nit finding
    When the agent runs "aoni review --resolve 1 accepted"
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Committing"
    And "aoni next" reports as "approval" the tree of the working tree

  @sha:12b2e8c43350
  Scenario: A review with no findings of a change to a file no applying rule concerns moves it to HumanReview
    Given a git repository with "go.sum" and "greeting.go" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And "greeting.go" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:00f6de06d7fe
  Scenario Outline: A review with no findings of a change to the rules or CI moves it to HumanReview under an applying never rule
    Given a git repository with "<path>" committed on the branch "master"
    And a rule "configuration" with human review "never" on "<path>" that applies committed on the branch "master"
    And the branch "change-configuration" created from "master"
    And "<path>" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

    Examples:
      | path                       |
      | .shampoo/policies/style.md |
      | .github/workflows/ci.yml   |

  @sha:70c9934e5075
  Scenario: A review with no findings of a change to the files of a never rule that does not apply moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that does not apply committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:9da305ababc0
  Scenario: A review with no findings of a change to a file of an applying never rule and an applying always rule moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "lock-files" with human review "always" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:a45a2f0d17ac
  Scenario: A review with no findings of a change to a file of an applying always rule named before an applying never rule moves it to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "all-lock-files" with human review "always" on "go.sum" that applies committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "HumanReview"

  @sha:7d2bc58ec2c5
  Scenario: A review with no findings of a change to a file of an applying never rule and an always rule that does not apply moves it to Committing
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies committed on the branch "master"
    And a rule "lock-files" with human review "always" on "go.sum" that does not apply committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Committing"
    And "aoni next" reports as "approval" the tree of the working tree

  @skip
  @sha:49879a1ec896
  Scenario: A review with no findings of a change only to the files of a never rule that applies once the check its check needs has run moves it to Committing
    Given a git repository with "go.sum" committed on the branch "master"
    And a check "build" that records that it ran
    And a rule "dependency-updates" with human review "never" on "go.sum" whose check needs "build" and applies once it has run committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the record of the checks that ran has been removed
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And "aoni next" reports the state "Committing"
    And "aoni next" reports as "approval" the tree of the working tree
    And the check "build" has run once

  @skip
  @sha:dc649c5bb18f
  Scenario: A misbehaving check of a never rule at review is told to the human and moves the change to HumanReview
    Given a git repository with "go.sum" committed on the branch "master"
    And a rule "dependency-updates" with human review "never" on "go.sum" that applies until its check breaks committed on the branch "master"
    And the branch "update-dependencies" created from "master"
    And "go.sum" changed in the working tree
    And the scope of the change has been agreed
    And the work of the change has been declared done
    And the check of the rule "dependency-updates" has broken, printing "cannot measure" and exiting 2
    When the agent runs "aoni review" with no findings
    Then the exit code is 0
    And stdout is empty
    And stderr contains "dependency-updates"
    And stderr contains "cannot measure"
    And "aoni next" reports the state "HumanReview"
