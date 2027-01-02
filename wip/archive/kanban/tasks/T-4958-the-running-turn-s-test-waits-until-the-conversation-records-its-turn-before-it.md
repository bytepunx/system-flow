---
id: T-4958
type: task
nature: remediation
title: The running turn's test waits until the conversation records its turn before it reads it
status: done
parent: S-1235
owner: alex
created: 2027-01-02T09:16:28Z
updated: 2027-01-02T09:51:38Z
transitions:
  - to: ready
    at: 2027-01-02T09:42:27Z
    by: agent-S-1235
  - to: in-progress
    at: 2027-01-02T09:42:28Z
    by: agent-S-1235
  - to: done
    at: 2027-01-02T09:51:38Z
    by: agent-S-1235
stream: S-1235
tags: [cli, tests]
touches: [flai/internal/serve/assistant_test.go]
usage:
  source: log
  seconds: 550
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 2
      output: 637
      cache_read: 273561
      cache_write: 10204
      cost: 0.1491
---
# T-4958 The running turn's test waits until the conversation records its turn before it reads it

## Work

`TestARunningTurnIsFoundByItsCredential` in `flai/internal/serve/assistant_test.go` waits only until the stub agent has written its file. flai records the run after it has started the process (`told` in `assistantStarter.Run`, `flai/internal/serve/assistant.go`), and marks the conversation's turn after that (`started`, which calls `SetTurn`). On a slow machine the test reads before one or both are written, and fails.

Use the package's `waitFor` to wait until the conversation's turn is recorded, then make the same checks as now: the run is found by its credential, it runs, its agent is named for the conversation, and its pid is the turn's. The turn is the later of the two records, so one wait covers both. Keep the check after the turn has ended.

Change no code outside the test. The gap lasts only as long as the two writes, and nothing but this test was found to read inside it.

This task waits for none.

## Done when

- With a temporary pause of a second before `started(run.PID)` in `assistantStarter.Run`, the test as it was fails and the changed one passes. The pause is not committed.
- A turn that is never recorded still fails the test, by `waitFor`'s deadline, with a message that says what it waited for.
- A run whose pid is not the turn's, or that is not found by its credential, still fails the test.
- The test passes 20 times in a row with `go test -count=20 -run TestARunningTurnIsFoundByItsCredential ./internal/serve`, run in `flai/`.
- `flai test flai/internal/serve/assistant_test.go` passes.

## Notes
