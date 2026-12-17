---
id: T-4220
type: task
nature: improvement
title: Close I-0493 with flai issue close, saying a manual tier now runs and is scheduled from the Tests page
status: done
parent: S-0985
owner: alex
created: 2026-12-17T08:37:51Z
updated: 2026-12-17T14:46:39Z
transitions:
  - to: ready
    at: 2026-12-17T14:46:33Z
    by: agent-S-0985
  - to: in-progress
    at: 2026-12-17T14:46:34Z
    by: agent-S-0985
  - to: done
    at: 2026-12-17T14:46:39Z
    by: agent-S-0985
stream: S-0985
tags: [issues]
touches: [design/issues/I-0493-the-gateway-checks-are-run-and-scheduled-only-in-a-shell-with-flai-test-gateway.md, design/issues/summary.md]
after: [T-4218, T-4219]
usage:
  source: log
  seconds: 5
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4
      output: 357
      cache_read: 63907
      cache_write: 2589
      cost: 0.0346
---
# T-4220 Close I-0493 with flai issue close, saying a manual tier now runs and is scheduled from the Tests page

## Work

Run `flai issue close I-0493 --reason "<reason>"`. The reason names the schedule key, the `flai serve` scheduler and its host action, the host methods, and the Ops › Tests page, by the names the ADR and the code give them.

It waits for T-4218 and T-4219: the issue closes only once the page runs and schedules a manual tier and the guides drop the shell steps.

## Done when

- I-0493 is closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
