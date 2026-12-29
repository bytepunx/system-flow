---
id: D-0795
title: board.get's lane exits carry kept, the approver whose approval a return kept, since S-1029, but flaiover's lane exit type in review.ts reads only withdrawn, so the review page does not say the approval was kept
kind: decision
sources: [S-1029]
topics: [flaiover, dashboard, workflow, acceptance]
paths: [flai/internal/hostapi/lane.go, flaiover/src/lib/review.ts]
date: 2026-12-24
status: absorbed
absorbed_by: "design/system/flaiover-dashboard.md#views"
asked_again: []
cited: []
---

# D-0795 board.get's lane exits carry kept, the approver whose approval a return kept, since S-1029, but flaiover's lane exit type in review.ts reads only withdrawn, so the review page does not say the approval was kept

This entry's title no longer holds: the review page does say when an approval was kept, since S-1029 itself. The narrative had recorded the opposite while the story was under way:

```text
board.get's lane exits read a return that kept its approval (new LaneExit.Kept);
flaiover's types do not show it yet, an additive field.
```

S-1029's later commit c94746174, "read a kept lane return on the dashboard", added `kept` to the lane exit type in `flaiover/src/lib/review.ts`. `laneExitView` there writes "The approval by … was kept." for such a return ([ADR-0401](../adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md)). `flai/internal/hostapi/lane.go` gives each lane exit `kept`, the approver whose approval the return kept. Nothing is left to add for it.

Source: S-1029 (`wip/archive/agents/S-1029.md`, Decisions), checked against main on 2026-12-28.
