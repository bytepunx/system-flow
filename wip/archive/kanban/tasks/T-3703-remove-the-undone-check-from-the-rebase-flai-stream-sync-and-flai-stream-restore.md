---
id: T-3703
type: task
nature: improvement
title: Remove the undone check from the rebase, flai stream sync, and flai stream restore
status: done
parent: S-0868
owner: alex
created: 2026-12-03T22:42:48Z
updated: 2026-12-03T23:13:53Z
transitions:
  - to: ready
    at: 2026-12-03T22:43:09Z
    by: agent-S-0868
  - to: in-progress
    at: 2026-12-03T23:01:48Z
    by: agent-S-0868
  - to: done
    at: 2026-12-03T23:13:53Z
    by: agent-S-0868
stream: S-0868
tags: []
touches: [flai/internal/storygit/undone.go, flai/internal/storygit/undone_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/storygit/mdmerge_test.go, flai/internal/storygit/fix.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, flai/cmd/stream.go, flai/cmd/stream_restore.go, flai/cmd/stream_restore_test.go, flai/cmd/branch.go, flai/cmd/branch_test.go, flai/cmd/kluster.go, flai/internal/roles/conditions.go, flai/internal/taskdone/taskdone_test.go]
after: [T-3702]
usage:
  source: log
  seconds: 725
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 87
      output: 22602
      cache_read: 6407235
      cache_write: 176775
      cost: 2.7193
---
# T-3703 Remove the undone check from the rebase, flai stream sync, and flai stream restore

## Work

Delete the producer: `storygit/undone.go` and its tests, the sync's `checkUndone`/`withRecordedUndone`/record under `.flai-cache`, `SyncResult.UndoesMain`, the sync's warning and `--json` `undoes_main`, `flai stream restore` and its registration, and `branch.go`'s undone return, with the callers in `accept.go` and `accept_resolve.go` it changes. The rebase leaves the branch's content as it is: nothing is recorded or warned when the rebased branch removes lines main added. Waits for T-3702, which removes the consumers, so each task leaves the tree building.

## Done when

- `grep -rn "Undone\|undoes_main\|UndoesMain\|stream restore" flai/` finds nothing but history in comments that name an ADR as superseded; `flai test` on the changed paths passes but for the generated-reference tests the last task regenerates.

## Notes
