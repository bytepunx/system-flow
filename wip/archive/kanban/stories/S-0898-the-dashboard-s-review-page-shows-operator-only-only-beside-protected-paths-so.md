---
id: S-0898
type: story
nature: remediation
title: The dashboard's review page shows operator_only only beside protected paths, so it does not show that only the operator accepts a story whose branch changes the workflow file
status: done
owner: alex
created: 2026-12-09T00:06:07Z
updated: 2026-12-09T00:57:08Z
transitions:
  - to: ready
    at: 2026-12-09T00:38:58Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T00:39:26Z
    by: agent-S-0898
  - to: review
    at: 2026-12-09T00:55:47Z
    by: agent-S-0898
  - to: done
    at: 2026-12-09T00:57:08Z
    by: orchestrator
tags: []
topics: [dashboard, review]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0420-the-dashboard-s-review-page-shows-operator-only-only-beside-protected-paths-so.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 987
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 2
      test_runs: 1
      work: 29
  models:
    - model: claude-opus-5-5
      input: 70
      output: 11679
      cache_read: 6865663
      cache_write: 249733
      cost: 3.6049
  strategic:
    - kind: orchestrator
      seconds: 152
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 36
          output: 354
          cache_read: 1429180
          cache_write: 154937
          cost: 0.5296
        - model: claude-sonnet-5-5
          input: 8
          output: 72
          cache_read: 75859
          cache_write: 32391
          cost: 0.0904
cost_of_delay:
  inputs:
    time_lost_per_cycle: 6m
    by: flai
    at: 2026-12-09T00:06:07Z
  value: 15
  by: planner-S-0898
  at: 2026-12-09T00:32:26Z
forecast:
  duration: 30m
  delivery: 2026-12-09T01:38:00Z
  basis: flai forecast's 17m (160 s per unit over 27 small remediation stories, size 6) raised to 30m because a close-out that runs the flaiover tiers took 11m to 22m on 2026-12-08 (S-0893, S-0889), leaving 17m too little for the change, its tests, and two doc paragraphs
  by: planner-S-0898
  at: 2026-12-09T00:32:26Z
finalized:
  by: orchestrator
  at: 2026-12-09T00:38:29Z
---
# S-0898 The dashboard's review page shows operator_only only beside protected paths, so it does not show that only the operator accepts a story whose branch changes the workflow file

## Goal

This story remediates [I-0420](../../../design/issues/I-0420-the-dashboard-s-review-page-shows-operator-only-only-beside-protected-paths-so.md), "The dashboard's review page shows operator_only only beside protected paths, so it does not show that only the operator accepts a story whose branch changes the workflow file". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0420 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0420 is closed with `flai issue close I-0420 --reason` saying what fixed it

## Tasks
- T-3802 The review page shows the operator-only box whenever operator_only is set and lists the workflow file in it
- T-3805 The dashboard design and the user guide say the review page names the workflow file and that only the operator accepts it
- T-3807 Close I-0420 with the reason the review page now shows the operator-only box for the workflow file

## Notes

Cost of delay inputs set by flai from I-0420. time_lost_per_cycle 6m: 10m per occurrence × 1 occurrence ÷ 1.6 cycles of 168h (first reported 2026-11-28T00:24:02Z, 11 days before this story).

### Planning

Proposed fix, from I-0420's one instance (S-0844): flai already sets `operator_only` whenever the branch changes protected paths or the workflow file, and sets `workflow_file` to the workflow file's path (`flai/internal/preview/accept.go`, `operatorOnly`). Only the review page is wrong. `flaiover/src/lib/components/Review.svelte` draws the `accept-protected` box only while `protected` is non-empty, and its `Preview` type has no `workflow_file` and says `operator_only` is "present exactly when protected is". The fix shows the box whenever `operator_only` is set and lists `workflow_file` in it beside the protected files. flai needs no change.

Touches, all files, no folder:

- `flaiover/src/lib/components/Review.svelte`: layout. It holds the `Preview` type and the `accept-protected` box I-0420 names.
- `flaiover/src/lib/components/Review.svelte.test.ts`: layout. It holds the ADR-0106 tests of that box, beside which the workflow-file test goes.
- `design/system/flaiover-dashboard.md`: design. The `/review/:id` row describes the box as shown only when a protected path changes, and the `GET /api/items/:id/acceptance` row lists the preview's fields without `workflow_file`.
- `docs/users/flaiover.md`: design. The review page's "What blocks acceptance" paragraph says the box appears for a path Claude Code protects alone.
- `flai touches suggest` listed co-changes of these files, led by `design/system/flai-cli.md` and `docs/users/flai.md` at 38%. None is kept: they follow other review-page stories that changed flai, and this one changes no flai command or `$lib/review.ts`'s `acceptHolds`, since `operator_only` holds no Accept for the operator.
- `flai issue close` writes I-0420's file and `design/issues/summary.md`. T-3807 names both. They sit in the issues folder flai shares (ADR-0334), so they hold no other story.

Forecast: 30m, raised from `flai forecast`'s 17m, as its basis says. Delivery moves by the same 13m, to 2026-12-09T01:38:00Z.

Cost of delay: 15 USD a week, as `flai cod` worked it out from the 6m time lost per 168h cycle at 150 USD an hour. It stands: I-0420 is one occurrence, and the refusal still holds without the box, so the cost is only the operator's confusion at review.

No `after`: the story reads nothing another open story writes. The workflow-file field it shows came with S-0844, which is done.

### Accepted by the orchestrator

- Verified: 184bb6ba0221600d243c02abb2a4fc729ebff6d6
- At: 2026-12-09T00:57:08Z

Verdict: meets both criteria; no convention breach; verified at head 184bb6b.
- 1: flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md
- 2: design/issues/I-0420-the-dashboard-s-review-page-shows-operator-only-only-beside-protected-paths-so.md, design/issues/summary.md
