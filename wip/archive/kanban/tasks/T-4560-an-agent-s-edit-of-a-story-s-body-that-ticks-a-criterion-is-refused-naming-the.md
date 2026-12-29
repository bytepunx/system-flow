---
id: T-4560
type: task
nature: improvement
title: An agent's edit of a story's body that ticks a criterion is refused, naming the tick that takes evidence
status: done
parent: S-1064
owner: alex
created: 2026-12-28T19:58:32Z
updated: 2026-12-28T22:03:37Z
transitions:
  - to: ready
    at: 2026-12-28T21:15:39Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T21:15:39Z
    by: system-flow
  - to: done
    at: 2026-12-28T22:03:37Z
    by: agent-S-1064
stream: S-1064
tags: [cli]
touches: [flai/internal/itemedit/itemedit.go, flai/internal/itemedit/bodyticks_test.go, flai/cmd/edit.go, flai/cmd/edit_test.go, flai/internal/mcpserver/items_write.go, flai/internal/mcpserver/items_write_test.go]
after: [T-4528, T-4531]
usage:
  source: log
  seconds: 2878
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 153
      output: 17255
      cache_read: 3056672
      cache_write: 137103
      cost: 1.7234
---
# T-4560 An agent's edit of a story's body that ticks a criterion is refused, naming the tick that takes evidence

## Work

Criterion 1, the way round it. It waits for T-4528, whose record and refusal it uses, and for T-4531, which changes `items_write_test.go` too.

`criteria_tick` and `flai criteria tick` are not the only way to tick a box. `item_edit` with a `body`, and `flai edit --body-stdin`, write the whole body, so an agent can tick a criterion there and give no evidence.

- In `itemedit.Apply` (`flai/internal/itemedit/itemedit.go`), compare the criteria before and after a change of the body, matching each by its words. When an agent's edit ticks one that was not ticked, or adds one already ticked, refuse it. The refusal names the criterion and `criteria_tick`.
- `item_edit` is always an agent's. `flai edit` is an agent's when `mover()` (`flai/cmd/move.go`) says so, as `flai criteria waive` judges it.
- The operator's edit is not refused. The dashboard's item page ticks by sending the whole body through `item.edit`, so this keeps the operator's tick there working with no evidence.
- An edit of the body that unticks or rewords a criterion ends its evidence, as `LiveWaivers` ends a waiver.

## Done when

- Tests cover the success path: an agent's edit that leaves the ticks as they were is written, and so is the operator's edit that ticks one. They also cover the failure paths:
  - an agent's edit that ticks a criterion is refused, and the item is unchanged
  - an agent's edit that adds a criterion already ticked is refused
  - an edit that unticks or rewords a ticked criterion drops its evidence
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1064.
