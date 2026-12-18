---
id: T-4282
type: task
nature: improvement
title: flai serve's rebase and resolve, its auto-trigger, and its stop read the state the acceptance leaves from
status: done
parent: S-1011
owner: alex
created: 2026-12-18T00:12:56Z
updated: 2026-12-18T19:07:54Z
transitions:
  - to: ready
    at: 2026-12-18T18:23:00Z
    by: agent-S-1011
  - to: in-progress
    at: 2026-12-18T18:23:00Z
    by: agent-S-1011
  - to: done
    at: 2026-12-18T19:07:54Z
    by: agent-S-1011
stream: S-1011
tags: [cli]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/resolvejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/verifyjob_test.go]
after: [T-4281]
usage:
  source: log
  seconds: 2694
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 531
      output: 29792
      cache_read: 6217709
      cache_write: 342407
      cost: 3.809
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 15718
          cache_write: 569
          cost: 0.006
---
# T-4282 flai serve's rebase and resolve, its auto-trigger, and its stop read the state the acceptance leaves from

## Work

- In `autoresolve.go`, list the stories whose status `repo.Flow().AwaitsAcceptance` gives, in place of `it.Status == workitem.Review`. A story in a waiting state before it, such as `review` on the fixture, gets no rebase and resolve.
- In `resolvejob.go`, read the same role in `resolveRefusal`, `stay`, `stopped`, and `sendBack`. Where the words say "in review", name the state or states `AcceptFrom` gives, as `forge.go` and `mergequeue/eligible.go` do, so that the baseline's words stay as they are.
- In `verifyjob.go`, stop a resolve job when its story leaves every state the acceptance leaves from, in place of leaving `review`.
- In `autoresolve_test.go`, with T-4281's fixture board, show that a story in `review` behind main gets no rebase and resolve and that one in `validating` does. In `resolvejob_test.go`, show that the refusal names `validating` for a story in `review`. In `verifyjob_test.go`, show a job stopping on a move out of `validating`.

It waits for T-4281, whose fixture board and helpers its tests read. It shares no path with the other tasks of its layer, so it runs beside them.

## Done when

- No comparison with `workitem.Review` is left in the three files.
- The new tests pass on the fixture board, and every existing test of `flai/internal/serve` passes unchanged on the baseline.
- `flai test` on the six files passes.

## Notes
