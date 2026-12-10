---
id: T-3892
type: task
nature: remediation
title: Close I-0442 with what fixed it
status: done
parent: S-0919
owner: alex
created: 2026-12-09T05:08:16Z
updated: 2026-12-10T00:46:37Z
transitions:
  - to: ready
    at: 2026-12-10T00:46:29Z
    by: agent-S-0919
  - to: in-progress
    at: 2026-12-10T00:46:30Z
    by: agent-S-0919
  - to: done
    at: 2026-12-10T00:46:37Z
    by: agent-S-0919
stream: S-0919
tags: [issues, guard]
touches: [design/issues/I-0442-flai-guard-s-reading-of-a-shell-line-passes-a-refused-command-inside-a-double.md, design/issues/summary.md]
after: [T-3890]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 2599
      cache_read: 327180
      cache_write: 15353
      cost: 0.2055
---
# T-3892 Close I-0442 with what fixed it

## Work

Close I-0442 with `flai issue close I-0442 --reason "<reason>"`, the reason naming T-3876's ADR and the four forms the guard now refuses, each with its test file. It waits for T-3890, the last task, so that the issue closes on the story's whole fix.

## Done when

- I-0442 is closed, its reason saying what fixed it, and `design/issues/summary.md` regenerated.
- `flai check --strict` is clean.

## Notes
