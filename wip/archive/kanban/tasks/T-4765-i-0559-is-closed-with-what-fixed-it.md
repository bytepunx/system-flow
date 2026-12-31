---
id: T-4765
type: task
nature: remediation
title: I-0559 is closed with what fixed it
status: done
parent: S-1104
owner: alex
created: 2026-12-30T15:13:41Z
updated: 2026-12-31T08:36:14Z
transitions:
  - to: ready
    at: 2026-12-31T08:28:53Z
    by: agent-S-1104
  - to: in-progress
    at: 2026-12-31T08:28:54Z
    by: agent-S-1104
  - to: done
    at: 2026-12-31T08:36:14Z
    by: agent-S-1104
stream: S-1104
tags: [cli]
touches: [design/issues/I-0559-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md, design/issues/summary.md]
after: [T-4763]
usage:
  source: log
  seconds: 440
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 83
      output: 2988
      cache_read: 391850
      cache_write: 28005
      cost: 0.3625
---
# T-4765 I-0559 is closed with what fixed it

## Work

Waits for T-4763, whose test the reason names.

Close I-0559 with `flai issue close I-0559 --reason`, naming T-4762's ADR, the `--over` flag, and the test that reproduces the cause. Read the issue's instances first: one added since the plan, with another cause, is recorded in an issue of its own.

## Done when

- I-0559 is closed, with a reason that says what fixed it.
- `design/issues/summary.md` agrees with the issues, as `flai check --strict` finds.

## Notes
