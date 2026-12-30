---
id: S-1094
type: story
nature: improvement
title: A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days
status: backlog
owner: alex
created: 2026-12-30T12:32:58Z
updated: 2026-12-30T12:54:14Z
transitions: []
tags: [cli]
topics: [workflow, orchestration]
touches: [design/adrs/README.md, flai/internal/workitem/dated.go, flai/internal/workitem/dated_test.go, flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, flai/internal/mcpserver/work.go, flai/internal/mcpserver/work_test.go, flai/internal/mcpserver/folder_test.go, flai/cmd/move.go, flai/cmd/block_until_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/serve/dated_block.go, flai/internal/serve/dated_block_test.go, flai/internal/serve/agents_launch.go, design/system/workflow.md, design/system/work-hierarchy.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/conventions.md, docs/operators/index.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, template/CHANGELOG.md, design/issues/I-0512-a-story-blocked-on-a-date-keeps-its-in-progress-lane-until-the-date-comes-so-s.md, design/issues/summary.md]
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
      seconds: 307
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 32028
          cache_read: 4220838
          cache_write: 317115
          cost: 4.0218
    - kind: orchestrator
      seconds: 155
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 22
          output: 185
          cache_read: 829052
          cache_write: 179961
          cost: 1.2738
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 9
          output: 5799
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h48m
    by: flai
    at: 2026-12-30T12:32:58Z
  value: 118
  by: planner-S-1094
  at: 2026-12-30T12:54:14Z
forecast:
  duration: 2h
  delivery: 2026-12-31T02:04:00Z
  basis: "Raised from flai's 1h1m (129 s per unit of size, 2 criteria and 26 touches): seven finished stories on blocks, threads, and flai serve's look took 32m to 6h16m of agent time, median 3h25m, and this one is narrower than the longest four. 16th in the pull order with an in-progress limit of 4."
  by: planner-S-1094
  at: 2026-12-30T12:54:14Z
---
# S-1094 A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days

## Goal

This story remediates [I-0512](../../../design/issues/I-0512-a-story-blocked-on-a-date-keeps-its-in-progress-lane-until-the-date-comes-so-s.md), "A story blocked on a date keeps its in-progress lane until the date comes, so S-1014 holds one of two lanes for 16 days", which the analysis in [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0512 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0512 is closed with `flai issue close I-0512 --reason` saying what fixed it

## Tasks
- T-4714 An ADR decides that a story blocked until a date gives up its lane, waits in ready, and is unblocked by flai serve when the date comes
- T-4715 wait_for_work passes over a blocked ready story, and the first pullable story of the board is never a blocked one
- T-4716 flai block --until blocks a story until a date and moves one in progress back to ready in the same write
- T-4717 flai serve closes a dated block when its date comes and starts the story's agent once a lane is free
- T-4718 The conventions, the design, and the guides say how a story waits for a date, and I-0512 is closed

## Notes

The analyzer found I-0512: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0512. time_lost_per_cycle 1h48m carried over from I-0512's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h23m derived from its cost and count.

Strategic usage carried over from I-0512: analyzer 1m3s, 0.8742 USD.

### Planning

Planned by planner-S-1094 on 2026-12-30, against main at `332553f00`. The plan is summarised on TH-1772.

The cause, read in the code. `BlockItem` only appends an interval, so the story keeps its state. `flai serve` counts the room of a lane by the stories in every active state, blocked or not. A block's reason is free text, so nothing in flai knows that it names a date, and nothing ends it on the day.

On 2026-12-30T08:19:24Z the operator moved S-1014 back to ready by hand. That freed the lane, but the block is still open, and someone must unblock S-1014 on or after 2027-01-04.

The proposed solution, which T-4714 records in an ADR:

1. `flai block <story> --until <date> --reason "<why>"` moves a story in progress back to ready with the block, so its lane is free at once.
2. The date is kept in the reason, in one exact form flai reads back, as `flai serve`'s awaiting block names its thread (ADR-0205). No front-matter key is added.
3. `flai serve` closes the block when the date comes, and the story starts like any other ready story.
4. A block without a date is unchanged.

A second fault was found in the code and not measured: `workitem.FirstClear` does not look at `Blocked`, so `wait_for_work` names a blocked ready story, which `story_start` then refuses. Stories waiting in ready for a date would make that common, so T-4715 fixes it here.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/cmd/move.go`, `flai/internal/serve/agents_launch.go` | Goal and layout: `flai block`, and the look that counts the room and starts agents. |
| `flai/internal/workitem/dated.go` and its test | Layout: new files beside `awaiting.go`, which holds the other reason flai reads. |
| `flai/internal/serve/dated_block.go` and its test, `flai/cmd/block_until_test.go` | Layout: new files, kept apart from the long ones they serve. |
| `boardview.go`, `work.go`, and the three test files beside them | Layout: `FirstClear` and its two readers. |
| `docs/users/flai-reference.md`, `docs/operators/settings.md` | Layout and co-change, 16% and 7%: `make flai-reference` writes the flag into both. |
| `workflow.md`, `work-hierarchy.md`, `flai-cli.md` | Design: each says a blocked item keeps its column, or describes `flai block`. Co-change 48% for `flai-cli.md`. |
| `docs/users/flai.md`, `docs/users/conventions.md`, `docs/operators/index.md` | Design, and co-change of 51% for `flai.md` and 14% for `index.md`: the guides on blocking. |
| `work-management.md`, its template copy, `template/CHANGELOG.md` | Design and co-change, 25%: agents are told there how to record a block. |
| `design/adrs/README.md` | Goal: the solution is a decision. The ADR's own file has no name yet; `task_done` adds it. |
| I-0512's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `flaiover/src`, `flaiover.md`, and `flaiover-dashboard.md`: the card and the item page show a block's reason already, which will name the date, and **Unblock** works on it. A date field in the dashboard's **Block…** is not in this story.
- `rules.go` and `item.go`: `BlockItem` and `UnblockItem` are used as they are, and no field is added, so `front-matter-fields.txt` stays too.
- `harness.go`, 6%: the prompts E-0040's stories render are not changed. The convention tells the agent.
- `folder.go`: it reads `FirstClear`, whose fix reaches it. Its test is a touch.
- `mcpserver/server.go`, 9%, `strategic-agents.md`, 8%, and `git.md`, 6%: nothing in them changes for a dated block.

No folder touch.

Tasks and layers:

1. T-4714 and T-4715, which share no file.
2. T-4716.
3. T-4717.
4. T-4718.

No `after`: the story reads nothing another open story writes. S-1091 also touches `agents_launch.go` and several of the documents; a trial merge judges that.

Figures:

- Forecast 2h, raised from flai's 1h1m. Seven finished stories on blocks, threads, and `flai serve`'s look, S-0498, S-0723, S-0862, S-1061, S-1063, S-1064, and S-1067, took 32m to 6h16m of agent time, with a median of 3h25m. This story is narrower than the longest four: it adds one condition to the look and no new way to start an agent, so it is set below them.
- Delivery 2026-12-31T02:04Z: flai's 01:05Z for 1h1m, moved by the 59 minutes added. flai moves it with the pull order.
- Cost of delay 118 USD a week, down from `flai cod`'s 270. flai takes 1h48m lost every week. The issue records it lost once, for a block of 16 days, so about 47m a week, at 150 USD an hour. It may still be high: the in-progress limit is 4 now, not 2, and S-1014 no longer holds a lane. The input, `time_lost_per_cycle` 1h48m, is unchanged.
