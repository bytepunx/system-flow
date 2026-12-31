---
id: T-4751
type: task
nature: improvement
title: I-0528 is closed with what fixed it
status: done
parent: S-1101
owner: alex
created: 2026-12-30T13:33:14Z
updated: 2026-12-30T17:15:12Z
transitions:
  - to: ready
    at: 2026-12-30T17:15:03Z
    by: agent-S-1101
  - to: in-progress
    at: 2026-12-30T17:15:04Z
    by: agent-S-1101
  - to: done
    at: 2026-12-30T17:15:12Z
    by: agent-S-1101
stream: S-1101
tags: [cli]
touches: [design/issues/I-0528-flai-serve-s-review-state-job-rebases-a-story-s-branch-before-its-cluster-steps.md, design/issues/summary.md]
after: [T-4749]
usage:
  source: log
  seconds: 8
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 26
      output: 995
      cache_read: 186143
      cache_write: 11877
      cost: 0.1523
---
# T-4751 I-0528 is closed with what fixed it

## Work

Waits for T-4749, whose fix and ADR the reason names.

Close I-0528 with `flai issue close I-0528 --reason`, naming the ADR and the test that reproduces the cause. The issue came from the authstar project, which works around it by its D-0179 until a flai release carries the fix: say so in the reason, so that its operator knows when to drop the workaround. Write nothing in that project.

## Done when

- I-0528 is closed, with a reason that says what fixed it.
- `design/issues/summary.md` agrees with the issue, as `flai check --strict` finds.

## Notes
