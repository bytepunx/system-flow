---
id: T-4561
type: task
nature: improvement
title: item_get and flai show give the evidence of each ticked criterion
status: done
parent: S-1064
owner: alex
created: 2026-12-28T19:58:37Z
updated: 2026-12-28T22:03:56Z
transitions:
  - to: ready
    at: 2026-12-28T21:15:39Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T21:15:39Z
    by: system-flow
  - to: done
    at: 2026-12-28T22:03:56Z
    by: agent-S-1064
stream: S-1064
tags: [cli]
touches: [flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, flai/cmd/items.go, flai/cmd/workitems_test.go, flai/internal/mcpserver/folder.go]
after: [T-4528, T-4531]
usage:
  source: log
  seconds: 2897
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 93
      output: 10554
      cache_read: 1869618
      cache_write: 83859
      cost: 1.0541
---
# T-4561 item_get and flai show give the evidence of each ticked criterion

## Work

Criterion 1, the reads that `flai criteria list` and the review page do not cover. It waits for T-4528, whose record it shows, and for T-4531, which changes `server.go` too.

- `item_get` answers `ItemOut` (`flai/internal/mcpserver/server.go`), which lists its fields one by one and has none for this. Add the evidence, with a schema description, and fill it for a story. It has no field for `waivers` either: add that beside it, so that a reader sees why a criterion is unticked.
- `flai show` (`flai/cmd/items.go`) prints each waiver. Print each ticked criterion's evidence the same way. `flai show --json` carries the front matter already: check that the new block is in it.

## Done when

- Tests cover the success path: `item_get` and `flai show` give the commit, the files, and the test of a criterion ticked with evidence. They also cover the other cases:
  - a story with no evidence and no waiver answers as today, without the two fields
  - a criterion the operator ticked shows as ticked with no evidence
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1064.
