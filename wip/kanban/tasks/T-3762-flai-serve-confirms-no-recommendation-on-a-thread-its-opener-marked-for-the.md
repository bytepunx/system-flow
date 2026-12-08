---
id: T-3762
type: task
nature: remediation
title: flai serve confirms no recommendation on a thread its opener marked for the operator alone, with a test that reproduces TH-1349
status: done
parent: S-0893
owner: alex
created: 2026-12-08T08:57:07Z
updated: 2026-12-08T11:18:02Z
transitions:
  - to: ready
    at: 2026-12-08T11:08:10Z
    by: agent-S-0893
  - to: in-progress
    at: 2026-12-08T11:08:11Z
    by: agent-S-0893
  - to: done
    at: 2026-12-08T11:18:02Z
    by: agent-S-0893
stream: S-0893
tags: [flai, orchestration]
touches: [flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/serve/confirm.go, flai/internal/serve/confirm_test.go]
usage:
  source: log
  seconds: 591
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 57
      output: 316
      cache_read: 1804953
      cache_write: 166475
      cost: 0.7729
---
# T-3762 flai serve confirms no recommendation on a thread its opener marked for the operator alone, with a test that reproduces TH-1349

## Work

This task builds the opener's mark in the threads library and in flai serve's confirmer. It waits for T-3761, whose ADR fixes the mark's words and what it disqualifies.

In `flai/internal/threads/threads.go`:

- Give `NewOptions` an `OperatorOnly` field. With it, `New` writes the opener's paragraph, starting with the `For the operator alone:` prefix the recommendation's mark uses, at the end of the opening entry's text. Use the ADR's wording.
- Parse it back: a thread whose opening entry carries the paragraph answers so, through a method such as `(*Thread).OpenedForOperatorAlone()`. Keep the recommendation's `Entry.OperatorOnly` as it is.

In `flai/internal/serve/confirm.go`, make `dueConfirmation` pass over a thread its opener marked, beside the recommendation's own mark. Update the file's head comment. If `threads.ConfirmByTimeout` refuses the recommendation's mark again itself, make it refuse the opener's too.

Tests:

- `flai/internal/threads/threads_test.go`: `New` with `OperatorOnly` writes the paragraph, a thread read back reports it, and one without the mark does not.
- `flai/internal/serve/confirm_test.go`: reproduce TH-1349. A thread opened by `agent-S-nnnn` with the mark, an orchestrator recommendation older than `confirm_after`, and no operator entry is not confirmed, and its story's agent is not started. The same thread without the mark is still confirmed.

## Done when

- The new tests pass, and every existing test in `flai/internal/threads` and `flai/internal/serve` still passes.
- `flai test` passes on the changed paths.

## Notes
