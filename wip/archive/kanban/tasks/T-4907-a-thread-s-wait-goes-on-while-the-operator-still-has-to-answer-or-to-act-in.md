---
id: T-4907
type: task
nature: feature
title: A thread's wait goes on while the operator still has to answer or to act, in flai stats and in the definition it prints
status: done
parent: S-1138
owner: alex
created: 2027-01-01T02:20:01Z
updated: 2027-01-01T14:18:10Z
transitions:
  - to: ready
    at: 2027-01-01T14:01:46Z
    by: agent-S-1138
  - to: in-progress
    at: 2027-01-01T14:01:46Z
    by: agent-S-1138
  - to: done
    at: 2027-01-01T14:18:10Z
    by: agent-S-1138
stream: S-1138
tags: [cli]
touches: [flai/internal/metrics/waiting.go, flai/internal/metrics/waiting_test.go, design/system/metrics.md, design/adrs/README.md]
after: [T-4903]
usage:
  source: log
  seconds: 984
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 3718
      output: 25233
      cache_read: 2522738
      cache_write: 142214
      cost: 2.0425
---
# T-4907 A thread's wait goes on while the operator still has to answer or to act, in flai stats and in the definition it prints

## Work

`flai stats` ends a thread's wait at the first entry by another author that is no recommendation. An entry in which the delegate leaves a thread is such an entry, and so is a decision whose act waits for the operator. Counted so, the threads that wait longest on the operator would read as answered within minutes. It waits for T-4903, whose reading of both it asks.

- **A leave ends no wait**, as a recommendation ends none.
- **A decision with an act** ends the wait when the operator writes that it is done, or resolves the thread, and not at the decision. Who was awaited is then the operator.
- Every other decision ends the wait as it does today.

`design/system/metrics.md` changes only with an ADR, and ADR-0433 does not speak of this metric. Write a short one with `flai adr new`, that refines ADR-0091 and ADR-0433, with these rules and the reason. Then change the row "A thread's wait" in § Waiting, and the sentence above it, to say the same. `flai adr new` names the file, so this task's touches cannot: `flai task done` adds it.

Change no other metric. The rate at which the operator overrules is another story's.

## Done when

- Tests find the wait of a left thread open until the operator answers, and its seconds counted to that entry, for each of the three reasons.
- Tests find the wait of a decision with an act ended by the operator's next entry, and by a resolve with none, and `awaited` naming the operator.
- A decision without an act, a recommendation, the operator's confirmation, and a confirmation by timeout give the figures they gave before.
- Failure cases are covered: a thread that was left and never answered, open and resolved; and a thread the delegate left and the orchestrator answered.
- The definition in `metrics.md`, the ADR, and the code say the same, and the index of ADRs is regenerated.
- `flai test` passes on the paths.

## Notes
