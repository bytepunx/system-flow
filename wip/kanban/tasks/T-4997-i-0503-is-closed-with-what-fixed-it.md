---
id: T-4997
type: task
nature: remediation
title: I-0503 is closed with what fixed it
status: backlog
parent: S-1153
owner: alex
created: 2027-01-02T10:57:09Z
updated: 2027-01-02T10:57:09Z
transitions: []
stream: S-1153
tags: [issues]
touches: [design/issues/I-0503-on-adr-0394-s-lane-outline-a-story-with-an-epic-cannot-move-into-validating-the.md, design/issues/summary.md]
after: [T-4995, T-4996]
---
# T-4997 I-0503 is closed with what fixed it

## Work

In the story's worktree, run `flai issue close I-0503 --reason "<reason>"`. The reason says:

- S-1012 and S-1013 took `children-closed` off the epic's move into the lane, on the fixture, the template's board, and this repository's board, as ADR-0397 §5 decides.
- This story took it off the two places that still had it, the runbook's `integration` example and `flai/cmd/testdata/e2e-suites-board.md`.
- Which tests now hold it, by name.

It waits for T-4995 and T-4996, whose tests and edits the reason names.

## Done when

- `flai issue close` exits 0, and I-0503 is closed with that reason.
- `design/issues/summary.md` no longer lists I-0503 as open.
- `flai check --strict` passes for the story.

## Notes
