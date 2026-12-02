---
id: S-0866
type: story
nature: remediation
title: The review page's Keep on an undone path changes nothing the operator can see while another blocker holds Accept, and Rebase and resolve is offered for blockers no rebase clears
status: done
owner: alex
created: 2026-12-02T19:26:12Z
updated: 2026-12-02T20:36:54Z
transitions:
  - to: ready
    at: 2026-12-02T19:34:47Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-02T19:34:52Z
    by: agent-S-0866
  - to: review
    at: 2026-12-02T20:35:40Z
    by: agent-S-0866
  - to: done
    at: 2026-12-02T20:36:54Z
    by: orchestrator
tags: [flaiover, flai, review]
topics: [review, dashboard]
touches: [flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/cmd/accept_resolve.go, docs/users/flai.md, design/system/flai-cli.md, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0438-the-review-page-s-keep-on-an-undone-path-changes-nothing-the-operator-can-see.md, design/issues/summary.md, design/issues/I-0439-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md, flai/cmd/kluster_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3659
  priced_by: harness
  turns:
    - day: 2026-12-02
      ceremony: 3
      work: 103
  models:
    - model: claude-opus-5-5
      input: 526
      output: 134577
      cache_read: 42636169
      cache_write: 877319
      cost: 16.5218
  strategic:
    - kind: orchestrator
      seconds: 151
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 59
          output: 478
          cache_read: 2045572
          cache_write: 298139
          cost: 0.7632
        - model: claude-sonnet-5-5
          input: 4
          output: 48
          cache_read: 14105
          cache_write: 30817
          cost: 0.0372
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-02T19:26:12Z
  value: 37.5
  by: planner-S-0866
  at: 2026-12-02T19:33:06Z
forecast:
  duration: 2h
  delivery: 2026-12-02T21:35:00Z
  basis: "Four tasks over flai and flaiover; the review page stories S-0788, S-0822, S-0824, and S-0804 took 55m to 2h17m of agent time on one sub-project each, against flai's 29m from size alone."
  by: planner-S-0866
  at: 2026-12-02T19:33:06Z
finalized:
  by: orchestrator
  at: 2026-12-02T19:34:29Z
---
# S-0866 The review page's Keep on an undone path changes nothing the operator can see while another blocker holds Accept, and Rebase and resolve is offered for blockers no rebase clears

## Goal

This story remediates [I-0438](../../../design/issues/I-0438-the-review-page-s-keep-on-an-undone-path-changes-nothing-the-operator-can-see.md), "The review page's Keep on an undone path changes nothing the operator can see while another blocker holds Accept, and Rebase and resolve is offered for blockers no rebase clears". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0438 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0438 is closed with `flai issue close I-0438 --reason` saying what fixed it

## Tasks
- T-3692 flai's acceptance preview says whether a rebase and resolve can clear what holds the story
- T-3693 A kept removal on the review page says it is sent with Accept, names what still holds Accept, and survives a reload
- T-3694 The review page offers Rebase and resolve only for what a rebase clears, shows the entry job running in its place, and says what a story waiting on kluster waits for
- T-3695 Describe the review page's kept removal and Rebase and resolve offer in the design and the user guide, and close I-0438
- T-3696 TestKlusterEnvQuotesForTheShell runs zsh without the host's startup files

## Notes

Cost of delay inputs set by flai from I-0438. time_lost_per_cycle 15m carried over from I-0438's Impact section. Its Impact time_lost_per_cycle was taken rather than the 15m derived from its cost and count.

### Planning

The plan follows the "Recommended" paragraph in I-0438's instance, which is the solution the goal asks for. Its causes are in these files:

- The page holds a keep only in memory: `kept` in `flaiover/src/lib/components/Review.svelte`.
- The page offers Rebase and resolve whenever `blockers.length` is non-zero: `resolveAt`.
- flai's acceptance preview, `flai/internal/preview/accept.go`, does not say which blockers a rebase and resolve clears. Only the orchestrator's `resolveVerify.holds` in `flai/cmd/accept_resolve.go` knows (ADR-0331 §2).

Touches, each a file; no folder touch:

| Touch | Source |
|-------|--------|
| `flaiover/src/lib/components/Review.svelte`, `flaiover/src/lib/components/Review.svelte.test.ts` | design: the issue names `Review.svelte`, `kept`, `canAccept`, and `resolveAt`; the test file is its co-change in every review page story |
| `flaiover/src/lib/review.ts`, `flaiover/src/lib/review.test.ts` | co-change: S-0804, S-0822, and S-0824 changed them with `Review.svelte`; the job view and the keep's storage helper go there |
| `flai/internal/preview/accept.go`, `flai/internal/preview/accept_test.go`, `flai/cmd/accept_resolve.go`, `flai/cmd/accept_resolve_test.go` | layout: the preview's blockers and the orchestrator's resolve hold, found by the explorer |
| `flai/cmd/accept.go` | co-change: 5% with the declared paths; the dry run is assembled there |
| `docs/users/flai.md`, `design/system/flai-cli.md` | co-change: `flai-cli.md` changed with the declared paths in 57% of commits; both document `flai accept --dry-run --json` |
| `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | design: the `/review/:id` row and § Reviewing a story describe Keep and Rebase and resolve |
| `design/issues/I-0438-...md`, `design/issues/summary.md` | declared by criterion 2; `flai issue close` rewrites both |

Left out despite co-change: `docs/operators/index.md`, `docs/users/flai-reference.md`, and `design/system/workflow.md`. The story adds no flag, setting, or workflow rule.

The story has no `after`: it reads nothing another open story writes.

Forecast: 2h, adjusted from flai's 29m. flai's figure is 122 s per unit of size times 14, from 2 criteria and 12 touches. This story changes two sub-projects. Four review page stories that each changed flaiover alone took 55m to 2h17m of agent time: S-0788 55m, S-0822 56m, S-0824 1h05m, and S-0804 2h17m. Delivery assumes a start once the operator finalizes it, with room in progress.

Cost of delay: 37.50 USD a week, as flai worked it out from the operator's input. The input is 15m lost per cycle, at 150 USD an hour, one cycle a week. No reason to adjust it.

### Accepted by the orchestrator

- Verified: 164d076280ada3b54acbfb1e52938326d302d713
- At: 2026-12-02T20:36:54Z

Verdict: pass, verified at 164d076280ada3b54acbfb1e52938326d302d713; the close-out passed every step at that commit.
- 1: flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/cmd/accept_resolve.go, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts
- 2: design/issues/I-0438-the-review-page-s-keep-on-an-undone-path-changes-nothing-the-operator-can-see.md, design/issues/summary.md
