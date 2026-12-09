---
id: S-0906
type: story
nature: remediation
title: "A refusal and a command's help name the baseline's states where a project's workflow adds one: has-task says before it goes to review, flai board limit lists ready, in-progress, or review"
status: done
owner: alex
created: 2026-12-09T00:06:16Z
updated: 2026-12-09T02:09:18Z
transitions:
  - to: ready
    at: 2026-12-09T00:38:58Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T01:23:06Z
    by: agent-S-0906
  - to: review
    at: 2026-12-09T02:07:58Z
    by: agent-S-0906
  - to: done
    at: 2026-12-09T02:09:18Z
    by: orchestrator
tags: [flai]
topics: [workflow]
touches: [flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/cmd/workflow_e2e_test.go, flaiover/src/lib/server/workflow.test.ts, design/system/workflow.md, design/issues/I-0403-a-refusal-and-a-command-s-help-name-the-baseline-s-states-where-a-project-s.md, design/issues/summary.md, flai/internal/mcpserver/server.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2727
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 1
      work: 49
  models:
    - model: claude-opus-5-5
      input: 106
      output: 15955
      cache_read: 11652700
      cache_write: 255809
      cost: 4.6965
  strategic:
    - kind: planner
      seconds: 63
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 58
          output: 219
          cache_read: 3617453
          cache_write: 90326
          cost: 0.2539
        - model: claude-opus-5-5
          input: 94
          output: 15206
          cache_read: 5530046
          cache_write: 111843
          cost: 2.431
    - kind: orchestrator
      seconds: 159
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 46
          output: 431
          cache_read: 1882687
          cache_write: 183330
          cost: 0.6912
        - model: claude-sonnet-5-5
          input: 10
          output: 820
          cache_read: 125260
          cache_write: 42191
          cost: 0.1405
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2m
    by: flai
    at: 2026-12-09T00:06:16Z
  value: 5
  by: planner-S-0906
  at: 2026-12-09T00:33:06Z
forecast:
  duration: 45m
  delivery: 2026-12-09T02:17:00Z
  basis: "Its own forecast of 45m; 1st in the pull order with an in-progress limit of 3, behind S-0900 and S-0918."
  by: flai
  at: 2026-12-09T01:22:36Z
finalized:
  by: orchestrator
  at: 2026-12-09T00:38:28Z
---
# S-0906 A refusal and a command's help name the baseline's states where a project's workflow adds one: has-task says before it goes to review, flai board limit lists ready, in-progress, or review

## Goal

This story remediates [I-0403](../../../design/issues/I-0403-a-refusal-and-a-command-s-help-name-the-baseline-s-states-where-a-project-s.md), "A refusal and a command's help name the baseline's states where a project's workflow adds one: has-task says before it goes to review, flai board limit lists ready, in-progress, or review". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0403 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0403 is closed with `flai issue close I-0403 --reason` saying what fixed it

## Tasks
- T-3800 Move rules name the move's target state: has-task, no-open-question, clean-worktree, and criteria-ticked say the state the refused move goes to
- T-3801 The end-to-end tests check that has-task's refusal of the move into testing names testing
- T-3804 workflow.md no longer lists I-0403 among what does not follow an added state, and I-0403 is closed

## Notes

Cost of delay inputs set by flai from I-0403. time_lost_per_cycle 2m: 5m per occurrence × 1 occurrence ÷ 3.1 cycles of 168h (first reported 2026-11-17T11:35:25Z, 21.5 days before this story).

### Planning

Proposed fix: each move rule names the state the move goes to (`c.to` in `moveCheck`) rather than `review`. That covers `has-task`, `no-open-question`, `clean-worktree`, and the warning of `criteria-ticked` in `flai/internal/workitem/rules.go`. `flai board limit`'s help already names any state whose limit is true, since S-0844 (`flai/cmd/board.go`), so the second half of I-0403 needs no change. `design/system/workflow.md` says so in its E-0034 paragraph too.

Touches, none declared before:

- `flai/internal/workitem/rules.go`: layout, the has-task rule the issue's instance names.
- `flai/internal/workitem/rules_test.go`: co-change (36% of rules.go's commits), and the test that reproduces I-0403.
- `flai/cmd/workflow_e2e_test.go` and `flaiover/src/lib/server/workflow.test.ts`: design. `design/system/workflow.md` names them as the end-to-end tests over the added state `testing`, where the issue was seen.
- `design/system/workflow.md`: co-change (18%), and design: its E-0034 paragraph lists I-0403 among what does not follow yet.
- `design/issues/I-0403-...md` and `design/issues/summary.md`: the second criterion, written by `flai issue close`.

Tagged `flai`: the release delivers to flai alone. The flaiover file is a test against the built flai.

Forecast: flai forecast gave 25m (164 s per unit of size over 77 medium-band remediation stories, size 9). It is raised to 45m because the close-out runs the integration and smoke tiers for a story that touches `flai/`. Those took 11 to 22 minutes on S-0889 and S-0893. Delivery moves 20m later with it, to 2026-12-09T02:19:00Z.

Cost of delay: flai cod's 5.00 USD a week, from the operator's input of 2m lost per 168h cycle at 150 USD an hour. It stands: one occurrence, and wording only.

No `after`: the story reads no other open story's output.

### Accepted by the orchestrator

- Verified: 91e1422924ccbd79ccc0cb1602afcb5196dc0cf8
- At: 2026-12-09T02:09:18Z

Verdict: pass at 91e1422924ccbd79ccc0cb1602afcb5196dc0cf8
- 1: flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/mcpserver/server.go, flai/cmd/workflow_e2e_test.go, flaiover/src/lib/server/workflow.test.ts, design/system/workflow.md
- 2: design/issues/I-0403-a-refusal-and-a-command-s-help-name-the-baseline-s-states-where-a-project-s.md, design/issues/summary.md
