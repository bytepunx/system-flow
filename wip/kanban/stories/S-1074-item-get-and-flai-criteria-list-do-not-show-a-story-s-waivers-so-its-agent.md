---
id: S-1074
type: story
nature: remediation
title: item_get and flai criteria list do not show a story's waivers, so its agent cannot see that the operator waived a criterion
status: backlog
owner: alex
created: 2026-12-28T23:35:29Z
updated: 2026-12-29T00:53:55Z
transitions: []
tags: [cli]
topics: [workflow, review]
touches: [flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md, design/issues/I-0565-item-get-and-flai-criteria-list-do-not-show-a-story-s-waivers-so-its-agent.md, design/issues/summary.md]
after: [S-1056]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 242
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 34
          output: 23525
          cache_read: 3479539
          cache_write: 271723
          cost: 3.3403
    - kind: orchestrator
      seconds: 103
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 9
          output: 50
          cache_read: 397717
          cache_write: 55447
          cost: 0.5307
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-28T23:35:29Z
  value: 50
  by: planner-S-1074
  at: 2026-12-28T23:53:26Z
forecast:
  duration: 37m
  delivery: 2026-12-29T18:15:00Z
  basis: "Its own forecast of 37m; 33rd in the pull order with an in-progress limit of 4, behind S-1014, S-1056, S-1057, S-1061, S-1076, S-1065, S-1069, S-1077, S-1070, S-1066, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1063, S-1067, S-1071, S-1072 and S-1073."
  by: flai
  at: 2026-12-29T00:53:55Z
finalized:
  by: orchestrator
  at: 2026-12-28T23:56:07Z
---
# S-1074 item_get and flai criteria list do not show a story's waivers, so its agent cannot see that the operator waived a criterion

## Goal

This story remediates [I-0565](../../../design/issues/I-0565-item-get-and-flai-criteria-list-do-not-show-a-story-s-waivers-so-its-agent.md), "item_get and flai criteria list do not show a story's waivers, so its agent cannot see that the operator waived a criterion". The issue recommends this solution:

Return a story's `waivers` (each criterion, reason, by, and at) from the MCP `item_get` and `flai item show --json`. In `flai criteria list` and its `--json`, mark each waived criterion with its waiver. Have the story prompt say that a waived criterion needs no tick from its agent.

## Acceptance criteria
- [ ] The cause I-0565 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0565 is closed with `flai issue close I-0565 --reason` saying what fixed it

## Tasks
- T-4600 item_get gives a story's waivers, each with its criterion, reason, author, and time
- T-4601 flai criteria list and flai show keep naming a criterion's waiver once it is ticked
- T-4602 The story's agent is told where its waivers are and that a waived criterion needs no tick from it
- T-4603 The CLI design, the workflow, and the user guide say where a waiver is read, and I-0565 is closed

## Notes

Cost of delay inputs set by flai from I-0565. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-28T23:33:50Z, 0 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1074 on 2026-12-28 against the code on main.

What the code does today:

- `item_get` gives no waiver: `ItemOut` in `flai/internal/mcpserver/server.go` has no field for it. `design/system/work-hierarchy.md` says that it does. T-4600 fixes this, the main cause.
- `flai criteria list`, its `--json`, and `flai show` already give the waiver of an unticked criterion, since S-0969. They drop it once the box is ticked. S-1056 shows it: its front matter holds two waivers, both boxes were ticked later, and the list names neither. T-4601 fixes this.
- The issue's `flai item show` is `flai show`. Its `--json` prints the item's front matter whole, `waivers` included, so it needs no change.
- The prompt tells the agent to ask for a waiver, but not where to read one. T-4602 fixes this.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `server.go` and `folder.go` in `flai/internal/mcpserver` | Goal: what `item_get` answers, and its description |
| `flai/internal/itemedit/criteria.go`, `flai/cmd/criteria.go` | Goal: what `flai criteria list` prints |
| `flai/internal/harness/harness.go` | Goal: the story prompt |
| `server_test.go`, the two `criteria_test.go`, `harness_test.go` | Layout, and co-change for `harness_test.go` (41%) and `server_test.go` (27%) |
| `design/system/flai-cli.md`, `docs/users/flai.md` | Design: they describe these answers. Co-changes too (16% and 18%) |
| `design/system/workflow.md` | Design: what the story's agent does with a waiver |
| I-0565's file and `design/issues/summary.md` | Criterion 2 |

Not taken:

- `docs/users/flai-reference.md`: no command's help changes.
- `work-management.md` and its template copy: they already say to move the story once the criterion is waived. S-1070 changes their words on waivers.
- `flai/internal/mcpserver/folder_test.go` and `docs/operators/settings.md`: `item_get`'s answer is tested in `server_test.go`, and no setting changes.
- The dashboard: it reads the waivers from the story's front matter already.

No folder touch.

`after`: S-1056. I-0565's own file is on that story's branch alone, and T-4603 reads and closes it. S-1070 is not named: it changes what a waiver passes, and this story changes only where a waiver is shown. The two share several files, which a trial merge judges.

Figures:

- Forecast 37m, `flai forecast`'s own figure once the touches were written: size 16 (2 criteria, 14 touches). It stands unadjusted.
- Cost of delay 50 USD a week, as `flai cod` works it out from 20m of time lost per cycle at `planning.hour_rate` 150. It stands unadjusted.
