---
id: T-3875
type: task
nature: remediation
title: Close I-0451 saying what fixed it
status: ready
parent: S-0901
owner: alex
created: 2026-12-09T05:07:26Z
updated: 2026-12-09T10:06:59Z
transitions:
  - to: ready
    at: 2026-12-09T10:06:59Z
    by: system-flow
stream: S-0901
tags: [issues, checks]
touches: [design/issues/I-0451-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md, design/issues/summary.md]
after: [T-3865, T-3870]
---
# T-3875 Close I-0451 saying what fixed it

## Work

Close I-0451 with `flai issue close I-0451 --reason "<reason>"`, the reason naming the new ADR, the tests that hold the fix, and that a story's checks run now reads its commands and timeout from its branch's manifest at the commit it checks, with the host's override still first, and its namespace variables from the block it was deployed with. `flai issue close` rewrites `design/issues/summary.md`.

It waits for the code tasks, T-3865 and T-3870, so the reason names what was built.

## Done when

- I-0451's status is closed with that reason.
- `design/issues/summary.md` no longer lists I-0451 as open.
- `flai check --strict` passes.

## Notes
