---
id: T-3850
type: task
nature: improvement
title: The issue merge merges the body around an issue's instances by sections, so a close on the branch meets main's remediates line without a stop
status: done
parent: S-0912
owner: alex
created: 2026-12-09T05:06:38Z
updated: 2026-12-09T17:10:51Z
transitions:
  - to: ready
    at: 2026-12-09T16:56:55Z
    by: agent-S-0912
  - to: in-progress
    at: 2026-12-09T16:56:56Z
    by: agent-S-0912
  - to: done
    at: 2026-12-09T17:10:51Z
    by: agent-S-0912
stream: S-0912
tags: [flai, sync, issues]
touches: [flai/internal/issues/merge.go, flai/internal/issues/merge_test.go, flai/cmd/stream_sync_test.go]
after: [T-3847]
usage:
  source: log
  seconds: 835
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 48
      output: 287
      cache_read: 2110169
      cache_write: 132104
      cost: 0.8831
---
# T-3850 The issue merge merges the body around an issue's instances by sections, so a close on the branch meets main's remediates line without a stop

## Work

Make `issues.Merge` settle what T-3847's tests show it refuses. It waits for T-3847, whose tests it turns green and whose Notes say which part stops.

- In `flai/internal/issues/merge.go`, where `Merge` takes `parts.head` and `parts.tail` through `pick` and refuses when both sides changed one, merge that part with `storygit.MergeMarkdown` from its three versions when `pick` does not settle it. Lines both sides add at one place come main's first (ours, as `Stages` names them), as S-0859's hand resolution put them. Keep the refusal, wrapping `ErrNotMerged` with the section `MergeMarkdown` names, for what it cannot settle.
- When T-3847's Notes name another part that stops, such as a front matter key, settle it here too and say how in this task's Notes.
- Remove the `t.Skip` lines naming I-0433 from `flai/internal/issues/merge_test.go` and `flai/cmd/stream_sync_test.go`.

## Done when

- T-3847's tests pass without their skips, and the case with both sides changing `## Description` differently still refuses.
- `flai test flai/internal/issues flai/cmd` passes.

## Notes
