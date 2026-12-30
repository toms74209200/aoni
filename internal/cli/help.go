package cli

const helpText = `Usage: aoni <command> [args]

  aoni next                   Print what to do next from state as JSON
  aoni next --wait [--timeout <duration>]
                              Check again while the action is wait
  aoni agree                  Record the agreed scope of the change (JSON stdin)
  aoni ask                    Ask a human a question (JSON stdin)
  aoni answer                 Record a human's answer (JSON stdin)
  aoni guard task             Run the checks before the task is done
  aoni guard edit             Run the checks after an edit
  aoni hook task              Run guard task for agent hooks (input on stdin)
  aoni hook edit              Run guard edit for agent hooks (input on stdin)
  aoni review                 Record a review of the tree (JSON stdin)
  aoni review --resolve <id> accepted|declined
                              Resolve a finding other than must
  aoni review --reply <thread>
                              Reply in a thread of the review (JSON stdin)
  aoni review --dispute <id>
                              Dispute a must finding (reason as JSON stdin)
  aoni approve                Record a human's approval of the tree
  aoni policies               Print policies (JSON via policies --json)
  aoni telemetry              Print the runs of the checks, the states the
                              changes entered, the tokens they used, their
                              reviews with what became of the findings,
                              the entries of the threads of HumanReview,
                              the runs of the workflows of CI, the merges
                              of the changes and the versions of the process
                              they were worked under as JSON Lines, with
                              those received from other clones
  aoni telemetry sync         Send the telemetry of this clone to the remotes
                              that share it and receive that of the others
  aoni telemetry archive      Put the telemetry the remotes hold of each past
                              month together in one ref, which deletes the
                              refs it was in there
  aoni init                   Write the recommended settings into .shampoo/ (JSON stdin)
  aoni version                Print the version (also -v, --version)
  aoni help                   Print what commands do (also -h, --help)
`
