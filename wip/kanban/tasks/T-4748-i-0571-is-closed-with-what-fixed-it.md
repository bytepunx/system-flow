---
id: T-4748
type: task
nature: remediation
title: I-0571 is closed with what fixed it
status: done
parent: S-1100
owner: alex
created: 2026-12-30T13:29:22Z
updated: 2026-12-31T06:39:33Z
transitions:
  - to: ready
    at: 2026-12-31T06:39:20Z
    by: agent-S-1100
  - to: in-progress
    at: 2026-12-31T06:39:20Z
    by: agent-S-1100
  - to: done
    at: 2026-12-31T06:39:33Z
    by: agent-S-1100
stream: S-1100
tags: [cli]
touches: [design/issues/I-0571-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md, design/issues/summary.md]
after: [T-4746]
usage:
  source: log
  seconds: 13
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 45
      output: 1513
      cache_read: 191524
      cache_write: 16848
      cost: 0.2035
---
# T-4748 I-0571 is closed with what fixed it

## Work

Waits for T-4746, whose test shows that the cause is gone.

- Close the issue with `flai issue close I-0571 --reason`, naming the fix, ADR-0420, the test that reproduces TH-1687, and D-0828, the digest entry that tells agents a confirmed `allow` refuses the write (the orchestrator's second point on TH-1778, which alex confirmed). Say that the entry's other half, on I-0597, still holds.
- Leave I-0597 open: a bare `Resolved.` entry read as a refusal is another cause in the same function, and alex confirmed on TH-1778 that it stays out of this story.

## Done when

- I-0571 is closed with a reason that names the fix, ADR-0420, the test, and D-0828, and `design/issues/summary.md` no longer lists it as open.
- I-0597 is still open.
- `flai check --strict` passes.

## Notes
