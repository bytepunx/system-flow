---
id: T-3628
type: task
nature: improvement
title: Every rebase flai runs settles a stop on a Go file with the Go merge, and the trial merge leaves such a pair out
status: done
parent: S-0857
owner: alex
created: 2026-11-27T23:58:18Z
updated: 2026-11-29T00:04:14Z
transitions:
  - to: ready
    at: 2026-11-28T23:51:45Z
    by: agent-S-0857
  - to: in-progress
    at: 2026-11-28T23:51:45Z
    by: agent-S-0857
  - to: done
    at: 2026-11-29T00:04:14Z
    by: agent-S-0857
stream: S-0857
tags: [go, git]
touches: [flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/issues/generated.go, flai/internal/issues/generated_test.go]
after: [T-3625]
usage:
  source: log
  seconds: 749
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 70
      output: 410
      cache_read: 3526055
      cache_write: 171176
      cost: 1.4268
---
# T-3628 Every rebase flai runs settles a stop on a Go file with the Go merge, and the trial merge leaves such a pair out

## Work

Wire `MergeGo` from T-3625 into every rebase flai runs, which it waits for because it calls it. In `issues.FilesIn`, the `Shared` kind, the merges that can fail, takes every `.go` path as well as the shared markdown, and its `Merge` merges a `.go` path with `storygit.MergeGo` and a markdown path with `storygit.MergeMarkdown`, both through `mergeStopped`, so that `flai stream sync`, `flai task done`'s sync, `flai accept`, the merge queue's batch, and the rebase and resolve job share it. A path `Merged` takes keeps its own merge. The trial merge keeps reporting a `.go` path, as it does a shared markdown file (ADR-0326 §6), so `trial_test.go` is not changed. Update the doc comments of `Files`, `Shared`, `mergesShared`, `resolves`, `Unresolved`, `resolvable`, `SyncFiles`, and `FilesIn` to name the Go merge. When `MergeGo` refuses, the stop waits as today.

## Done when

- A real-git test in `sync_test.go` rebases a branch that appended a test function after the same function main's commit appended one to, with `Files.Shared` merging `.go` with `MergeGo`, and the rebase ends clean with both functions in the file.
- A real-git test shows a stop on a Go file where a side edited an existing function still waits.
- `generated_test.go` shows `FilesIn`'s `Shared` takes a `.go` path anywhere in the repository and still leaves out an issue file, and that `Unresolved` keeps a `.go` path.
- `flai test` on the changed packages passes.

## Notes
