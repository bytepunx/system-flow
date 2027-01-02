---
id: T-5007
type: task
nature: improvement
title: I-0511 is closed with what fixed it
status: backlog
parent: S-1155
owner: alex
created: 2027-01-02T11:07:58Z
updated: 2027-01-02T11:07:58Z
transitions: []
stream: S-1155
tags: [issues]
touches: [design/issues/I-0511-issues-a-story-was-made-from-stay-uncommitted-in-the-main-checkout-so-issue.md, design/issues/summary.md]
after: [T-5004, T-5006]
---
# T-5007 I-0511 is closed with what fixed it

## Work

Close I-0511 from the story's worktree with `flai issue close I-0511 --reason "<reason>" --commit`, or `issue_close` with `commit`. The reason names each part of the issue and what ended it:

- The issues a story was made from are committed on main at its start, however the story was written.
- An issue main still holds uncommitted is taken into the worktree when the story closes it there.
- A rebase merges an issue file that main and the branch both added, so the copy no longer sends an acceptance back.

Name the two ADRs, the tests that reproduce S-1024, and D-0781, whose advice not to copy the file no longer holds. The curator absorbs that entry.

It waits for T-5004 and T-5006, and through T-5006 for T-5005, since the issue is closed once its whole cause is gone.

## Done when

- I-0511's file says `status: closed`, with a reason that names the ADRs and the tests.
- `design/issues/summary.md` no longer lists I-0511 as open.
- `flai check --strict` passes.

## Notes
