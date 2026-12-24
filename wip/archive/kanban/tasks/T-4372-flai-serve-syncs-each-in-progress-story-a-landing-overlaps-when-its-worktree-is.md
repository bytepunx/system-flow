---
id: T-4372
type: task
nature: improvement
title: flai serve syncs each in-progress story a landing overlaps when its worktree is clean and idle, and tells its agent what landed and what the sync did
status: done
parent: S-1029
owner: alex
created: 2026-12-23T03:38:34Z
updated: 2026-12-23T04:43:52Z
transitions:
  - to: ready
    at: 2026-12-23T03:49:22Z
    by: agent-S-1029
  - to: in-progress
    at: 2026-12-23T03:49:22Z
    by: agent-S-1029
  - to: done
    at: 2026-12-23T04:43:52Z
    by: agent-S-1029
stream: S-1029
tags: [cli]
touches: [flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/serve.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go]
after: [T-4369]
usage:
  source: log
  seconds: 3270
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 325
      output: 36455
      cache_read: 7918030
      cache_write: 288166
      cost: 3.8879
---
# T-4372 flai serve syncs each in-progress story a landing overlaps when its worktree is clean and idle, and tells its agent what landed and what the sync did

## Work

Criterion 4. It waits for T-4369, whose ADR decides the trigger and the notice's words.

- No flai serve code syncs a story in progress today. Add a pass in a new file, `flai/internal/serve/landsync.go`, and start it where `flai/internal/serve/serve.go` starts the other passes. At each new main head, for each in-progress story whose branch overlaps main's move by the gate's function (`verify.BehindMainWhen`, as `lookBehind` uses it), sync it once per head with `storygit.Sync`. Do this only when `storygit.Uncommitted` finds its worktree clean and no flai serve job runs in it (`storygit.JobRefusal`, ADR-0344). Otherwise do nothing: the agent's next `task_done` or `flai stream sync` syncs it.
- A sync that stops on a conflict follows ADR-0400 §5's sync row: the merger takes it while it can run, and otherwise the rebase waits in the worktree for the agent.
- Tell the agent what landed and what the sync did. The `overlapped` notice is written by `RecordOverlap` (`flai/internal/itemedit/notice.go`) when a story lands. Give it the sync's outcome (synced clean, stopped with the merge recorded, stopped for the agent, or left for the next sync and why), or add a notice of its own if the ADR says so.
- Journal each sync with the story, the head, and the outcome.

## Done when

- `landsync_test.go` shows an overlapping in-progress story synced once per head when clean and idle. A story with uncommitted changes, or with a job running, is left alone. A story that does not overlap is left alone.
- The agent's notice names the landed story and the sync's outcome, as a test in `notice_test.go` or `landsync_test.go` shows.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1029.
