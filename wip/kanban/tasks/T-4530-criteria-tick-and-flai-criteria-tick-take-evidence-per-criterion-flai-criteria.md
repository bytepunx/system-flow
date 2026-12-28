---
id: T-4530
type: task
nature: improvement
title: criteria_tick and flai criteria tick take evidence per criterion, flai criteria list shows it, and the dashboard's tick needs none
status: done
parent: S-1064
owner: alex
created: 2026-12-24T17:21:31Z
updated: 2026-12-28T21:14:19Z
transitions:
  - to: ready
    at: 2026-12-28T20:31:35Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T20:31:35Z
    by: system-flow
  - to: done
    at: 2026-12-28T21:14:19Z
    by: agent-S-1064
stream: S-1064
tags: [cli]
touches: [flai/internal/mcpserver/criteria.go, flai/internal/mcpserver/criteria_test.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go, flai/internal/hostapi/writes_test.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/internal/itemedit/itemedit.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4528]
usage:
  source: log
  seconds: 2564
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 432
      output: 48843
      cache_read: 8652272
      cache_write: 388087
      cost: 4.8783
---
# T-4530 criteria_tick and flai criteria tick take evidence per criterion, flai criteria list shows it, and the dashboard's tick needs none

## Work

Criterion 1, the tools. It waits for T-4528, whose record it writes.

- `criteria_tick` (`flai/internal/mcpserver/criteria.go`): take evidence per criterion (commit, files, test) and pass it to `itemedit.Tick`. Describe the parameters in the tool's description.
- `flai criteria tick` (`flai/cmd/criteria.go`): the same, as flags. `flai criteria list` prints each criterion's evidence.
- The host method `item.criteria` (`flai/internal/hostapi/writes_items.go`) ticks as the operator, with no evidence.

## Done when

- Tests cover the success path: a tick with evidence through MCP and through the CLI is kept, and the list shows it. They also cover the failure paths:
  - a tick without evidence is refused, naming the parameters to give
  - a tick naming a criterion number that does not exist is refused
  - the operator's tick through `item.criteria` needs none
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
