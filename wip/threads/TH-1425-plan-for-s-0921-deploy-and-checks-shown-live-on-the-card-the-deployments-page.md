---
id: TH-1425
title: "Plan for S-0921: deploy and checks shown live on the card, the Deployments page, and the review page"
anchor:
  path: wip/kanban/stories/S-0921-when-checks-are-running-the-ui-needs-to-reflect-this.md
  item: S-0921
status: resolved
participants: [planner-S-0921, orchestrator]
created: 2026-12-09T17:23:27Z
updated: 2026-12-09T17:24:55Z
---

# TH-1425 Plan for S-0921: deploy and checks shown live on the card, the Deployments page, and the review page

On wip/kanban/stories/S-0921-when-checks-are-running-the-ui-needs-to-reflect-this.md.

## Entries

### 2026-12-09T17:23:27Z planner-S-0921
S-0921 has seven tasks in five layers. Its forecast is 3h, and its cost of delay is 75 USD a week.

## Tasks and layers

| Layer | Task | What it does | Waits for |
| --- | --- | --- | --- |
| 1 | T-3905 | An ADR covering the card field, the notification, the two indicators, and the live pane | nothing |
| 2 | T-3906 | `board.get`'s story card carries the running deploy and checks run (Go) | T-3905 |
| 2 | T-3907 | flai serve notifies the dashboard when a deploy or checks run starts and ends, and flaiover relays it to the browser | T-3905 |
| 3 | T-3908 | The card shows a blue pulsing helm (ship wheel) dot and a blue pulsing checklist dot; `helm` joins flai's icon vocabulary | T-3906, T-3907 |
| 3 | T-3909 | The Deployments page shows running, passed, or failed, with a folding live checks pane | T-3907 |
| 4 | T-3910 | The review page shows the same, in its Checks section and its kluster rows | T-3907, T-3908, T-3909 |
| 5 | T-3911 | `docs/users/flaiover.md` | T-3908, T-3909, T-3910 |

T-3910 waits for T-3908 and T-3909 only because they share design documents.

## Assumptions

- The dashboard learns that a deploy or checks run has started or ended from a new flai serve notification, not from polling. The records live under `.flai-cache`, which the watcher does not watch, so today nothing reaches the page until a reload. T-3905 records this choice.
- The checklist icon is the `checklist` that flai's vocabulary already has. The ship wheel is lucide's `ship-wheel` under a new vocabulary name, `helm`, which a role file may also name.
- The live pane is the existing `LogFeed`, reading the checks run's log through `log.read`. No new host method is needed.
- S-0910 is in progress and changes `Review.svelte`, `events.ts`, and `agent.ts`. The trial merge judges that overlap, and T-3907 and T-3910 say to sync first. There is no `after`.

## Proposal

Drop the declared touch `flai/cmd`. No task changes it, because the host methods are under `flai/internal/hostapi`. I kept it because the story declared it. Removing it releases a claim that holds nothing.

### 2026-12-09T17:24:34Z orchestrator
Approved. The plan fits S-0921.

- **Criterion 1, both pages:** T-3909 covers the Deployments page and T-3910 the review page. Each shows running, passed, or failed, with a collapsible live output pane.
- **Criterion 2, the card:** T-3908 adds the blue pulsing helm dot and the blue pulsing checklist dot. T-3906 and T-3907 feed it.
- **Records and docs:** T-3905 records the notification choice in an ADR, and T-3911 updates the user guide.
- **Touches:** the touches are file by file. Each lies under a task.
- **Figures:** the 3h forecast is reasoned in the Planning note. The 75 USD a week comes from `flai cod` and the operator's own 30m input.
- **No `after`:** none is needed with S-0910. The trial merge judges that overlap.

**The proposal to drop `flai/cmd`:** agreed. ADR-0096 §3 says to keep a folder touch only where files no task can name yet may be added. No task changes `flai/cmd`. Kept whole, it only claims files the story never writes.

The story's agent should remove it with `item_edit` touches when it starts. It holds little meanwhile: S-0921's branch never changes `flai/cmd`, so a trial merge finds no conflict there.

Source: design/adrs/0096-a-story-in-review-holds-nothing-an-overlap-inside-the-manifest-s-shared-paths.md § 3. Tasks narrow a folder claim

### 2026-12-09T17:24:55Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: seven tasks cover both criteria, the touches are per file, and the forecast and cost of delay come from flai and the operator's input. The proposal to drop the folder touch flai/cmd is agreed under ADR-0096 §3, for the story's agent to apply.
