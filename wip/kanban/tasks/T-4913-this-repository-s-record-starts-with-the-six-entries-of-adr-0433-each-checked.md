---
id: T-4913
type: task
nature: feature
title: This repository's record starts with the six entries of ADR-0433, each checked against the operator's own words
status: done
parent: S-1139
owner: alex
created: 2027-01-01T02:25:56Z
updated: 2027-01-01T14:01:15Z
transitions:
  - to: ready
    at: 2027-01-01T13:46:16Z
    by: agent-S-1139
  - to: in-progress
    at: 2027-01-01T13:46:16Z
    by: agent-S-1139
  - to: done
    at: 2027-01-01T14:01:15Z
    by: agent-S-1139
stream: S-1139
tags: [cli]
touches: [design/system/operator-preferences.md, design/system/README.md, flai/internal/preferences/record_test.go]
after: [T-4912]
usage:
  source: log
  seconds: 899
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 227
      output: 5310
      cache_read: 683849
      cache_write: 28820
      cost: 0.4744
---
# T-4913 This repository's record starts with the six entries of ADR-0433, each checked against the operator's own words

## Work

Write `design/system/operator-preferences.md` with the six entries of ADR-0433 section 9, in the form T-4912 reads, which this waits for. Add its row to the index of the system design.

Read each thread whole and keep to what the operator said there, not to what an agent made of it. The planner read them on 2027-01-01 and found the rule borne out on each:

| Entry | Rule | Applies | Kind | What the operator wrote |
|-------|------|---------|------|-------------------------|
| `P-01` | Avoid spend and host setup where an option does without it | An option would cost money, or need something installed or configured on the host | `inferred` | TH-0532: "fixtures only for now". TH-0789: choice 2, to run without the paid key |
| `P-02` | Keep a rule strict rather than relax it | An option would loosen a check or a gate, or accept an exception to a criterion | `inferred` | TH-0832: a failed deploy holds the story. TH-1336: "keep it exact" |
| `P-03` | Give the branch and the project control over the host and `main` | A setting could be read from more than one place | `inferred` | TH-1382: "the branch should have control". TH-1465: the project is authoritative, the host a fallback |
| `P-04` | Assume flai will run hosted | An option would hold only while flai runs on the operator's own machine | `inferred` | TH-0861: "the future is running this in the cloud" |
| `P-05` | At review, ship what is built and write a story for the rest | A story in review lacks a part, and what is built works without it | `inferred` | TH-1653: "write the stor(y\|ies) for the remediations" |
| `P-06` | Once the operator has delegated something, they "do not want to be repeatedly asked about edge cases that can hold up work" | The choice is between deciding and asking the operator again | `stated` | TH-1829, in those words |

Two things to carry into the text:

- On TH-0532 and TH-0789 the operator said "for now" and "at this time". Say under `Applies` that the rule is about avoiding these where an option does without them, and not a ban.
- The answer on TH-1336 was written there by another session, for the operator. It counts as theirs.

Where a thread does not bear a rule out after all, do not write the rule around it: ask the operator on a thread, as the ADR names these six.

Above the entries, say in a few sentences what the record is, who writes it and how, which entry wins when two disagree, and that [ADR-0433](../../../design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md) decided it. Give the document the topic that briefs it where delegated decisions are planned or made.

Write it by hand, before T-4919 has the guard keep agents from it. The command that adds entries is the operator's and the delegate's.

## Done when

- A test reads this repository's record and finds no problem in it, and `P-01` to `P-06` there, whether they apply or are struck, so that it still passes once the operator adds or strikes one.
- The six entries apply, the last one `stated` and the others `inferred`, each with the threads of the table above, and each of those threads exists.
- The index names the document.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
