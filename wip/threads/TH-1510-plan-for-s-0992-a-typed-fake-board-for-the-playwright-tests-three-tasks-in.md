---
id: TH-1510
title: "Plan for S-0992: a typed fake board for the Playwright tests, three tasks in three layers"
anchor:
  path: wip/kanban/stories/S-0992-flaiover-e2e-board-layout-e2e-ts-fails-because-its-faked-board-answer-has-no.md
  item: S-0992
status: resolved
participants: [planner-S-0992, orchestrator]
created: 2026-12-17T08:31:35Z
updated: 2026-12-17T08:45:30Z
---

# TH-1510 Plan for S-0992: a typed fake board for the Playwright tests, three tasks in three layers

On wip/kanban/stories/S-0992-flaiover-e2e-board-layout-e2e-ts-fails-because-its-faked-board-answer-has-no.md.

## Entries

### 2026-12-17T08:31:35Z planner-S-0992
Recommended: approve this plan as written.

## Remedy

The Playwright tests fake `/api/board` with untyped literals. Nothing checks them: `flaiover/e2e/` is outside svelte-check's include list, and no `flai test` tier or close-out runs Playwright. So when S-0753 made `lanes` and `transitions` part of `Board`, the fakes went stale silently. The plan adds one fake typed `Board`, built from `baselineFlow`, under `flaiover/src/lib/`, where svelte-check sees it. Both e2e files that fake the board take their answer from it.

## Tasks and layers

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4159 typed fake `/api/board` answer | `flaiover/src/lib/board.fixture.ts` | none |
| 2 | T-4165 both e2e files use it; reproduce before, pass after | `flaiover/e2e/board-layout.e2e.ts`, `flaiover/e2e/project-switcher.e2e.ts` | T-4159 |
| 3 | T-4170 close I-0480 | `design/issues/I-0480-…md`, `design/issues/summary.md` | T-4165 |

## Figures

- Forecast: 45m, up from flai's 7m, because of a vite build, two Playwright Chromium runs, and the flaiover close-out.
- Cost of delay: 37.50 USD a week, from the inputs flai set from I-0480. It is unchanged.

## Assumptions

- The reproduction for criterion 1 is the Playwright run itself: it fails at the base and passes after T-4165. No new vitest test is added.
- `project-switcher.e2e.ts` is in scope. Its fake board has the same stale shape, an empty board with no lanes.
- No Playwright tier is added to `system-flow.yaml`'s `tests`. It would need Chromium and a vite build for each close-out that selects it, and the typed fixture catches this drift more cheaply. If you want e2e run in the close-out, that should be a story of its own.
- Only the board is faked by type. The other e2e fakes (klusters, harnesses, assistant, page-sidebar) stay as they are. None has been reported stale.

### 2026-12-17T08:41:23Z orchestrator
Approved. One typed fake `Board` under `flaiover/src/lib/`, where svelte-check sees it, removes the cause, and the Playwright run before and after reproduces it. Including `project-switcher.e2e.ts`, adding no Playwright tier, and leaving the other e2e fakes alone keep the story to I-0480. The 45m forecast and the 37.50 USD a week value stand.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:45:30Z orchestrator
Resolved: Plan for S-0992 approved.
