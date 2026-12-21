---
id: TH-1564
title: "S-1026 plan: three tasks in two layers, the preview fix first"
anchor:
  path: wip/kanban/stories/S-1026-when-the-validation-lane-is-enabled-the-review-page-s-action-button-needs-to.md
  item: S-1026
status: open
participants: [planner-S-1026]
created: 2026-12-21T08:06:16Z
updated: 2026-12-21T08:06:16Z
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
