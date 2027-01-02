---
id: T-4927
type: task
nature: feature
title: "The delegate's role file tells it what to do with a decision the operator overruled: infer a preference, and decide nothing there"
status: done
parent: S-1140
owner: alex
created: 2027-01-01T02:37:17Z
updated: 2027-01-02T04:17:11Z
transitions:
  - to: ready
    at: 2027-01-02T03:28:58Z
    by: agent-S-1140
  - to: in-progress
    at: 2027-01-02T03:28:58Z
    by: agent-S-1140
  - to: done
    at: 2027-01-02T04:17:11Z
    by: agent-S-1140
stream: S-1140
tags: [cli, template]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/internal/roles/baseline_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md]
after: [T-4925]
usage:
  source: log
  seconds: 2893
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 254
      output: 27124
      cache_read: 2385792
      cache_write: 303290
      cost: 2.654
---
# T-4927 The delegate's role file tells it what to do with a decision the operator overruled: infer a preference, and decide nothing there

## Work

Change what the delegate is told, in the three copies of its role file: flai's baseline, the template's, and this repository's. It waits for T-4925, which starts it for an overrule, since a role is told only what flai does.

- **A reason may be an overrule.** The start prompt tells it apart from a thread to decide. There is nothing to decide on it, and flai refuses a decision there.
- **What to do with it.** Read the whole thread, the decision, and the operator's answer. Draw one rule from the answer, in a sentence that holds beyond that thread, and write it with `flai preference add`. The file says since S-1139 what such a rule is like, and this keeps its words.
- **When no rule holds beyond the thread**, write none, and log why. A rule drawn too widely steers every later decision.
- **When the overrule names a preference**, the operator wrote it, and nothing is left to infer.
- **The question may come back.** When an agent asks again on a thread after an overrule, the operator's answer is the first thing to weigh.
- It never overrules, and never answers the operator's overrule on the thread.

Correct the line on `awaits-delegate` in the README of the role files, here and in the template.

## Done when

- Tests check that the three copies are equal and hold each rule above, in the start prompt as well as in the body where the file has both.
- `flai role definition delegate` prints the new rules, and `flai check` takes the file.
- The two READMEs say the same of the condition as its line of help.
- Failure case: a project whose own copy lacks the new words still starts the delegate for an overrule, and the reason itself says that nothing is to be decided.
- `flai test` passes on the paths, the template tier among them.

## Notes
