---
id: T-4740
type: task
nature: improvement
title: I-0587 is closed with what fixed it
status: done
parent: S-1098
owner: alex
created: 2026-12-30T13:16:56Z
updated: 2026-12-31T04:40:22Z
transitions:
  - to: ready
    at: 2026-12-31T04:38:56Z
    by: agent-S-1098
  - to: in-progress
    at: 2026-12-31T04:38:56Z
    by: agent-S-1098
  - to: done
    at: 2026-12-31T04:40:22Z
    by: agent-S-1098
stream: S-1098
tags: [cli]
touches: [design/issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md, design/issues/summary.md, docs/operators/index.md]
after: [T-4738]
usage:
  source: log
  seconds: 36
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-6
      input: 3
      output: 8
      cache_read: 380583
      cache_write: 5386
      cost: 0.4661
---
# T-4740 I-0587 is closed with what fixed it

## Work

Waits for T-4738, whose fix and ADR the reason names.

Close the issue with `flai issue close I-0587 --reason`, naming the ADR and the test that reproduces the cause.

## Done when

- I-0587 is closed, with a reason that says what fixed it.
- `design/issues/summary.md` agrees with the issues, as `flai check --strict` finds.

## Notes
