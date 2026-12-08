---
id: S-0893
type: story
nature: improvement
title: flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed
status: done
owner: alex
created: 2026-12-08T08:46:52Z
updated: 2026-12-08T11:54:25Z
transitions:
  - to: ready
    at: 2026-12-08T09:28:14Z
    by: alex
  - to: in-progress
    at: 2026-12-08T11:06:22Z
    by: agent-S-0893
  - to: review
    at: 2026-12-08T11:53:11Z
    by: agent-S-0893
  - to: done
    at: 2026-12-08T11:54:25Z
    by: orchestrator
tags: [flai, template]
topics: [orchestration, cli]
touches: [design/adrs/0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md, design/adrs/README.md, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/serve/confirm.go, flai/internal/serve/confirm_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, flai/internal/harness/harness_test.go, template/CHANGELOG.md, design/issues/I-0441-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md, design/issues/summary.md, flai/internal/mcpserver/folder.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2819
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 1
      work: 54
  models:
    - model: claude-opus-5-5
      input: 294
      output: 69872
      cache_read: 18475118
      cache_write: 786760
      cost: 9.9832
  strategic:
    - kind: planner
      seconds: 266
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 162
          output: 581
          cache_read: 6897200
          cache_write: 367427
          cost: 0.498
        - model: claude-opus-5-5
          input: 236
          output: 30949
          cache_read: 13103946
          cache_write: 523790
          cost: 4.9395
    - kind: orchestrator
      seconds: 100
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 36
          output: 295
          cache_read: 1280501
          cache_write: 142242
          cost: 0.4742
        - model: claude-sonnet-5-5
          input: 6
          output: 868
          cache_read: 44980
          cache_write: 36956
          cost: 0.069
    - kind: analyzer
      seconds: 232
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 30
          output: 19347
          cache_read: 2905733
          cache_write: 104787
          cost: 3.0319
        - model: claude-haiku-5-5
          input: 69
          output: 29545
          cache_read: 3853476
          cache_write: 112758
          cost: 0.2382
cost_of_delay:
  inputs:
    time_lost_per_cycle: 48h
    by: flai
    at: 2026-12-08T08:46:52Z
  value: 1800
  by: planner-S-0893
  at: 2026-12-08T08:58:37Z
forecast:
  duration: 2h
  delivery: 2026-12-08T13:47:00Z
  basis: "Its own forecast of 2h; 2nd in the pull order with an in-progress limit of 3, behind S-0889, S-0890, S-0892 and S-0894."
  by: flai
  at: 2026-12-08T10:23:32Z
finalized:
  by: alex
  at: 2026-12-08T09:28:09Z
---
# S-0893 flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed

## Goal

This story remediates [I-0441](../../../design/issues/I-0441-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md), "flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed", which the analyses in [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) and [2026-12-07-all.md](../../../design/analysis/2026-12-07-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0441 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0441 is closed with `flai issue close I-0441 --reason` saying what fixed it

## Tasks
- T-3761 Record in an ADR refining ADR-0206 that flai serve confirms no recommendation whose act only the operator performs, and the design that follows
- T-3762 flai serve confirms no recommendation on a thread its opener marked for the operator alone, with a test that reproduces TH-1349
- T-3763 The orchestrator marks for the operator alone a recommendation whose act only the operator performs, in its role file, its convention, and the template
- T-3764 thread_open and flai thread new take operator_only, which marks a question whose answer only the operator can carry out
- T-3765 A story's agent opens a question whose answer only the operator can carry out with operator_only, in work-management.md and the template
- T-3766 Close I-0441 with the reason naming the opener's mark and the widened orchestrator rule

## Notes

The analyzer found I-0441: the analyses the goal links give its evidence.

Cost of delay inputs set by flai from I-0441. time_lost_per_cycle 48h carried over from I-0441's Impact section. Its Impact time_lost_per_cycle was taken rather than the 96h derived from its cost and count.

Strategic usage carried over from I-0441: analyzer 3m52s, 3.2701 USD.

### Planning

The proposed fix, from TH-1349, has two parts. T-3761 records them in an ADR refining ADR-0206.

1. **The opener's mark.** A story's agent or a planner can open a thread marked for the operator alone, and flai serve never confirms a recommendation on it. flai enforces this part (T-3762, T-3764, T-3765).
2. **The orchestrator's mark, widened.** The orchestrator's `operator_only` covers a recommendation whose act only the operator carries out, beside money and host changes (T-3763).

Touches, all files, no folder:

- Declared: none; the story declared no touches.
- Co-change, from `flai touches suggest S-0893` seeded with `flai/internal/serve/confirm.go`, `design/workflows/roles/orchestrator.md`, and `design/conventions/strategic-agents.md`: `template/root/design/conventions/strategic-agents.md`, `template/CHANGELOG.md`, `design/system/strategic-agents.md`, `docs/users/flai.md`, `flai/internal/harness/harness_test.go`, `design/system/flai-cli.md`, `template/root/design/workflows/roles/orchestrator.md`, `flai/internal/roles/baseline/orchestrator.md`, `design/conventions/work-management.md`, `template/root/design/conventions/work-management.md`, `docs/operators/settings.md`, `design/system/project-manifest.md`, and `design/adrs/README.md`. Left out: `flai/internal/harness/harness.go`, since the prompt is read from the role file; `template/template.yaml`; `flai/internal/guard/guard.go`; and `docs/users/flaiover.md`.
- Design: the new ADR's file, numbered 0342 as the next free number today, and I-0441's file with `design/issues/summary.md` for criterion 2.
- Layout: `flai/internal/serve/confirm.go` and `confirm_test.go` (`dueConfirmation`); `flai/internal/threads/threads.go` and `threads_test.go` (`NewOptions`, the operator-alone paragraph); `flai/cmd/thread.go` and `thread_test.go` (`flai thread new`); `flai/internal/mcpserver/server.go` and `server_test.go` (`ThreadOpenIn`); and `docs/users/flai-reference.md`, which `make flai-reference` regenerates.

No `after`: the story reads no other story's output.

Forecast: `flai forecast` said 54m, from size 29 at 112 s a unit. I raised it to 2h. The story has six tasks in five serial layers, Go changes with tests in three packages, a regenerated reference, and a close-out that runs the integration and smoke tiers for `flai/` and `template/`. That close-out took S-0886 10 minutes. Delivery moves by the same 66 minutes, to 2026-12-08T12:30:00Z.

Cost of delay: `flai cod` gives 7200 USD a week: 48h lost at 150 USD an hour, one cycle a week. I set the value to 1800 USD a week. The cause occurred once in the 30 days to 2026-12-07: the only `threads.timeout` wait in `waiting.weeks[]`. I-0441's count of 2 is that one instance reported twice. So I took 0.25 cycles a week: 48h × 150 USD × 0.25. The input, `time_lost_per_cycle` 48h, is unchanged.

### Accepted by the orchestrator

- Verified: d6bba46e56fe87f1d59a4e5bd0262f31a6ff645a
- At: 2026-12-08T11:54:25Z

Verdict: meets. Both criteria are met at d6bba46e56fe87f1d59a4e5bd0262f31a6ff645a, and every changed file is under the story's touches.
- 1: flai/internal/serve/confirm.go, flai/internal/serve/confirm_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, design/adrs/0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md
- 2: design/issues/I-0441-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md, design/issues/summary.md
