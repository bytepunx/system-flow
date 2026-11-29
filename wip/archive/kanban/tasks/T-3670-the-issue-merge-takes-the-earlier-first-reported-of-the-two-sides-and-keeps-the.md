---
id: T-3670
type: task
nature: improvement
title: The issue merge takes the earlier first_reported of the two sides and keeps the count its instances reproduce
status: done
parent: S-0860
owner: alex
created: 2026-11-29T08:00:12Z
updated: 2026-11-29T09:16:09Z
transitions:
  - to: ready
    at: 2026-11-29T08:53:34Z
    by: agent-S-0860
  - to: in-progress
    at: 2026-11-29T08:53:35Z
    by: agent-S-0860
  - to: done
    at: 2026-11-29T09:16:09Z
    by: agent-S-0860
stream: S-0860
tags: [flai, sync, issues]
touches: [flai/internal/issues/merge.go, flai/internal/issues/merge_test.go]
after: [T-3669]
usage:
  source: log
  seconds: 1354
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 15
      output: 5128
      cache_read: 954763
      cache_write: 57802
      cost: 0.6298
---
# T-3670 The issue merge takes the earlier first_reported of the two sides and keeps the count its instances reproduce

## Work

Fix what T-3669's merge tests show `issues.Merge` gets wrong. It waits for T-3669, whose tests and Notes say which instances are the merge's.

- `first_reported` takes the earlier of the two sides when both changed it, as `last_reported` already takes the later, instead of stopping the merge as a conflict: a bump on either side can only move it earlier.
- When a test shows the merged count wrong, fix `mergedTally` or the instance count it is given (`held`), so the count is the base's plus the occurrences each side added. Do not recount from the instance blocks alone: an issue's count may exceed its blocks, as a transferred issue's does.
- Remove the `t.Skip` from the merge tests T-3669 wrote.

## Done when

- T-3669's merge tests pass with no skip, and `go test ./internal/issues/` passes.
- A merge where both sides moved `first_reported` gives the earlier one and stops on nothing.

## Notes
