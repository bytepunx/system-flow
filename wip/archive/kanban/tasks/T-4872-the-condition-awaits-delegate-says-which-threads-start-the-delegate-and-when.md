---
id: T-4872
type: task
nature: feature
title: The condition awaits-delegate says which threads start the delegate, and when
status: done
parent: S-1134
owner: alex
created: 2027-01-01T01:48:39Z
updated: 2027-01-01T02:13:28Z
transitions:
  - to: ready
    at: 2027-01-01T02:02:04Z
    by: system-flow
  - to: in-progress
    at: 2027-01-01T02:02:05Z
    by: system-flow
  - to: done
    at: 2027-01-01T02:13:28Z
    by: system-flow
stream: S-1134
tags: [cli]
touches: [flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go]
usage:
  source: log
  seconds: 683
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 443
      output: 18358
      cache_read: 1778054
      cache_write: 161281
      cost: 1.6387
    - model: claude-sonnet-5-6
      input: 87
      output: 59694
      cache_read: 4218450
      cache_write: 469347
      cost: 2.1923
---
# T-4872 The condition awaits-delegate says which threads start the delegate, and when

## Work

Add the condition `awaits-delegate` to flai's conditions, qualifying the event `thread`, as ADR-0433 section 2 says. It waits for no other task: it is a pure match in `flai/internal/roles`, beside `awaits-orchestrator`, and reads no file.

Give `Occurrence` what the match reads of a thread:

- whether it awaits the operator;
- whether it has a pending recommendation, and that its author is not the delegate;
- whether it is a permission prompt, or asks for a waiver;
- whether the orchestrator opened it;
- whether the orchestrator may answer threads: its host action is on, and `answer_threads` is not `off`;
- how long its question has waited, and `roles.delegate.after`.

The condition holds for each row of the ADR's table and for nothing else:

| The thread awaits the operator and | Holds |
|------------------------------------|-------|
| has a recommendation by another author | at once |
| is a permission prompt, or asks for a waiver | at once |
| was opened by the orchestrator | at once |
| is any other, and the orchestrator may answer threads | once `after` has passed |
| is any other, and the orchestrator may not | at once |

Say also when a thread that does not hold yet will, so that `flai serve` can look again at that time.

Only the delegate's launcher fills these fields. On another role's file the condition would never hold, so `flai check` reports it there as `roles.file`, naming the delegate as the one role it is for.

The mark for a credential, the delegate's own leaving of a thread, and the operator's overrule of a decision are not in flai yet, so section 2's words on them wait for the stories that add them. Keep the match in one place, so that each of those adds a field and a case.

## Done when

- Tests in `conditions_test.go` cover each row of the table, both ways a thread can be in the second row, and the two reasons the orchestrator may not answer: its host action off, and `answer_threads` `off`.
- Failure cases are covered: a thread that awaits someone else, one the operator has answered, an event other than `thread`, a wait one second short of `after` and one exactly at it, and a recommendation by the delegate itself.
- The condition is refused on a role that is not the delegate, and on a `thread-opened` entry.
- `flai test` passes on the paths.

## Notes
