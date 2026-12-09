---
id: T-3886
type: task
nature: improvement
title: flai stream sync and task done's sync run a sub-project's install in the worktree when the rebase brings in its install paths, with a test that reproduces I-0454
status: done
parent: S-0914
owner: alex
created: 2026-12-09T05:08:02Z
updated: 2026-12-09T17:03:00Z
transitions:
  - to: ready
    at: 2026-12-09T16:06:01Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T16:26:31Z
    by: agent-S-0914
  - to: done
    at: 2026-12-09T17:03:00Z
    by: agent-S-0914
stream: S-0914
tags: [flai]
touches: [flai/internal/storygit/sync.go, flai/internal/storygit/install.go, flai/internal/storygit/install_test.go, flai/internal/verify/install.go, flai/cmd/stream.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, flai/internal/taskdone/taskdone.go, docs/users/flai-reference.md, flai/cmd/accept.go, flai/internal/verify/install_test.go]
after: [T-3884]
usage:
  source: log
  seconds: 2180
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 120
      output: 652
      cache_read: 6819292
      cache_write: 413271
      cost: 2.8476
---
# T-3886 flai stream sync and task done's sync run a sub-project's install in the worktree when the rebase brings in its install paths, with a test that reproduces I-0454

## Work

Build the rule T-3882's ADR records.

- In `flai/internal/storygit/install.go`, add an `InstallFunc` that `SyncOptions` takes as `Install`, the way it takes `Fix`. Nil installs nothing, so `flai accept`'s `Rebase` and the merge queue are unchanged. After a clean rebase, `afterClean` in `flai/internal/storygit/sync.go` lists the paths between the old merge base and the commit the rebase was onto (`nameOnlyArgs`), after the lint fix. It calls `Install` with the worktree's root and those paths, and records the runs in a new `SyncResult.Installs` (`installs` in JSON). A resumed rebase uses the commit it was onto, as its other after-clean steps do. An empty old merge base runs nothing and logs why. A failed run is logged at warn and the sync stands.
- In `flai/internal/verify/install.go`, add the `storygit.InstallFunc` that reads the rebased worktree's manifest and runs T-3884's runner there, as `CheckoutFix` gives the fix.
- Pass it from `flai stream sync` (`flai/cmd/stream.go`) and from `flai task done`'s sync (`flai/internal/taskdone/taskdone.go`). Print each run in `flai/cmd/stream_sync.go`: a line per install, and for a failure the command to run by hand and where. Say so in `flai stream sync`'s help and regenerate `docs/users/flai-reference.md` with `make flai-reference`.
- Tests in `flai/internal/storygit/install_test.go` reproduce I-0454 with real git. Main changes a sub-project's `package.json` after the branch starts, and the sync runs that sub-project's install once in the worktree. Main changes no install path: nothing runs. A failed install leaves the sync synced with the failure listed. A resumed rebase installs too. Add a print test to `flai/cmd/stream_sync_test.go`.

Waits for T-3884, whose runner it calls.

## Done when

- A sync whose rebase brings in a sub-project's install path runs that install in the worktree, and one that brings none runs nothing, as the tests show.
- A failed install never stops the sync, and its text and `--json` output name it.
- `flai task done`'s sync installs the same way.
- `docs/users/flai-reference.md` is current, and `flai test` passes on the changed paths.

## Notes

The close-out (`scripts/close-out.sh`) and the rebase and resolve job run `flai stream sync`, so they need no change of their own.
