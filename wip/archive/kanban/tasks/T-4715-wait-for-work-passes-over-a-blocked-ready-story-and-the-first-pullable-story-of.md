---
id: T-4715
type: task
nature: remediation
title: wait_for_work passes over a blocked ready story, and the first pullable story of the board is never a blocked one
status: done
parent: S-1094
owner: alex
created: 2026-12-30T12:52:55Z
updated: 2026-12-30T13:21:56Z
transitions:
  - to: ready
    at: 2026-12-30T13:15:28Z
    by: agent-S-1094
  - to: in-progress
    at: 2026-12-30T13:15:28Z
    by: agent-S-1094
  - to: done
    at: 2026-12-30T13:21:56Z
    by: agent-S-1094
stream: S-1094
tags: [cli]
touches: [flai/internal/workitem/boardview.go, flai/internal/mcpserver/work.go, flai/internal/mcpserver/work_test.go, flai/internal/mcpserver/folder_test.go]
usage:
  source: log
  seconds: 388
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 98
      output: 3842
      cache_read: 855744
      cache_write: 33874
      cost: 0.5188
---
# T-4715 wait_for_work passes over a blocked ready story, and the first pullable story of the board is never a blocked one

## Work

It waits for no task: this is wrong today, whatever T-4714 decides, and a dated story waiting in ready makes it common.

`workitem.FirstClear` returns the first ready card that is not held, and never looks at `Blocked`. `wait_for_work` answers `pull` with that card, in `work` in `flai/internal/mcpserver/work.go` and across a folder in `folder.go`. So it names a blocked story, `story_start` refuses it by `not-blocked`, and the agent is told to call `wait_for_work` again, which names the same story. `flai serve` is not affected: `readyStories` leaves blocked stories out.

- Have `FirstClear` skip a blocked card, so that `FirstPullable`, `wait_for_work`, and the folder's wait all do.
- When every ready story is blocked or held, `wait_for_work` waits as it does for held stories. Read what it tells the agent it waits for, and make those words true of a blocked story too.

## Done when

- With a blocked story first in ready and a clear one after it, `wait_for_work` names the clear one, in one project and across a folder.
- With only blocked stories in ready, `wait_for_work` waits and says why, and answers once the block is closed. A mix of held and blocked stories waits too.
- `FirstPullable` answers none when every ready story is blocked.
- Each new test fails on the code as it stands, and the existing hold tests pass unchanged.

## Notes
