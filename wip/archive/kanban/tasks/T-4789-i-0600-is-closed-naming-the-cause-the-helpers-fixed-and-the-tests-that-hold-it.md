---
id: T-4789
type: task
nature: remediation
title: I-0600 is closed, naming the cause, the helpers fixed, and the tests that hold it
status: done
parent: S-1112
owner: alex
created: 2026-12-30T15:43:41Z
updated: 2026-12-30T16:44:28Z
transitions:
  - to: ready
    at: 2026-12-30T16:44:26Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T16:44:26Z
    by: system-flow
  - to: done
    at: 2026-12-30T16:44:28Z
    by: system-flow
stream: S-1112
tags: [dashboard, tests]
touches: [design/issues/I-0600-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md, design/issues/summary.md]
after: [T-4787, T-4788]
usage:
  source: log
  seconds: 2
  estimated: true
  priced_by: harness
  models: []
---
# T-4789 I-0600 is closed, naming the cause, the helpers fixed, and the tests that hold it

## Work

Close I-0600 with `flai issue close I-0600 --reason "<reason>"`, run in the story's worktree, which writes the issue and `design/issues/summary.md`. The reason says:

- the cause: the tests' `connect` went on 30 ms after its proof, so on a loaded host `GET` asked no project,
- the fix: `connect` waits until the registry has taken the connection up, in both test files,
- the tests that hold it, by name.

It waits for T-4787 and T-4788, since the reason names their fix and their tests.

## Done when

- I-0600's status is `closed`, and its Remediation gives the reason above.
- `design/issues/summary.md` no longer lists I-0600 as open.
- `flai check --strict` passes on the story.

## Notes
