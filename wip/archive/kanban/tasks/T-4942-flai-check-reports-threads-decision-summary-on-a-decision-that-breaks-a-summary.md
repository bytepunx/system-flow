---
id: T-4942
type: task
nature: feature
title: flai check reports threads.decision-summary on a decision that breaks a summary rule, and stops no close-out for it
status: done
parent: S-1142
owner: alex
created: 2027-01-01T02:48:27Z
updated: 2027-01-01T18:58:15Z
transitions:
  - to: ready
    at: 2027-01-01T18:48:58Z
    by: agent-S-1142
  - to: in-progress
    at: 2027-01-01T18:48:58Z
    by: agent-S-1142
  - to: done
    at: 2027-01-01T18:58:14Z
    by: agent-S-1142
stream: S-1142
tags: [cli]
touches: [flai/internal/check/check_records.go, flai/internal/check/decision_summary_test.go, flai/internal/check/scope.go, flai/cmd/check.go, flai/cmd/check_test.go, flai/internal/threads/summary.go, flai/internal/threads/summary_test.go, flai/internal/threads/threads.go]
after: [T-4939]
usage:
  source: log
  seconds: 556
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 121
      output: 4818
      cache_read: 591017
      cache_write: 42511
      cost: 0.5551
---
# T-4942 flai check reports threads.decision-summary on a decision that breaks a summary rule, and stops no close-out for it

## Work

Report what the refusal on writing could not stop: an ID that stands alone, a decision written by an older flai, and one changed by hand. It waits for T-4939, whose rules it calls.

- In the rule that reads the threads, judge each entry flai reads as a decision of the delegate's. Report `threads.decision-summary` once for each rule broken, on the line of the entry's heading. Name the thread, the field, the rule, and by how much.
- Pass over every other entry: the operator's, an agent's, a recommendation, a confirmation, and an entry by `delegate` without the mark. So too a thread the delegate left (S-1138) and an overrule (S-1140), where those are on main by then.
- **It is a warning that `--strict` passes over** (`advise`). An entry on a thread is not rewritten once it is written, so no agent could clear it, and an error would stop every story's close-out for good.
- **A check scoped to a story leaves out the ones outside it**, as it does `threads.archived`, so that no close-out records an issue for another story's thread. One on a thread of the story itself stays, and passes.

The threads are read once already. Read none a second time for this.

## Done when

- Tests report each rule: no verdict, a verdict too long, one of two lines, one with an ID, a reason too long, and an ID that stands alone in each field it is looked for in. Each finding is on the entry's own line.
- A thread with two decisions, one of them good, gives findings on the other alone.
- Tests pass over each kind of entry listed above, every one with text that would break a rule.
- `flai check --strict` passes a project whose only findings are these, and prints them.
- Scoped to a story, a finding on that story's thread is kept and one on another's is left out. With `--record-issues`, no issue is written for either.
- Failure cases are covered: a decision with a field missing, an entry with an empty body, and a thread that does not parse, which is reported as before and no further.
- `flai test` passes on the paths.

## Notes
