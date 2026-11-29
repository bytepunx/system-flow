---
id: T-3671
type: task
nature: improvement
title: The undone check passes over an issue file's count, cost, first_reported, last_reported, and updated lines that the branch replaces
status: done
parent: S-0860
owner: alex
created: 2026-11-29T08:00:20Z
updated: 2026-11-29T09:16:20Z
transitions:
  - to: ready
    at: 2026-11-29T08:53:35Z
    by: agent-S-0860
  - to: in-progress
    at: 2026-11-29T08:53:35Z
    by: agent-S-0860
  - to: done
    at: 2026-11-29T09:16:20Z
    by: agent-S-0860
stream: S-0860
tags: [flai, sync, issues]
touches: [flai/internal/storygit/undone.go, flai/internal/storygit/undone_test.go, flai/internal/storygit/sync_test.go, flai/cmd/stream_sync_test.go]
after: [T-3669]
usage:
  source: log
  seconds: 1365
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 62
      output: 20981
      cache_read: 3906260
      cache_write: 236489
      cost: 2.5765
---
# T-3671 The undone check passes over an issue file's count, cost, first_reported, last_reported, and updated lines that the branch replaces

## Work

Stop the undone check from reading a recomputed tally line of an issue file as main's words undone. It waits for T-3669, whose sync test shows the record this task removes, and whose `cmd/stream_sync_test.go` test it un-skips.

- In `flai/internal/storygit/undone.go`, a line of main's in an issue file's front matter whose key is `count`, `cost`, `first_reported`, `last_reported`, or `updated` is not undone when a line the branch adds to that front matter has the same key: the issue merge (ADR-0126) recomputes those values, so the branch's line replaces main's and drops none of its words. Every other line of an issue file, and every line of any other file, keeps the rules of ADR-0155, ADR-0297, and ADR-0309.
- Apply the rule in `notKept`, so `FindUndone` at sync and `RecordedUndone` at accept and in the merge queue both use it, and a path recorded before the rule drops out of the record.
- An issue file is `<design>/issues/I-*.md` under the manifest's design folder. `storygit` cannot import `issues`, which imports it: take the match from the repository's layout or from `SyncOptions` in `sync.go`, whichever reaches both callers.
- Test it in `undone_test.go` and `sync_test.go`, a key the branch drops is still undone, and a body line of an issue file is judged as before. Remove the `t.Skip` from T-3669's sync test in `flai/cmd/stream_sync_test.go`.

## Done when

- T-3669's sync test passes with no skip: a branch that bumps an issue main bumped records no undone path.
- `go test ./internal/storygit/ ./cmd/` passes, and a non-issue path's undone lines are found as before.

## Notes
