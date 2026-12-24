---
id: S-1059
type: story
nature: remediation
title: The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans
status: in-progress
parent: E-0043
owner: alex
created: 2026-12-24T04:21:24Z
updated: 2026-12-24T06:16:58Z
transitions:
  - to: ready
    at: 2026-12-24T04:31:37Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-24T06:16:58Z
    by: agent-S-1059
tags: [docs]
touches: [docs/operators/index.md, design/issues/I-0525-the-operators-guide-s-shell-list-names-e-0043-stories-with-gap-until-s-nnnn-a.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 131
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 12328
          cache_read: 1071864
          cache_write: 73414
          cost: 1.0484
    - kind: orchestrator
      seconds: 155
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 30
          output: 262
          cache_read: 1237454
          cache_write: 80845
          cost: 0.4992
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-24T04:21:24Z
  value: 25
  by: planner-S-1059
  at: 2026-12-24T04:28:26Z
forecast:
  duration: 15m
  delivery: 2026-12-24T06:36:00Z
  basis: "Its own forecast of 15m; 1st in the pull order with an in-progress limit of 2, behind S-1014."
  by: flai
  at: 2026-12-24T06:16:25Z
finalized:
  by: orchestrator
  at: 2026-12-24T04:30:43Z
---
# S-1059 The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans

## Goal

This story remediates [I-0525](../../../design/issues/I-0525-the-operators-guide-s-shell-list-names-e-0043-stories-with-gap-until-s-nnnn-a.md), "The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0525 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0525 is closed with `flai issue close I-0525 --reason` saying what fixed it

## Tasks
- T-4506 Reword the operators guide's five 'Gap until' rows into the planned-work form, and add the git remote steps to its I-0490 row
- T-4507 Close I-0525 with flai issue close, naming the rows reworded

## Notes

Cost of delay inputs set by flai from I-0525. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T04:21:17Z, 0 days before this story; under one cycle counts as one).

### Planning

The solution proposed, from I-0525's instance and the recommendation on TH-1606: reword the five rows S-1030 wrote in `docs/operators/index.md` § What you still do in a shell into the form the rows above them use. Each reads "Gap. S-nnnn adds a method and a button for it", in the present tense, naming the story as planned work and not as a method already built:

| Row | Story named |
|-----|-------------|
| Open a story's narrative and worktree, with `flai stream open` | S-1043 |
| Push a story's branch to the forge, with `flai forge push` | S-1042 |
| Back-fill usage, with `flai serve agent usage --all --write` | S-1044 |
| Make a project's design folder, with `flai design init` | S-1045 |
| Repair a story worktree's git pointers, with `git worktree repair` | S-1057, which E-0043's planner drafted after S-1030 wrote the row; it has `flai serve` repair them itself |

The guide's I-0490 row also gains adding the remote with `git remote add origin`, which inventory rows A25, B6, and B87 in `design/system/flaiover-dashboard.md` give to I-0490. B87's `git push origin --delete` goes in the same row, since the inventory gives it to I-0490 too.

The first criterion's test does not fit. The cause is wording in one guide, not code. `flai check` already advises `docs.unstarted-story` on each of these lines, since each names a story in backlog, and it stays advisory: the neighbouring rows name stories in backlog and ready the same way, as S-1030's criterion 6 requires. A new rule that matches the word "until" is proposed on the plan's thread, not built here.

No `after`: S-1030 is accepted, and its rows are on main.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `docs/operators/index.md` | Design: the rows I-0525 names, lines 55 and 57–61 |
| `design/issues/I-0525-…md` | Criterion 2: `flai issue close` writes it |
| `design/issues/summary.md` | Co-change, 10%: `flai issue close` regenerates it |

Not taken: `design/system/flai-cli.md` and `docs/users/flai.md` (76%), `design/system/flaiover-dashboard.md` (35%), and `docs/users/flaiover.md` (31%). The story changes no behaviour and no inventory row. No folder touch.

S-1058 adds rows of its own to the same table and rewrites none of these. The trial merge judges the shared file.

Figures:

- Forecast 15m, raised from `flai forecast`'s 7m. That figure sized the story at two criteria and no touches. The work is one section's six rows, one issue to close, and the close-out. Delivery moved by the same 8m.
- Cost of delay 25 USD a week, as `flai cod` gives from flai's input: 10m lost per 168h cycle at 150 USD an hour. No reason to adjust it.
