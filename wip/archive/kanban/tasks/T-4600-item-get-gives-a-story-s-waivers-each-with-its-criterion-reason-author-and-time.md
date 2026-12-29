---
id: T-4600
type: task
nature: remediation
title: item_get gives a story's waivers, each with its criterion, reason, author, and time
status: done
parent: S-1074
owner: alex
created: 2026-12-28T23:52:27Z
updated: 2026-12-29T08:22:27Z
transitions:
  - to: ready
    at: 2026-12-29T08:11:01Z
    by: agent-S-1074
  - to: in-progress
    at: 2026-12-29T08:11:02Z
    by: agent-S-1074
  - to: done
    at: 2026-12-29T08:22:27Z
    by: agent-S-1074
stream: S-1074
tags: [cli]
touches: [flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go]
usage:
  source: log
  seconds: 685
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 45
      output: 786
      cache_read: 421907
      cache_write: 10434
      cost: 0.1838
    - model: claude-sonnet-5-6
      input: 18
      output: 7824
      cache_read: 596708
      cache_write: 113790
      cost: 0.4224
---
# T-4600 item_get gives a story's waivers, each with its criterion, reason, author, and time

## Work

This is the main cause of I-0565. `ItemOut` in `flai/internal/mcpserver/server.go` has no field for the waivers, though `workitem.Item.Waivers` holds them and `design/system/work-hierarchy.md` already says that `item_get` gives them.

- `server.go`: give `ItemOut` a `waivers` list of `workitem.Waiver`, left out when there is none, with a schema description that says what a waiver is. Set it in `itemOut` from `workitem.LiveWaivers(it.Waivers, it.Body)`, so that a waiver whose criterion was reworded by hand, which no longer holds, is not given. A waived criterion that is ticked keeps its waiver there.
- `folder.go`: the description of `item_get` says that a story carries `waivers`, the criteria the operator waived, and that such a criterion needs no tick from the story's agent.

Write the test first, in `server_test.go`, beside `TestItemGetCarriesTheKeptPullRequest`, and see it fail. It reproduces the issue: the operator waives a criterion of a story, and `item_get` gives it.

It waits for no other task.

## Done when

- `item_get` on a story with two waived criteria gives both, each with `criterion`, `reason`, `by`, and `at`.
- Tests cover a story with no waiver and a task, which carry no `waivers` key; a waiver whose criterion was reworded, which is left out; and a waived criterion that was then ticked, whose waiver is still given.
- The description of `item_get` names `waivers`.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1074.
