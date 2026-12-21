---
id: T-4349
type: task
nature: remediation
title: TestAStartWhoseMCPServerNeverComesFailsPastTheBound waits for the failed journal entry before it counts the entries
status: done
parent: S-1024
owner: alex
created: 2026-12-20T22:03:30Z
updated: 2026-12-20T22:44:46Z
transitions:
  - to: ready
    at: 2026-12-20T22:08:43Z
    by: agent-S-1024
  - to: in-progress
    at: 2026-12-20T22:08:51Z
    by: agent-S-1024
  - to: done
    at: 2026-12-20T22:44:46Z
    by: agent-S-1024
stream: S-1024
tags: [flai, serve, test]
touches: [flai/internal/serve/mcpwait_test.go]
usage:
  source: log
  seconds: 2155
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 30
      output: 7750
      cache_read: 2041485
      cache_write: 136871
      cost: 1.5405
---
# T-4349 TestAStartWhoseMCPServerNeverComesFailsPastTheBound waits for the failed journal entry before it counts the entries

## Work

I-0509: in `flai/internal/serve/mcpwait_test.go`, `TestAStartWhoseMCPServerNeverComesFailsPastTheBound` counts the journal's `failed` entries as soon as the run reads `OutcomeFailed`. `launcher.startFailed` in `flai/internal/serve/agents_start.go` records the run (`l.told`) before it journals it (`l.record`), so the count can be 0.

- Reproduce the failure on main's test first. Run `GOMAXPROCS=1 go test -race -count=N -skip '^TestGateway' -run '^TestAStartWhoseMCPServerNeverComesFailsPastTheBound$' ./internal/serve` in `flai/`, pinned with `taskset` to one CPU beside a busy-loop load on that CPU, as D-0492 records. Unset `FLAI_STORY` and `FLAI_STARTED_BY` for the run. If that load does not reproduce it, use S-0651's load: one CPU, 40 busy loops. Write the count and the failures in this task's Notes.
- Before the test counts the entries, make it wait with the existing `waitFor` helper for the `failed` entry in `lab.entries()`, or for the log line `startFailed` writes after it ("agent could not be started"). Keep the check that exactly one `failed` entry is journalled, and that its detail says why.
- Leave `startFailed` unchanged: writing the run before the journal is not a defect anyone else can see (S-1024's Notes).
- Run the fixed test through the same stress run, at the same count and load, and write the result in this task's Notes.

Waits for no task: S-1024's other test fix changes a different file and package.

## Done when

- The stress run reproduced the failure on main's test, with the count and the failures in this task's Notes.
- The fixed test waits for the failed entry before it counts, still asks for exactly one, and passes the same stress run.
- `flai test flai/internal/serve/mcpwait_test.go` passes.

## Notes

- Fix: before it counts the journal's entries, the test waits with `waitFor` for a `failed` entry in `lab.entries()`. It still asks for exactly one, whose detail says why. `startFailed` is unchanged.
- Stress run: `taskset -c 23 env -u FLAI_STORY -u FLAI_STARTED_BY GOMAXPROCS=1 serve-<main|fixed>.test -test.skip '^TestGateway' -test.run '^TestAStartWhoseMCPServerNeverComesFailsPastTheBound$' -test.count 100`, race-built, beside busy loops on CPU 23.
- Main's test: 0 of 100 failed with 8 loops; 2 of 100 failed with 40 loops, with CI's line `mcpwait_test.go:139: journalled 0 failed starts, want 1: []`. The fixed test: 0 of 100 with 40 loops.
- With `go test -overlay` putting a 300 ms sleep in `startFailed` between `l.told(run)` and the journal write (kept in `bin/S-1024/overlay`, never committed), main's test failed 3 of 3 with the same line and the fixed test passed 3 of 3.
- `flai test flai/internal/serve/mcpwait_test.go` passed: gofmt, vet, golangci-lint, go-test.
