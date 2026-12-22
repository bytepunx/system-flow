---
id: S-1026
type: story
nature: remediation
title: When the validation lane is enabled the review page's action button needs to change
status: done
owner: alex
created: 2026-12-21T07:54:22Z
updated: 2026-12-21T09:53:21Z
transitions:
  - to: ready
    at: 2026-12-21T07:54:23Z
    by: alex
  - to: in-progress
    at: 2026-12-21T08:04:58Z
    by: agent-S-1026
  - to: review
    at: 2026-12-21T09:17:27Z
    by: agent-S-1026
  - to: validating
    at: 2026-12-21T09:52:41Z
    by: flai
  - to: done
    at: 2026-12-21T09:53:21Z
    by: alex
blocked:
  - from: 2026-12-21T08:36:26Z
    until: 2026-12-21T08:41:50Z
    reason: awaiting the operator on TH-1563
tags: [dashboard]
topics: [workflow]
touches: [flaiover/src, flai/cmd, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/cmd/accept.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/issues.ts, design/workflows/board.md, template/root/design/workflows/board.md, wip/kanban/board.md, template/root/wip/kanban/board.md.tmpl, template/CHANGELOG.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/runbooks/change-the-board.md, flai/internal/workflow/baseline_test.go, flai/internal/workflow/lane_test.go, flai/cmd/lane_template_test.go, flai/cmd/suites_e2e_test.go, design/adrs/0399-the-operator-s-approval-of-a-story-for-the-validating-lane-does-not-wait-for.md, design/adrs/README.md, flai/internal/preview/orchestrator.go, design/issues/I-0515-flai-serve-restarts-a-story-s-agent-that-ended-waiting-on-a-thread-its-planner.md, design/issues/summary.md, design/components/flaiover/src/lib/components/BoardCard.examples.json, flai/internal/serve/suites_e2e_test.go, flai/internal/upgrade/upgrade_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4017
  priced_by: harness
  turns:
    - day: 2026-12-21
      ceremony: 2
      test_runs: 2
      work: 59
  models:
    - model: claude-opus-5-5
      input: 22257
      output: 86744
      cache_read: 12515254
      cache_write: 855117
      cost: 11.1679
  strategic:
    - kind: planner
      seconds: 1304
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 96
          output: 45706
          cache_read: 5744886
          cache_write: 181169
          cost: 0.4285
        - model: claude-opus-5-5
          input: 168
          output: 37478
          cache_read: 8834262
          cache_write: 153457
          cost: 3.7447
    - kind: orchestrator
      seconds: 304
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 82
          output: 552
          cache_read: 3014440
          cache_write: 662168
          cost: 1.3642
        - model: claude-sonnet-5-5
          input: 20
          output: 101
          cache_read: 420204
          cache_write: 62218
          cost: 0.4086
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: alex
    at: 2026-12-21T07:54:22Z
  value: 37.5
  by: planner-S-1026
  at: 2026-12-21T08:01:14Z
forecast:
  duration: 1h30m
  delivery: 2026-12-21T09:35:00Z
  basis: "flai forecast's 1h (median 137 s per unit over 123 large remediation stories, size 26 from 24 touches) raised by 30m: the change spans Go and the dashboard with tests in both, and a workflow rename needs flai check over every item's history."
  by: planner-S-1026
  at: 2026-12-21T08:06:08Z
---
# S-1026 When the validation lane is enabled the review page's action button needs to change

## Goal

The review page still has only an accept button which is always disabled when the validate lane is in place since the full test suite comes after the review lane.

When the validating lane is in place, the review button should  no longer be gated on the test runs completing. I noticed the orchestrator is able to move the story from review to validating.

Finally, change the case and word from `Validating` to `validate`.

## Acceptance criteria
- [x] Change the `Validating` lane to `validate`
- [x] Change the accept button on the review page so that it does not block on full test suite completion when the validate step comes after review

## Tasks
- T-4353 With the validating lane on, accept.preview and the operator's flai accept --dry-run preview a story's approval in review instead of refusing it
- T-4354 With the validating lane on, the review page's button approves a story in review once the approval preview has no blockers, and says Approve
- T-4355 The lane's column reads validate: rename the state to validate with validating as its alias, or set only its title, as TH-1563 settles

## Notes

### Planning

Cause, from code reading, not reproduced. Two gates hold the operator's approval of a story in review while the lane is on:

- The host's `accept.preview` (`flai/internal/hostapi/reads.go`) calls `preview.AcceptWith` without `Approval`, so `AcceptWith` refuses the story ("a story is accepted from validating"). The page then gets no preview, and `acceptHolds` keeps Accept disabled. The operator's `flai accept --dry-run` has the same gap. The orchestrator's preview passes `Approval` (`flai/cmd/accept.go`), which is why the orchestrator can approve.
- The story's agent found the second gate on TH-1564. `mergequeue.Add` refuses the approval while the story's last `flai verify` is missing, running, stale, or lacks a suite. That is the full-suite wait the goal describes. T-4353 keeps the operator's approval in those cases, and the lane passes over the story until its verify passes at its head. The orchestrator's approval stays as strict as it is (ADR-0394 choice 4).

Touches:

- Declared by the operator: the folders `flaiover/src` and `flai/cmd`. They are kept as declared. Every file the tasks change under them is also named.
- Code layout and the code reading:
  - T-4353: `flai/internal/preview/accept.go` and its test, `flai/internal/hostapi/reads.go` and its test, `flai/cmd/accept.go`, and `flai/cmd/accept_lane_test.go`.
  - T-4353 also takes `flai/internal/mergequeue/state.go` (`Add`) and `flai/internal/mergequeue/eligible.go`, with their tests, for the second gate.
  - T-4354: `flaiover/src/lib/components/Review.svelte` and its test, `flaiover/src/lib/review.ts` and its test, and `flaiover/src/lib/issues.ts` (the button label).
  - T-4355: the two board files, `wip/kanban/board.md`, and `template/root/wip/kanban/board.md.tmpl`.
  - T-4355 also takes the tests that read a real board file and expect `validating`, as the orchestrator listed them on TH-1564: `flai/internal/workflow/baseline_test.go`, `flai/internal/workflow/lane_test.go`, `flai/cmd/lane_template_test.go`, and `flai/cmd/suites_e2e_test.go`.
- Design and docs naming the state or the review page: `design/system/workflow.md`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `docs/users/flai.md`, `docs/users/flai-reference.md`, `docs/operators/runbooks/change-the-board.md`, and `template/CHANGELOG.md`.
- Co-change (`flai touches suggest`): its top files, `docs/users/flai-reference.md`, `docs/users/flai.md`, `design/system/flaiover-dashboard.md`, and `docs/users/flaiover.md`, are kept. Its other suggestions are left out because no task changes them, such as `flai/internal/hostapi/writes.go`, `flai/internal/mcpserver/server.go`, and `docs/operators/settings.md`.

Topic `workflow` was added because T-4355 changes the workflow file.

Figures:

- Cost of delay: 37.50 USD a week, from `flai cod` on the operator's input of 15m lost per cycle, unchanged. It was written while the story was in ready. The story is now in progress, so the value orders nothing.
- Forecast: 1h30m. `flai forecast` first gave 13m from size 4 (2 criteria, 2 folder touches), and then 1h from size 26 once the file touches were written. I added 30m because the change spans Go and the dashboard with tests in both, and the workflow rename needs `flai check` over every item's history.

No `after`: the story reads no other open story's output.

The story changes the workflow file, so the operator alone approves it, and the lane lands it on that approval (ADR-0394 choice 4, as the story's agent and the orchestrator noted on TH-1564).
- 2026-12-21T09:52:41Z: moved to validating: approved by alex at 2026-12-21T09:52:08Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
