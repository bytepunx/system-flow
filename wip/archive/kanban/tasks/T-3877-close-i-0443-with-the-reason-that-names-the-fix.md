---
id: T-3877
type: task
nature: improvement
title: Close I-0443 with the reason that names the fix
status: done
parent: S-0920
owner: alex
created: 2026-12-09T05:07:27Z
updated: 2026-12-09T15:24:56Z
transitions:
  - to: ready
    at: 2026-12-09T15:24:47Z
    by: agent-S-0920
  - to: in-progress
    at: 2026-12-09T15:24:47Z
    by: agent-S-0920
  - to: done
    at: 2026-12-09T15:24:56Z
    by: agent-S-0920
stream: S-0920
tags: [issues]
touches: [design/issues/I-0443-flai-guard-checks-no-shell-write-of-a-strategic-role-s-session-so-the-planner.md, design/issues/summary.md]
after: [T-3869]
usage:
  source: log
  seconds: 9
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 409
      cache_read: 189726
      cache_write: 6680
      cost: 0.0949
---
# T-3877 Close I-0443 with the reason that names the fix

## Work

Close I-0443 with `flai issue close I-0443 --reason "<reason>"`, on the story's branch. The reason names the new ADR, the change to `asRole` in `flai/internal/guard/roles.go`, and the tests that refuse each role a shell write outside its `files`. This task waits for T-3869 because the issue is closed only once the fix and its tests are in. It changes no file T-3873 changes, so the two run together.

## Done when

- I-0443's status is closed, and its reason names the ADR and the tests.
- `design/issues/summary.md` no longer lists I-0443 as open.
- `flai check --strict` passes.

## Notes
