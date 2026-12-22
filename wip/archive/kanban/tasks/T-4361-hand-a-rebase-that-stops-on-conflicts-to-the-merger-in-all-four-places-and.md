---
id: T-4361
type: task
nature: feature
title: Hand a rebase that stops on conflicts to the merger in all four places, and continue it once every file is approved
status: done
parent: S-1027
owner: alex
created: 2026-12-22T12:53:11Z
updated: 2026-12-22T16:24:38Z
transitions:
  - to: ready
    at: 2026-12-22T15:38:52Z
    by: agent-S-1027
  - to: in-progress
    at: 2026-12-22T15:38:52Z
    by: agent-S-1027
  - to: done
    at: 2026-12-22T16:24:38Z
    by: agent-S-1027
stream: S-1027
tags: [cli]
touches: [flai/internal/storygit/sync.go, flai/cmd/stream.go, flai/internal/taskdone/taskdone.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/cmd/accept.go, flai/cmd/accept_test.go, scripts/close-out.sh, docs/users/flai-reference.md, flai/cmd/accept_conflict_test.go, flai/cmd/branch.go, flai/cmd/mcp.go, flai/cmd/mcp_http.go, flai/cmd/plan.go, flai/cmd/root.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, flai/cmd/task_done.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/task.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/verifyjob.go, template/root/scripts/close-out.sh, flai/cmd/accept_merger.go, flai/internal/storygit/merger.go, flai/internal/storygit/merger_test.go, flai/internal/taskdone/merger_test.go, flai/internal/upgrade/syncmerger.go, flai/internal/upgrade/syncmerger_test.go, flai/internal/verify/rebased_merge_test.go]
after: [T-4356, T-4358, T-4360]
usage:
  source: log
  seconds: 2746
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2454
      output: 155858
      cache_read: 32678475
      cache_write: 1160080
      cost: 16.0701
---
# T-4361 Hand a rebase that stops on conflicts to the merger in all four places, and continue it once every file is approved

## Work

S-1027 criterion 2, all four places as TH-1567 decided. A rebase that stops on conflicts `resolvable` cannot settle goes to the merger while it can run (T-4360's check). Otherwise each place keeps today's behaviour.

- **The agent's sync.** `storygit.Sync` and `Rebase` in `flai/internal/storygit/sync.go`, `flai stream sync` in `flai/cmd/stream.go`, and `task_done`'s sync in `flai/internal/taskdone/taskdone.go`. On `StopConflicts`, record the rebase merge (T-4358) and leave the rebase waiting. Report that the merger has it, naming the story's merge and what to run once it is approved. The next `flai stream sync` resumes once every file is approved, and reports what still waits otherwise. `scripts/close-out.sh` stops on that report as it stops on a conflict today, with the merger's state in its message.
- **The rebase-and-resolve job.** In `settle` in `flai/internal/serve/resolvejob.go`, record the merge instead of aborting and sending back. Send the story to in-progress with a thread saying the merger has its conflicts. Its agent closes out again once the rebase completes.
- **The lane's state job.** In `runRebase` and `settle` in `flai/internal/serve/statejob.go`, do the same, with the lane's send-back.
- **`flai accept`.** In `sendBackUnsettled` in `flai/cmd/accept.go`, record the merge from the stop before the rebase is aborted, and continue it in the story's worktree, so that the merger works on the story's branch.
- With criterion 1's `rebased` rule from T-4356, a story whose merge is still open cannot reach review.

## Done when

- Tests in each of the four places show a stop on an unsettleable conflict recorded as a rebase merge while the merger can run, and today's behaviour while it cannot.
- A sync test shows `flai stream sync` resuming and completing the rebase once every file of the merge is approved, and refusing with what waits before then.
- A test shows the move to review refused while the story's merge is open.
- `flai test` on the changed paths passes.

## Notes
