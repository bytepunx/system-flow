---
id: S-1074
type: story
nature: remediation
title: item_get and flai criteria list do not show a story's waivers, so its agent cannot see that the operator waived a criterion
status: done
owner: alex
created: 2026-12-28T23:35:29Z
updated: 2026-12-29T10:14:56Z
transitions:
  - to: ready
    at: 2026-12-29T08:09:10Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T08:09:17Z
    by: agent-S-1074
  - to: review
    at: 2026-12-29T09:23:42Z
    by: agent-S-1074
  - to: validate
    at: 2026-12-29T09:57:28Z
    by: flai
  - to: done
    at: 2026-12-29T10:14:56Z
    by: orchestrator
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
  source: log
  seconds: 6305
  priced_by: harness
  turns:
    - day: 2026-12-29
      ceremony: 1
      test_runs: 2
      work: 85
  subagents:
    - type: verifier
      runs: 1
      calls: 8
      cost: 0.4224
      last: 2026-12-29T09:02:39Z
  models:
    - model: claude-opus-5-6
      input: 1921
      output: 33451
      cache_read: 17952922
      cache_write: 443969
      cost: 7.819
    - model: claude-sonnet-5-6
      input: 18
      output: 7824
      cache_read: 596708
      cache_write: 113790
      cost: 0.4224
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
      seconds: 306
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 38
          output: 195
          cache_read: 1611534
          cache_write: 269290
          cost: 2.2389
        - model: claude-sonnet-5-6
          input: 40
          output: 237
          cache_read: 1062713
          cache_write: 187614
          cost: 0.6595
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
  delivery: 2026-12-29T08:51:00Z
  basis: "Its own forecast of 37m; 1st in the pull order with an in-progress limit of 4, behind S-1014 and S-1065."
  by: flai
  at: 2026-12-29T08:09:17Z
finalized:
  by: orchestrator
  at: 2026-12-28T23:56:07Z
evidence:
  - criterion: The cause I-0565 describes no longer occurs, with a test that reproduces it where one fits
    commit: 6959fec9ef87c509d98481f6e8cebfdb245f48e6
    files: [flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go]
    test: "TestItemGetGivesEachWaiverThatHolds, TestCriteriaOfGivesATickedCriterionsWaiver, TestCriteriaListKeepsATickedCriterionsWaiver, TestThePromptSaysHowCriteriaAreTicked: each fails on main's code without the change and passes with it"
    by: agent-S-1074
    at: 2026-12-29T09:23:38Z
  - criterion: "I-0565 is closed with `flai issue close I-0565 --reason` saying what fixed it"
    commit: 3824c317becf3f5ee44998e051c238fda250228c
    files: [design/issues/I-0565-item-get-and-flai-criteria-list-do-not-show-a-story-s-waivers-so-its-agent.md, design/issues/summary.md]
    test: "I-0565 reads status closed with its reason; the close-out's flai check passed"
    by: agent-S-1074
    at: 2026-12-29T09:23:38Z
---
# S-1074 item_get and flai criteria list do not show a story's waivers, so its agent cannot see that the operator waived a criterion

## Goal

This story remediates [I-0565](../../../design/issues/I-0565-item-get-and-flai-criteria-list-do-not-show-a-story-s-waivers-so-its-agent.md), "item_get and flai criteria list do not show a story's waivers, so its agent cannot see that the operator waived a criterion". The issue recommends this solution:

Return a story's `waivers` (each criterion, reason, by, and at) from the MCP `item_get` and `flai item show --json`. In `flai criteria list` and its `--json`, mark each waived criterion with its waiver. Have the story prompt say that a waived criterion needs no tick from its agent.

## Acceptance criteria
- [x] The cause I-0565 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0565 is closed with `flai issue close I-0565 --reason` saying what fixed it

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
- 2026-12-29T09:57:28Z: moved to validate: approved by orchestrator at 2026-12-29T09:56:47Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 6959fec9ef87c509d98481f6e8cebfdb245f48e6
- Lane: S-1074-20261229T095729Z
- Enqueued verified: 6959fec9ef87c509d98481f6e8cebfdb245f48e6
- At: 2026-12-29T10:14:56Z

Verdict: accept. Both criteria are met at 6959fec9ef87c509d98481f6e8cebfdb245f48e6, whose flai verify passed every step.

- 1: flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, flai/cmd/criteria.go, flai/cmd/criteria_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md
- 2: design/issues/I-0565-item-get-and-flai-criteria-list-do-not-show-a-story-s-waivers-so-its-agent.md, design/issues/summary.md
