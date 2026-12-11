---
id: S-0940
type: story
nature: remediation
title: The orchestrator doesn't plan items in the backlog
status: done
owner: alex
created: 2026-12-11T04:49:49Z
updated: 2026-12-11T17:54:11Z
transitions:
  - to: ready
    at: 2026-12-11T04:49:50Z
    by: alex
  - to: in-progress
    at: 2026-12-11T04:49:55Z
    by: agent-S-0940
  - to: review
    at: 2026-12-11T06:09:42Z
    by: system-flow
  - to: done
    at: 2026-12-11T17:54:11Z
    by: alex
tags: [cli]
touches: [flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/replan.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/cmd/plan.go, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, docs/operators/settings.md, design/adrs/README.md, design/issues/I-0467-testastester-s-mcpoverhttp-case-fails-now-and-then-dialling-127-0-0-1-with-an-i.md, design/issues/summary.md, design/adrs/0366-flai-serve-starts-the-planner-for-each-epic-and-story-that-lies-unplanned-in.md, design/system/project-manifest.md, docs/users/flaiover.md, flai/internal/harness/harness_test.go, flai/internal/manifest/settings.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4794
  priced_by: harness
  turns:
    - day: 2026-12-11
      test_runs: 1
      work: 54
  models:
    - model: claude-opus-5-5
      input: 15069
      output: 71491
      cache_read: 11367452
      cache_write: 601771
      cost: 8.5739
  strategic:
    - kind: planner
      seconds: 168
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 76
          output: 3353
          cache_read: 6347151
          cache_write: 192908
          cost: 1.7765
    - kind: orchestrator
      seconds: 307
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 85
          output: 538
          cache_read: 2703644
          cache_write: 771401
          cost: 1.2017
        - model: claude-sonnet-5-5
          input: 8
          output: 54
          cache_read: 83426
          cache_write: 40359
          cost: 0.1042
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-11T17:53:24Z
forecast:
  duration: 2h
  delivery: 2026-12-11T06:50:00Z
  basis: flai forecast's 47m (134 s per unit of size, size 21) raised to 2h for a new flai serve sweep with three bounds, an ADR, and twelve documents, and a close-out that runs integration and smoke for a flai change
  by: planner-S-0940
  at: 2026-12-11T04:55:46Z
---
# S-0940 The orchestrator doesn't plan items in the backlog

## Goal

The orchestrator isn't planning epics or stories when the permission is enabled.

## Acceptance criteria
- [x] When the orchestrator is allowed to plan epics, it plans them in the backlog consistently and in a timely manner
- [x] When the orchestrator is allowed to plan stories, it plans them in the backlog consistently and in a timely manner

## Tasks
- T-3954 flai serve starts the planner for each unplanned backlog epic and story the orchestrator may plan
- T-3955 Record and document that flai serve plans the backlog under the orchestrator's permissions
- T-3958 A planner the operator or the replanner starts is no longer told it was asked again on a thread named by its trigger

## Notes

### Planning

Root causes, as found on main at 2026-12-11:

- No trigger starts the orchestrator for an unplanned backlog item. Creating an item writes no transition, so no `moved` event fires. `planned` fires only after a planner run. `draft-changed` and `ready-empty` concern other changes, and `orchestration.schedule` is unset. The orchestrator's start prompt tells it to act only on its reasons, so it runs `flai plan --candidates` only when some other reason starts it. At 04:51Z, started for TH-1445, it saw S-0932 to S-0939 unplanned and started the planner for S-0932 alone, one at a time, and ended.
- `orchestratorAsked` in `flai/internal/serve/plan.go` returns the whole trigger as the thread when the trigger is not the orchestrator's. Every planner the operator or the replanner starts is therefore told it was asked again on a thread named `asked` or after the replanner's trigger. T-3958 fixes it.

Touches:

- T-3954's six files (declared by the story's agent): `flai/internal/serve/plancandidates.go` and its test (new), `replan.go`, `plan.go`, `flai/cmd/plan.go`, `flai/cmd/plan_candidates_test.go`.
- T-3955's twelve files (declared by the story's agent): the orchestrator role file in this repository, the template, and flai's baseline; the strategic-agents convention here and in the template; `template/CHANGELOG.md`; `design/system/strategic-agents.md`; `design/system/flai-cli.md`; `docs/users/flai.md`; `docs/users/flai-reference.md`; and `docs/operators/index.md` and `settings.md`.
- `design/adrs/README.md` (co-change, 10% of commits that changed these files): T-3955 writes an ADR, and the index is generated from the ADR files. The new ADR's own file cannot be named before `flai adr new` gives it a number, so no folder touch is kept for it.
- `flai/internal/serve/plan_test.go` (layout): T-3958's test of the start request.

Figures:

- Forecast: `flai forecast` gave 47m (134 s per unit of size over 111 large remediation stories, size 21). It is raised to 2h, delivery 06:50Z from the start at 04:50Z. The work is a new flai serve sweep with three bounds and their tests, an ADR, twelve documents, and a close-out that runs the integration and smoke tiers for a change under `flai/`. S-0931, with three tasks and a smaller change, took an hour from start to review.
- Cost of delay: no value yet. S-0940 has no inputs and no epic, so `flai cod` cannot work one out. TH-1445 asks the operator for `time_lost_per_cycle`, recommending 1h (150 USD a week).

No `after`: S-0940 reads no other open story's output.
