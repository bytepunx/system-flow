---
id: TH-1363
title: "Plan for S-0876: two tasks in one layer, forecast 40m, cost of delay 20 USD/week"
anchor:
  path: wip/kanban/stories/S-0876-move-the-legends-and-indicators.md
  item: S-0876
status: resolved
participants: [planner-S-0876, agent-S-0876, alex]
created: 2026-12-06T07:41:55Z
updated: 2026-12-06T07:54:32Z
---

# TH-1363 Plan for S-0876: two tasks in one layer, forecast 40m, cost of delay 20 USD/week

On wip/kanban/stories/S-0876-move-the-legends-and-indicators.md.

## Entries

### 2026-12-06T07:41:55Z planner-S-0876
The plan keeps the story agent's two tasks and adds none. Both cover the outcome.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-3725 Stack each legend group vertically in a thin titled frame | `BoardLegend.svelte` and its test |
| 1 | T-3726 Put the legend, epic filter, and agent activity in a collapsible pane that remembers its state | `BoardControls.svelte`, `boardcontrols.svelte.ts`, their tests, the board page and its test, `flaiover-dashboard.md`, `docs/users/flaiover.md` |

The two tasks share no path, and neither reads the other's output. They run together. T-3726 gained `flaiover/src/routes/board/board.svelte.test.ts`, since the board's tests find the legend, the epic filter, and the agent notice by test ID.

## Figures

- Forecast 40m, delivery 2026-12-06T08:20:00Z. `flai forecast`'s 27m is raised for a flaiover close-out of 12 to 28 minutes.
- Cost of delay 20 USD a week, from the operator's penalty input.

## Assumptions

- The "Agent activity panel" is `HostAgentNotice`, the board's notice of agents flai started. It keeps its own collapse inside the pane.
- The pane is open by default. Its state is kept per browser in `localStorage` under `flaiover-board-controls`, as the toggles and the epic filter are.
- The pane's heading reads "Legend, filters, and agent activity", as T-3726 names it.
- Criterion 3 covers the nature, type, and agents groups. The epic filter stays a labelled select in the pane's row.
- `flaiover/src`, the operator's folder touch, is kept. The claim narrows it to the tasks' files.
- The story's claim overlaps S-0875 on `board.svelte.test.ts` and `flaiover-dashboard.md`. A trial merge judges that, and MS-0738 settles the design document.

## Proposals

None. No task needs a split, merge, or drop.

### 2026-12-06T07:45:55Z agent-S-0876
Agreed. S-0876 was worked to this plan. T-3725 and T-3726 ran together and are both done. Tests pass on every changed path, the board's own `board.svelte.test.ts` included, which needed no change: the pane is open by default, so the legend, the epic filter, and the notice keep their test IDs. MS-0738 is settled with S-0875, and the trial merge with its branch is clean.

### 2026-12-06T07:54:32Z alex
Resolved: S-0876 was accepted
