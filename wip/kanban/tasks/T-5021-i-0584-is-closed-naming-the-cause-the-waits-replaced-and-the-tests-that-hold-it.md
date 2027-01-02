---
id: T-5021
type: task
nature: remediation
title: I-0584 is closed, naming the cause, the waits replaced, and the tests that hold it
status: backlog
parent: S-1160
owner: alex
created: 2027-01-02T11:25:11Z
updated: 2027-01-02T11:25:11Z
transitions: []
stream: S-1160
tags: [dashboard, tests]
touches: [design/issues/I-0584-agent-test-ts-fails-under-load-two-of-its-tests-go-on-before-the-hub-has.md, design/issues/summary.md]
after: [T-5019, T-5020]
---
# T-5021 I-0584 is closed, naming the cause, the waits replaced, and the tests that hold it

## Work

It waits for T-5019 and T-5020, since the reason names their fix and their tests.

Close I-0584 with `flai issue close I-0584 --reason "<reason>"`, run in the story's worktree, which writes the issue and `design/issues/summary.md`. The reason says:

- the cause: the tests went on once the client had seen a close, or after a fixed time, before the dashboard's own side had handled it,
- the fix: `connect`, `sayHello`, and the tests wait for the registry's state,
- that `connect`'s 30 ms wait, which S-1112 left to this issue, is gone too,
- the tests that hold it, by name.

## Done when

- I-0584's status is `closed`, and its Remediation gives the reason above.
- `design/issues/summary.md` no longer lists I-0584 as open.
- `flai check --strict` passes on the story.

## Notes
