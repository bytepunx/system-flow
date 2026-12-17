---
id: T-4221
type: task
nature: improvement
title: flai test keeps a manual tier's run under .flai-cache/tests and refuses a second run of it while one holds its lock
status: done
parent: S-0985
owner: alex
created: 2026-12-17T12:47:54Z
updated: 2026-12-17T13:07:15Z
transitions:
  - to: ready
    at: 2026-12-17T12:49:03Z
    by: agent-S-0985
  - to: in-progress
    at: 2026-12-17T12:49:03Z
    by: agent-S-0985
  - to: done
    at: 2026-12-17T13:07:15Z
    by: agent-S-0985
stream: S-0985
tags: []
touches: [flai/internal/tierrun/record.go, flai/internal/tierrun/record_test.go, flai/cmd/test.go, flai/cmd/test_test.go, docs/users/flai-reference.md]
after: [T-4209]
usage:
  source: log
  seconds: 1092
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 189
      output: 16685
      cache_read: 2988883
      cache_write: 121082
      cost: 1.6189
---
# T-4221 flai test keeps a manual tier's run under .flai-cache/tests and refuses a second run of it while one holds its lock

## Work

Build ADR-0391 § 2, the record. `flai test <tier>`, given a manual tier by name (`namedTier` in `flai/cmd/test.go`), keeps its run under `.flai-cache/tests/<tier>/` in the checkout it runs in: `last.json`, the `verify.Result` that `--json` prints with the run's `started_at` and `ended_at`, and `last.log`, the whole output of the tier's command (`verify.RunOptions.LogDir` writes `<tier>.log`; move or name it `last.log`). Each run replaces both, written atomically. The run takes `.flai-cache/tests/<tier>/lock`, an exclusive non-blocking file lock, for its length, and a second run of the tier while one holds it is refused with an error naming the run under way. A tier that is not manual, and a run for paths, keep nothing, as before.

Put the record's shape and its reading and writing in a new package, `flai/internal/tierrun`: `Record`, `Write`, `Last(root, tier)`, `Lock`, and `Running(root, tier)`, so that `flai serve`'s scheduler and the host API's read can read it. Behaviour tests in `record_test.go` with no I/O beyond a temporary folder; a test in `flai/cmd/test_test.go` shows a named manual tier keep its record and a second run refused while the lock is held.

It waits for T-4209, whose ADR decides the record. It runs beside T-4211, which touches only the manifest.

## Done when

- `flai test <manual tier>` writes `last.json` and `last.log` under `.flai-cache/tests/<tier>/`, and a test reads them back with `tierrun.Last`.
- A run while the tier's lock is held is refused, naming the run under way, with a test.
- A tier that is not manual keeps no record, with a test.
- `flai test` passes on the paths changed.

## Notes
