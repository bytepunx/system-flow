---
id: S-0962
type: story
nature: improvement
title: "A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then"
status: done
owner: alex
created: 2026-12-14T20:13:59Z
updated: 2026-12-14T22:22:28Z
transitions:
  - to: ready
    at: 2026-12-14T20:41:58Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-14T21:27:33Z
    by: agent-S-0962
  - to: review
    at: 2026-12-14T22:20:52Z
    by: agent-S-0962
  - to: done
    at: 2026-12-14T22:22:28Z
    by: orchestrator
tags: [flai, template]
topics: [planning, orchestration]
touches: [flai/internal/planning/cod.go, flai/internal/planning/cod_test.go, flai/cmd/cod_test.go, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, flai/internal/roles/start_test.go, flai/internal/harness/harness_test.go, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/system/strategic-agents.md, docs/users/flai.md, template/CHANGELOG.md, design/issues/I-0475-a-planner-s-cost-of-delay-question-on-a-story-already-in-progress-holds-the.md, design/issues/summary.md, docs/users/flai-reference.md, flai/cmd/cod.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3209
  priced_by: harness
  turns:
    - day: 2026-12-14
      ceremony: 3
      work: 68
  subagents:
    - type: general-purpose
      runs: 3
      calls: 58
      cost: 1.4436
      last: 2026-12-14T21:41:34Z
  models:
    - model: claude-opus-5-5
      input: 288
      output: 62430
      cache_read: 22603859
      cache_write: 660786
      cost: 10.004
  strategic:
    - kind: planner
      seconds: 155
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 33
          output: 15867
          cache_read: 2517680
          cache_write: 116801
          cost: 1.7554
    - kind: orchestrator
      seconds: 143
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 340
          cache_read: 1341158
          cache_write: 182391
          cost: 0.5393
        - model: claude-sonnet-5-5
          input: 10
          output: 886
          cache_read: 44500
          cache_write: 56197
          cost: 0.0857
    - kind: analyzer
      seconds: 97
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 6
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
cost_of_delay:
  inputs:
    time_lost_per_cycle: 11h44m
    by: flai
    at: 2026-12-14T20:13:59Z
  value: 410.67
  by: planner-S-0962
  at: 2026-12-14T20:37:40Z
forecast:
  duration: 1h30m
  delivery: 2026-12-15T00:04:00Z
  basis: "Its own forecast of 1h30m; 1st in the pull order with an in-progress limit of 2, behind S-0960 and S-0963."
  by: flai
  at: 2026-12-14T20:42:02Z
finalized:
  by: alex
  at: 2026-12-14T20:40:37Z
---
# S-0962 A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then

## Goal

This story remediates [I-0475](../../../design/issues/I-0475-a-planner-s-cost-of-delay-question-on-a-story-already-in-progress-holds-the.md), "A planner's cost of delay question on a story already in progress holds the finished story's acceptance: S-0940 waited 42,269 s in review for a figure that ordered nothing by then", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0475 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0475 is closed with `flai issue close I-0475 --reason` saying what fixed it

## Tasks
- T-4090 flai cod tells a story that has left ready that it needs no cost of delay input
- T-4091 The planner asks no cost of delay input on a story that has left ready, and the orchestrator resolves such a question
- T-4092 The conventions, the design, the users' guide, and the template changelog say a started story takes no cost of delay question
- T-4093 Close I-0475 naming what fixed it

## Notes

The analyzer found I-0475: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0475. time_lost_per_cycle 11h44m carried over from I-0475's Impact section. Its Impact time_lost_per_cycle was taken rather than the 11h44m derived from its cost and count.

Strategic usage carried over from I-0475: analyzer 1m37s, 0.9252 USD.

### Planning

Proposed fix, for the story's agent to confirm or change when it pulls the story (the goal asks for one before building):

1. `flai cod` on a story with no inputs that has left ready (in progress or in review) no longer names the operator's `flai edit` input flags, which is what leads a planner to ask. It says that a cost of delay orders only the stories that wait, so the story needs no input now.
2. The planner's role file tells it to ask for a cost of delay input only while the story is in the backlog or ready, reading its status with `item_get` first. On a story that has left ready it writes no value and says so here instead.
3. The orchestrator's role file, under `plan_backlog_stories`, settles a story planner's cost of delay question on a story that has left ready by replying that the figure orders nothing now and resolving the thread, setting nothing. This covers a question asked while the story was still in the backlog, and S-0940's case, where the orchestrator escalated it.
4. The conventions, the design, and the users' guide say the same.

Touches, all files; no folder touch:

| Touch | From |
|-------|------|
| `flai/internal/planning/cod.go`, `flai/internal/planning/cod_test.go`, `flai/cmd/cod_test.go` | Layout: `planning.CostOfDelayIn`'s refusals, and their tests |
| `design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, `flai/internal/roles/baseline/planner.md` | Design: the planner's start prompt and body, three copies kept in step (`TestBaselineIsTheTemplatesRoles`) |
| `design/workflows/roles/orchestrator.md`, `template/root/design/workflows/roles/orchestrator.md`, `flai/internal/roles/baseline/orchestrator.md` | Design: the orchestrator's rule for a story planner's threads, three copies |
| `flai/internal/roles/baseline_test.go`, `flai/internal/roles/start_test.go`, `flai/internal/harness/harness_test.go` | Layout: tests that assert the role files' text |
| `design/conventions/strategic-agents.md`, `template/root/design/conventions/strategic-agents.md` | Design: As the planner and As the orchestrator |
| `design/system/strategic-agents.md` | Design: Cost of delay (the refusals) and A story planner's threads (S-0328) |
| `docs/users/flai.md` | Design: the `flai cod` paragraph |
| `template/CHANGELOG.md` | Co-change: the template's role files and convention change |
| `design/issues/I-0475-…md`, `design/issues/summary.md` | Declared by the second criterion: `flai issue close` |

`flai touches suggest` also lists `design/system/flai-cli.md`, `template/template.yaml`, and other hub files by co-change. They are left out: `flai-cli.md` links the refusals to `strategic-agents.md` rather than listing them, and `template.yaml` changes at publish. An ADR, if the story's agent writes one, is added by `flai task done`'s widening.

No `after`: the story reads nothing another open story writes.

Forecast: `flai forecast` gave 37m, 117 s per unit of size over 228 large improvement stories, times size 19. Raised to 1h30m: the change is one rule kept in step across three copies each of two role files and two conventions, a Go refusal with its tests, and a close-out whose integration tier ran about 14m on S-0940.

Cost of delay: `flai cod` gives 1760.00 USD a week, 11h44m lost per 168h cycle at 150 USD an hour. Lowered to 410.67 USD a week: I-0475 has count 1 over the analysis window of 30 days (2026-11-14 to 2026-12-14), not one per weekly cycle. 11h44m × 7/30 is 2.74h a week, at 150 USD an hour 410.67 USD. The inputs are left as they are.

### Accepted by the orchestrator

- Verified: ccf6fe6436da6cc70f607d2bb200a86e8f1f1cf2
- At: 2026-12-14T22:22:28Z

Verdict: pass, both criteria met at ccf6fe6436da6cc70f607d2bb200a86e8f1f1cf2; close-out passed every step there
- 1: flai/internal/planning/cod.go, flai/internal/planning/cod_test.go, flai/cmd/cod.go, flai/cmd/cod_test.go, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, flai/internal/roles/start_test.go, flai/internal/harness/harness_test.go, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/system/strategic-agents.md, docs/users/flai.md, docs/users/flai-reference.md, template/CHANGELOG.md
- 2: design/issues/I-0475-a-planner-s-cost-of-delay-question-on-a-story-already-in-progress-holds-the.md, design/issues/summary.md
