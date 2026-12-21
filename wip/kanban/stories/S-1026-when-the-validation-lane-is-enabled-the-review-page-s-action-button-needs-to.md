---
id: S-1026
type: story
nature: remediation
title: When the validation lane is enabled the review page's action button needs to change
status: in-progress
owner: alex
created: 2026-12-21T07:54:22Z
updated: 2026-12-21T08:06:08Z
transitions:
  - to: ready
    at: 2026-12-21T07:54:23Z
    by: alex
  - to: in-progress
    at: 2026-12-21T08:04:58Z
    by: agent-S-1026
tags: [dashboard]
topics: [workflow]
touches: [flaiover/src, flai/cmd, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/cmd/accept.go, flai/cmd/accept_lane_test.go, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/issues.ts, design/workflows/board.md, template/root/design/workflows/board.md, wip/kanban/board.md, template/root/wip/kanban/board.md.tmpl, template/CHANGELOG.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/runbooks/change-the-board.md]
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
    - kind: orchestrator
      seconds: 68
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 14
          output: 71
          cache_read: 545173
          cache_write: 92381
          cost: 0.2363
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
- [ ] Change the `Validating` lane to `validate`
- [ ] Change the accept button on the review page so that it does not block on full test suite completion when the validate step comes after review

## Tasks
- T-4353 With the validating lane on, accept.preview and the operator's flai accept --dry-run preview a story's approval in review instead of refusing it
- T-4354 With the validating lane on, the review page's button approves a story in review once the approval preview has no blockers, and says Approve
- T-4355 The lane's column reads validate: rename the state to validate with validating as its alias, or set only its title, as TH-1563 settles

## Notes

### Planning

Cause, from code reading by the explorer, not reproduced: the suites do not hold the button. The host's `accept.preview` (`flai/internal/hostapi/reads.go`) calls `preview.AcceptWith` without `Approval`. `AcceptWith` therefore refuses a story in `review` while the lane is on ("a story is accepted from validating"). The page gets no preview, and `acceptHolds` keeps Accept disabled. The orchestrator can approve because its preview passes `Approval` (`flai/cmd/accept.go`). The operator's `flai accept --dry-run` has the same gap. Confirm it on a story in review with `flai accept <id> --dry-run --json`.

Touches:

- Declared by the operator: the folders `flaiover/src` and `flai/cmd`. They are kept as declared. Every file the tasks change under them is also named.
- Code layout and the explorer's reading:
  - T-4353: `flai/internal/preview/accept.go` and its test, `flai/internal/hostapi/reads.go` and its test, `flai/cmd/accept.go`, and `flai/cmd/accept_lane_test.go`.
  - T-4354: `flaiover/src/lib/components/Review.svelte` and its test, `flaiover/src/lib/review.ts` and its test, and `flaiover/src/lib/issues.ts` (the button label).
  - T-4355: the two board files, `wip/kanban/board.md`, and `template/root/wip/kanban/board.md.tmpl`.
- Design and docs naming the state or the review page: `design/system/workflow.md`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `docs/users/flai.md`, `docs/users/flai-reference.md`, `docs/operators/runbooks/change-the-board.md`, and `template/CHANGELOG.md`.
- Co-change (`flai touches suggest`): its top files, `docs/users/flai-reference.md`, `docs/users/flai.md`, `design/system/flaiover-dashboard.md`, and `docs/users/flaiover.md`, are kept. Its other suggestions are left out because no task changes them, such as `flai/internal/hostapi/writes.go`, `flai/internal/mcpserver/server.go`, and `docs/operators/settings.md`.

Topic `workflow` was added because T-4355 changes the workflow file.

Figures:

- Cost of delay: 37.50 USD a week, from `flai cod` on the operator's input of 15m lost per cycle, unchanged. It was written while the story was in ready. The story is now in progress, so the value orders nothing.
- Forecast: see the forecast block. `flai forecast` gave 13m from size 4 (2 criteria, 2 folder touches). That undercounts the work: three tasks, a Go change across three packages with tests, a dashboard change with tests, and a workflow rename across about ten documents. The forecast is raised as its basis states.

No `after`: the story reads no other open story's output.

The workflow file changes, so neither the merge queue nor the lane lands this story (ADR-0301 §7). The operator lands it by hand.
