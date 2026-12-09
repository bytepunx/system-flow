---
id: T-3797
type: task
nature: remediation
title: Say in flai.md that a story's own notice keeps no agent waiting and an error exit restarts it, and close I-0452
status: done
parent: S-0895
owner: alex
created: 2026-12-09T00:10:14Z
updated: 2026-12-09T00:57:22Z
transitions:
  - to: ready
    at: 2026-12-09T00:57:04Z
    by: agent-S-0895
  - to: in-progress
    at: 2026-12-09T00:57:06Z
    by: agent-S-0895
  - to: done
    at: 2026-12-09T00:57:22Z
    by: agent-S-0895
stream: S-0895
tags: [docs, issues]
touches: [docs/users/flai.md]
after: [T-3795, T-3796]
usage:
  source: log
  seconds: 16
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 14
      output: 3725
      cache_read: 850960
      cache_write: 41034
      cost: 0.4997
---
# T-3797 Say in flai.md that a story's own notice keeps no agent waiting and an error exit restarts it, and close I-0452

## Work

It waits for T-3795 and T-3796: the docs describe what they built, and the issue closes once the fix is in and tested.

- In `docs/users/flai.md`, in the paragraph that starts "Since S-0335 an agent ends the same way", say that a notice the story sent keeps its agent waiting on no one, and that an agent that exits with an error and no question of its own open is restarted under the restart limit, whatever conversations are open. Link T-3794's ADR.
- Close I-0452 with `flai issue close I-0452 --reason "<what fixed it>"`, naming the story, the ADR, and the two rules, which updates the issue and `design/issues/summary.md`.

## Done when

- `docs/users/flai.md` states both rules and links the ADR.
- I-0452 is closed with a reason naming what fixed it, and `design/issues/summary.md` lists it closed.
- `flai check --strict` and the markdown lint pass on the changed files.

## Notes
