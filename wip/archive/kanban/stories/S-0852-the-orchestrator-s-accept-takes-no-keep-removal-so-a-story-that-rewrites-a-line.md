---
id: S-0852
type: story
nature: improvement
title: The orchestrator's accept takes no --keep-removal, so a story that rewrites a line main added waits in review for the operator even after the story's agent and the orchestrator agree the removal is right
status: done
owner: alex
created: 2026-11-27T22:55:19Z
updated: 2026-11-29T07:22:08Z
transitions:
  - to: ready
    at: 2026-11-28T00:02:04Z
    by: claude-concierge
  - to: in-progress
    at: 2026-11-28T01:17:12Z
    by: agent-S-0852
  - to: review
    at: 2026-11-28T03:20:19Z
    by: agent-S-0852
  - to: in-progress
    at: 2026-11-29T07:06:12Z
    by: flai
  - to: review
    at: 2026-11-29T07:20:35Z
    by: agent-S-0852
  - to: done
    at: 2026-11-29T07:22:08Z
    by: orchestrator
tags: [flai, template]
topics: [orchestration, review, git]
touches: [design/adrs, design/adrs/README.md, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/manifest_test.go, flai/cmd/accept.go, flai/cmd/accept_undone_test.go, flai/internal/mcpserver/accept.go, flai/internal/mcpserver/accept_test.go, flai/internal/guard/guard_rules.go, flai/internal/mcpserver/queue.go, flai/internal/mcpserver/queue_test.go, flai/cmd/queue.go, flai/cmd/queue_test.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, docs/operators/index.md, template/CHANGELOG.md, design/issues/I-0415-the-orchestrator-s-accept-takes-no-keep-removal-so-a-story-that-rewrites-a-line.md, design/issues/summary.md, flai/cmd/accept_keep_orchestrator_test.go, flai/internal/preview/orchestrator.go, flai/internal/hostapi/accept_keep_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_outcome.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/preview/keep.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, design/conventions/git.md, template/root/design/conventions/git.md, design/issues/I-0425-the-acceptance-s-rebase-cannot-settle-the-orchestrator-s-role-file-and-the.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 8260
  priced_by: harness
  turns:
    - day: 2026-11-28
      ceremony: 7
      work: 63
    - day: 2026-11-29
      ceremony: 2
      work: 23
  models:
    - model: claude-haiku-5-5
      input: 56
      output: 29225
      cache_read: 2525759
      cache_write: 143055
      cost: 0.1967
    - model: claude-opus-5-5
      input: 652
      output: 209370
      cache_read: 53704340
      cache_write: 1904489
      cost: 27.0272
  strategic:
    - kind: planner
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 17
          output: 4073
          cache_read: 924285
          cache_write: 26770
          cost: 0.4594
    - kind: orchestrator
      seconds: 183
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 61
          output: 427
          cache_read: 2277234
          cache_write: 325982
          cost: 0.8356
        - model: claude-sonnet-5-5
          input: 8
          output: 74
          cache_read: 28480
          cache_write: 62906
          cost: 0.0752
    - kind: analyzer
      seconds: 85
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 55
          output: 5532
          cache_read: 391176
          cache_write: 29513
          cost: 0.9652
        - model: claude-opus-5-5
          input: 29
          output: 4664
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
cost_of_delay:
  inputs:
    time_lost_per_cycle: 148h
    by: flai
    at: 2026-11-27T22:55:19Z
  value: 22200
  by: planner-S-0852
  at: 2026-11-27T23:57:00Z
forecast:
  duration: 1h13m
  delivery: 2026-11-28T03:07:00Z
  basis: "Its own forecast of 1h13m; 2nd in the pull order with an in-progress limit of 3, behind S-0835, S-0837, S-0844 and S-0814."
  by: flai
  at: 2026-11-28T00:26:08Z
finalized:
  by: alex
  at: 2026-11-28T00:01:52Z
---
# S-0852 The orchestrator's accept takes no --keep-removal, so a story that rewrites a line main added waits in review for the operator even after the story's agent and the orchestrator agree the removal is right

## Goal

This story remediates [I-0415](../../../design/issues/I-0415-the-orchestrator-s-accept-takes-no-keep-removal-so-a-story-that-rewrites-a-line.md), "The orchestrator's accept takes no --keep-removal, so a story that rewrites a line main added waits in review for the operator even after the story's agent and the orchestrator agree the removal is right", which the analysis in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0415 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0415 is closed with `flai issue close I-0415 --reason` saying what fixed it

## Tasks
- T-3618 Propose in an ADR refining ADR-0155 how the orchestrator keeps a recorded removal of main's lines, behind a permission off by default
- T-3619 The manifest reads orchestration.permissions.keep_removals, off by default and needing accept_reviews, and the settings index lists it
- T-3620 flai accept --by orchestrator keeps a recorded removal with --keep-removal and --reason while keep_removals is on and the narrative's Decisions name the path
- T-3621 The MCP tool accept takes keep_removals, each a path and a reason, and passes them to flai accept --by orchestrator on the host
- T-3622 queue_add records the orchestrator's keep_removals with the entry, the queue leaves a kept path out of undone_main, and its landing passes the keeps
- T-3624 The orchestrator's role file and the strategic-agents convention say when it keeps a removal and how it logs it
- T-3626 The design, the user and operator guides, and the template changelog describe the orchestrator's keep of a removal
- T-3629 Close I-0415 as fixed by the orchestrator's keep of a removal the story's narrative records as a rewrite

## Notes

The analyzer found I-0415: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0415. time_lost_per_cycle 148h carried over from I-0415's Impact section. Its Impact time_lost_per_cycle was taken rather than the 148h20m derived from its cost and count.

Strategic usage carried over from I-0415: analyzer 1m25s, 1.4522 USD.

### Planning

The proposal the goal asks for is the planner's recommendation, written into T-3618: a new permission, `orchestration.permissions.keep_removals`, off by default and needing `accept_reviews`. With it on, the orchestrator keeps a recorded removal through `flai accept --by orchestrator --keep-removal`, the MCP tool `accept`, and `queue_add`. It may keep only a path the story's narrative names under `## Decisions`, with a reason. The story's agent confirms or changes the proposal in that ADR, and the plan's thread asks the operator first.

Touches. The story declared none, and `flai touches suggest` needs a path to start from, so it ran from `flai/cmd/accept.go`, `flai/internal/mcpserver/accept.go`, `flai/internal/mergequeue/eligible.go`, and `flai/internal/manifest/manifest_roles.go`.

- Design: ADR-0155's refusal of a keep with `--by orchestrator` in `flai/cmd/accept.go`. ADR-0278's tool `accept` in `flai/internal/mcpserver/accept.go`. The queue's `undone_main` in `flai/internal/mergequeue/eligible.go`, its entry in `state.go`, and its enqueue in `flai/internal/mcpserver/queue.go` and `flai/cmd/queue.go`. The permission in `flai/internal/manifest/manifest_roles.go` and `settings.go`. The orchestrator's accept rule in `flai/internal/guard/guard_rules.go`.
- Co-change: `flai/internal/preview/accept.go` (25%), `docs/users/flai-reference.md` (21%), `design/system/flai-cli.md` (18%), `docs/users/flai.md` (18%), `docs/operators/settings.md` (9%), `docs/operators/index.md` (8%), `design/issues/summary.md` (8%), `design/system/workflow.md` (7%), `flai/internal/mergequeue/eligible_test.go` and `flai/cmd/accept_queue_test.go`.
- Layout: the tests beside each changed file. The orchestrator's role file and its template and baseline copies. `design/conventions/strategic-agents.md` and its template copy. `design/system/strategic-agents.md`, `design/system/project-manifest.md`, `template/CHANGELOG.md`, `design/adrs/README.md`, and I-0415's file.
- Left out of the co-change list: `flai/cmd/branch.go`, `flai/internal/preview/orchestrator.go`, `flai/internal/hostapi/writes_test.go`, and the flaiover files. The dashboard's `accept.run` stays the operator's, and the keep reaches flai only through `flai accept` and the queue.
- `design/adrs` is kept as a folder touch: the story writes a new ADR refining ADR-0155, ADR-0093, and ADR-0278, whose number is taken when it is written. T-3618 names 0322 as a guess.

Forecast: 1h13m, delivery 2026-11-28T06:55:00Z, as `flai forecast` gives it. Its basis is 187 done improvement stories in the large band at size 40. Eight tasks over three code paths fit that size, and no measure argues for another figure. It leaves out any wait for the operator's answer on the plan's thread, which is not agent time.

Cost of delay: 22200 USD a week, as `flai cod` works it out from the operator's input of 148h lost per 168h cycle at 150 USD an hour. Kept as given. The 148h is S-0811's one wait in review, so it is the cost of one instance per cycle. The input is the operator's to change.
- 2026-11-29T07:06:12Z: moved to in-progress: rebase and resolve job S-0852-20261129T070610Z: the rebase of story/S-0852 onto main stopped on conflicts in design/conventions/strategic-agents.md, design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, template/root/design/conventions/strategic-agents.md, template/root/design/workflows/roles/orchestrator.md, which flai aborted, so the branch is as it was; its agent settles it in the worktree and syncs it with flai stream sync S-0852

### Accepted by the orchestrator

- Verified: f702f86ff909bc4030e2f5ce28f7f56aa4ac99ef
- At: 2026-11-29T07:22:08Z

Verdict: meets both criteria; close-out passed every step at f702f86ff909bc4030e2f5ce28f7f56aa4ac99ef
- 1: flai/cmd/accept.go, flai/cmd/queue.go, flai/cmd/accept_keep_orchestrator_test.go, flai/cmd/queue_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/mcpserver/accept.go, flai/internal/mcpserver/queue.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_outcome.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/land.go, flai/internal/preview/keep.go, flai/internal/serve/mergequeue.go, design/adrs/0322-with-keep-removals-on-the-orchestrator-keeps-a-recorded-removal-of-main-s-lines.md, design/workflows/roles/orchestrator.md, design/conventions/strategic-agents.md, docs/users/flai.md, docs/operators/settings.md
- 2: design/issues/I-0415-the-orchestrator-s-accept-takes-no-keep-removal-so-a-story-that-rewrites-a-line.md, design/issues/summary.md
