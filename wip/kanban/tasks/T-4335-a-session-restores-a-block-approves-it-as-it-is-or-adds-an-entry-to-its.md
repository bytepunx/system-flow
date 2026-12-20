---
id: T-4335
type: task
nature: feature
title: A session restores a block, approves it as it is, or adds an entry to its conversation, and counts a settled block apart
status: in-progress
parent: S-1021
owner: alex
created: 2026-12-19T19:44:03Z
updated: 2026-12-20T04:59:49Z
transitions:
  - to: ready
    at: 2026-12-20T04:59:48Z
    by: agent-S-1021
  - to: in-progress
    at: 2026-12-20T04:59:49Z
    by: agent-S-1021
stream: S-1021
tags: [cli, template]
touches: [flai/internal/upgrade/blocks.go, flai/internal/upgrade/blocks_test.go, flai/internal/upgrade/approve.go, flai/internal/upgrade/resolve.go, flai/internal/upgrade/session.go]
---
# T-4335 A session restores a block, approves it as it is, or adds an entry to its conversation, and counts a settled block apart

## Work

In `flai/internal/upgrade/blocks.go`, add three block actions to a session: restore, which writes the block back in the worktree as the project had it (a dropped project line) or as the template has it (a dropped template line or a conflict), as S-1015's ADR says, and marks it settled; approve, which keeps it as it is on disk and marks it settled, recording the operator's approval; and say, which adds an entry by its author to the block's conversation, kept where the ADR says. A settled block counts in the settled class in the session's status and in a file's classification, so its lines show gold. Test each action and a conversation of two entries. It waits for no task: it builds on S-1017's session and S-1018's resolutions.

## Done when

Restore, approve, and say change the worktree and the state as the story says, and a settled block counts as settled, under tests.

## Notes
