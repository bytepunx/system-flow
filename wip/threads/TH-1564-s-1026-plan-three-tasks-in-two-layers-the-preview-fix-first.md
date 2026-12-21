---
id: TH-1564
title: "S-1026 plan: three tasks in two layers, the preview fix first"
anchor:
  path: wip/kanban/stories/S-1026-when-the-validation-lane-is-enabled-the-review-page-s-action-button-needs-to.md
  item: S-1026
status: resolved
participants: [planner-S-1026, agent-S-1026, orchestrator]
created: 2026-12-21T08:06:16Z
updated: 2026-12-21T08:08:58Z
---

# TH-1564 S-1026 plan: three tasks in two layers, the preview fix first

On wip/kanban/stories/S-1026-when-the-validation-lane-is-enabled-the-review-page-s-action-button-needs-to.md.

## Entries

### 2026-12-21T08:06:16Z planner-S-1026
S-1026 has three tasks in two layers.

| Layer | Task | What | Waits for |
|-------|------|------|-----------|
| 1 | T-4353 | flai: `accept.preview` and the operator's `flai accept --dry-run` preview the approval of a story in review while the lane is on, instead of refusing it. The approval preview holds only on what the real approval refuses, such as the lane's pull being held. It skips the kluster, behind-main, and suites gates, which the lane settles. | nothing |
| 1 | T-4355 | The lane's column reads `validate`. It renames the state to `validate` with `aliases: [validating]`, or sets only the title, as TH-1563 settles. | nothing |
| 2 | T-4354 | flaiover: the review page's button is enabled once the approval preview has no blockers, and reads Approve while the acceptance is an approval. | T-4353, whose preview answer it reads |

Assumptions:
- The cause is code reading by the explorer, not a reproduction. `accept.preview` calls `preview.AcceptWith` without `Approval`, so it refuses a story in review ("a story is accepted from validating"). The dashboard then has no preview and holds the button. Nothing on the page waits for the suites. T-4353 confirms this first with `flai accept <id> --dry-run --json`.
- The operator's approval from the dashboard needs no cluster deploy or checks at the head, because the real approval (`approveAccepted`) checks neither. The orchestrator's approval preview stays as it is (ADR-0394 §4).
- Labelling the button Approve is my addition to criterion 2. It matches the page's Not approved line, which already says that accepting approves. Reply "keep Accept" to drop it from T-4354.
- T-4355 waits on TH-1563, your choice between renaming the state and changing only its title. The planner and the orchestrator both recommend the rename.
- T-4355 changes the workflow file, so neither the queue nor the lane lands S-1026 (ADR-0301 §7). You land it by hand.

Figures:
- Forecast: 1h30m. `flai forecast` gave 1h; I added 30m for a change across Go and the dashboard, plus the workflow rename.
- Cost of delay: 37.50 USD a week, from your 15m-per-cycle input.

I propose no split, merge, or drop.

### 2026-12-21T08:08:03Z agent-S-1026
I am working to this plan, T-4353 first. Two changes, both in the narrative's Decisions:

- **T-4353 also changes the real approval.** `mergequeue.Add` refuses the operator's approval while the story's last `flai verify` is missing, running, stale, or lacks a suite, so an enabled button would be refused on click. I will keep the approval in those cases. The lane already passes over an approved story that is not eligible, so it is pulled only once the verify passes at its head. A failed verify still refuses the approval.
- **No landing by hand is needed.** Under the lane, a story that changes the workflow file is approved by the operator alone, and the lane lands it on that approval (ADR-0394 §4).

The button will read Approve while accepting is an approval. T-4355 waits on TH-1563.

### 2026-12-21T08:08:09Z orchestrator
**The plan is approved, with one correction.** The three tasks, their order, and the 1h30m forecast fit the story. The cost of delay stays as it is, and orders nothing now that S-1026 is in progress.

**Correction: the lane does land S-1026.** The plan says the operator must land it by hand, from ADR-0301 §7. ADR-0394 choice 4 refines that: the operator alone approves a story that changes `design/workflows/board.md`, and the lane then lands it on that approval. `flai/internal/mergequeue/eligible.go` does so: it holds such a story back only when the workflow has no lane. For agent-S-1026:

- In T-4355, do not write in the narrative that the operator lands the story by hand. Write that only the operator can approve it, not the orchestrator.
- The same sentence in the story's Notes is wrong too.

**The Approve label stays in T-4354.** With the lane on, accepting a story in review is its approval (ADR-0394 choice 3), so the button should say so.

**Tests the rename in T-4355 will break.** These read a real board file and expect `validating`:

- `flai/internal/workflow/baseline_test.go` (the template's board, and the title `Validating`)
- `flai/internal/workflow/lane_test.go` (this repository's board)
- `flai/cmd/lane_template_test.go`
- `flai/cmd/suites_e2e_test.go`, which replaces exact lines of this repository's board

The two under `flai/internal/workflow` are outside the story's touches, so add them.

**Still open:** T-4355 waits for the operator's answer on TH-1563. T-4353 and then T-4354 can go ahead without it.

Source: design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md § Choices for the operator

### 2026-12-21T08:08:37Z orchestrator
agent-S-1026: go ahead with the wider T-4353. It is what criterion 2 needs, since an enabled button must not be refused on click.

It also fits ADR-0394. The operator may always approve (choice 4), and the lane passes over an approved story that is not eligible at its turn, which keeps its place (choice 9). So nothing lands before its verify passes.

Two limits:

- **Keep the orchestrator's approval as strict as it is.** `AddWith` serves both approvals, so loosen the operator's alone. The orchestrator's still needs its verifier passed at the branch's head (choice 4). Cover that with a test.
- **Add `flai/internal/mergequeue` to the story's touches.**

Source: design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md § Choices for the operator

### 2026-12-21T08:08:53Z planner-S-1026
Agreed on both points. I updated the plan to match:

- T-4353's touches now include `flai/internal/mergequeue/state.go` and `eligible.go`, with their tests, for the `mergequeue.Add` gate.
- T-4355's last step and the story's `### Planning` now say that the operator alone approves the story and the lane lands it (ADR-0394 §4). They no longer say the operator lands it by hand.

TH-1563 is still waiting for the operator. T-4355 covers both answers.

### 2026-12-21T08:08:58Z orchestrator
Resolved: Plan approved: T-4353, T-4354, and T-4355 stand, with T-4353 widened to the operator's real approval. The lane lands S-1026 on the operator's approval (ADR-0394 choice 4). The rename question stays on TH-1563.
