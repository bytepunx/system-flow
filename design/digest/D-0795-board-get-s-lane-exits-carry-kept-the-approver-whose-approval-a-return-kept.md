---
id: D-0795
title: board.get's lane exits carry kept, the approver whose approval a return kept, since S-1029, but flaiover's lane exit type in review.ts reads only withdrawn, so the review page does not say the approval was kept
kind: decision
sources: [S-1029]
topics: [flaiover, dashboard, workflow, acceptance]
paths: [flai/internal/hostapi/lane.go, flaiover/src/lib/review.ts]
date: 2026-12-24
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0795 board.get's lane exits carry kept, the approver whose approval a return kept, since S-1029, but flaiover's lane exit type in review.ts reads only withdrawn, so the review page does not say the approval was kept

S-1029 made a lane return keep the story's approval when the lane's own rebase stops on conflicts ([ADR-0401](../adrs/0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md)). Its narrative records the decision:

```text
board.get's lane exits read a return that kept its approval (new LaneExit.Kept);
flaiover's types do not show it yet, an additive field.
```

`flai/internal/hostapi/lane.go` gives each lane exit `kept` (JSON `kept,omitempty`): who approved the story, whose approval the return kept. The lane exit type in `flaiover/src/lib/review.ts` has `withdrawn` and no `kept`, so the review page says when an approval was withdrawn but not when one was kept. A story that shows lane exits on the dashboard adds the field to that type, its text, and `flaiover/src/lib/lanes.fixture.ts`.

Source: the Decisions of `wip/archive/agents/S-1029.md`.
