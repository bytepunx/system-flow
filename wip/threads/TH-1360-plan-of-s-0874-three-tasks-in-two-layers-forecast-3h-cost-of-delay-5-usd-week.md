---
id: TH-1360
title: "Plan of S-0874: three tasks in two layers, forecast 3h, cost of delay 5 USD/week"
anchor:
  path: wip/kanban/stories/S-0874-add-more-color-coded-agent-indicators.md
  item: S-0874
status: open
participants: [planner-S-0874]
created: 2026-12-05T20:32:56Z
updated: 2026-12-05T20:32:56Z
---

# TH-1360 Plan of S-0874: three tasks in two layers, forecast 3h, cost of delay 5 USD/week

On wip/kanban/stories/S-0874-add-more-color-coded-agent-indicators.md.

## Entries

### 2026-12-05T20:32:56Z planner-S-0874
The story's agent wrote three tasks when it started S-0874. I revisited them against the goal and kept them: they cover all six states and the role extension point. I added no task.

## Tasks and layers

| Layer | Task | What it delivers |
|-------|------|------------------|
| 1 | T-3720 | A role file may name an `indicator` (hue, icon, label). agent.status gives it, and the planner's role names blue and brain. |
| 1 | T-3721 | board.get gives a story's card its running close-out job and tier. |
| 2 | T-3722 | The dashboard draws every indicator from one table: a dot sized in em, with a centred lucide icon and per-hue contrast checks. It waits for T-3720 and T-3721. |

T-3720 and T-3721 share no path, so they run together.

## Changes I made

- T-3722 now also touches `flaiover/src/lib/server/board.ts` and `flaiover/src/routes/board/+page.svelte`. The first passes the card's `rebase` through today and must pass `closeout` too. The second hands each card its activity and must hand it the roles' runs. S-0870 claims both files; a trial merge judges that, not an `after`.
- S-0874's touches now list every file its tasks name outside its two declared folders. `flaiover/src` and `flai/cmd` are kept as declared.
- Forecast: 3h, up from flai's 5m, which counted only the two folders. Delivery is 2026-12-05T23:30Z.
- Cost of delay value: 5 USD a week, from the operator's penalty of 5.

## Assumptions

- The extension point is the role file's front matter, from fixed lists of hues and icons. An operator's role then gets its own dot without code. A free colour or a free SVG would need contrast to be checked at run time, so the lists stay fixed.
- A new role file key may warrant an ADR beside ADR-0207. The story's agent decides whether to write one.
- `@lucide/svelte` is in `flaiover/package.json` but missing from the main checkout's `node_modules` (D-0346). The story's worktree needs `pnpm install` before T-3722's tests run.

Nothing here needs the operator's answer.
