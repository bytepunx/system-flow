---
id: I-0630
title: flai guard takes a flag for given when it is another flag's value, so a role with no publish permission may publish with flai release --pending --deliver --evaluate
class: defect
status: open
count: 2
first_reported: 2027-01-01T05:02:48Z
last_reported: 2027-01-01T05:14:01Z
updated: 2027-01-02T09:00:54Z
---

# I-0630 flai guard takes a flag for given when it is another flag's value, so a role with no publish permission may publish with flai release --pending --deliver --evaluate

## Description
flai guard takes a flag for given when it is another flag's value, so a role with no publish permission may publish with flai release --pending --deliver --evaluate

## Instances

### 2027-01-01T05:02:48Z
Story: S-1134.
Found by the verifier of S-1134, by reading the code. reads and given (flai/internal/guard/guard.go) look for a flag of flagReads among the words, and do not skip the value of a flag before it. cobra reads --evaluate there as --deliver's value, so flai publishes what is accepted while the push host action is on. flai plan, promote, and order are read by the same rule. It is so on main for every role and sub-agent. S-1134 refuses it to the delegate and its sub-agents alone (hidesFlag); given the same check, reads would refuse it to all.

### 2027-01-01T05:14:01Z
Story: S-1134.
Found by the verifier of S-1134, by reading the code: a word the shell expands hides the flag too, as in flai release --pending --deliver $UNSET --evaluate and flai release {--pending,--deliver} --evaluate, which pass every role on main. So does a command substitution, as in flai release --pending --evaluate $(echo --evaluate=false). For every role flai may also run on another configuration with env -u HOME, unset HOME, or a script that sets HOME or FLAI_CONFIG. S-1134 refuses all of these to the delegate and its sub-agents alone (madeWords and setsFlai). The command itself may be such a word too, as in flai {thread,resolve} TH-0001, which passes every role but the delegate, and git {commit,} -m x, which passes every role but the assistant and the delegate.

## Remediation

Story S-1231 remediates this issue, created from it at 2027-01-02T09:00:54Z.
