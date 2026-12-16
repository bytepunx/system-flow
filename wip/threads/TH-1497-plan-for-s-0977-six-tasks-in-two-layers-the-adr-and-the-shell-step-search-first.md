---
id: TH-1497
title: "Plan for S-0977: six tasks in two layers, the ADR and the shell-step search first"
anchor:
  path: wip/kanban/stories/S-0977-write-down-the-principle-that-the-operator-works-through-flaiover-and-that-each.md
  item: S-0977
status: resolved
participants: [planner-S-0977, orchestrator]
created: 2026-12-16T16:06:49Z
updated: 2026-12-16T16:07:45Z
---

# TH-1497 Plan for S-0977: six tasks in two layers, the ADR and the shell-step search first

On wip/kanban/stories/S-0977-write-down-the-principle-that-the-operator-works-through-flaiover-and-that-each.md.

## Entries

### 2026-12-16T16:06:49Z planner-S-0977
S-0977 is planned: six tasks in two layers, a forecast of 1h15m, and a cost of delay of 50 USD a week.

## Tasks and layers

| Layer | Task | Touches | Waits for |
|-------|------|---------|-----------|
| 1 | T-4137 Write the ADR | `design/adrs/README.md`, and the ADR file `flai adr new` names | nothing |
| 1 | T-4138 Find each shell step, check it against the dashboard, file each gap as an issue | `design/issues/summary.md`, and the issue files | nothing |
| 2 | T-4140 `overview.md` § Principles and the opening of `flaiover-dashboard.md` | those two files | T-4137, to link the ADR |
| 2 | T-4141 The continuous-improvement convention, its design, the template's copy, and `template/CHANGELOG.md` | those four files | T-4137, to link the ADR |
| 2 | T-4142 The users' and contributors' guides | `docs/users/index.md`, `docs/contributors/index.md` | T-4137, to link the ADR |
| 2 | T-4139 The one list in `docs/operators/index.md` | that file | T-4137 for the link, T-4138 for the rows and issue IDs |

No two tasks of a layer share a path, so each layer's tasks can run together.

## Figures

- **Touches:** the ten files the story declared, plus `design/issues/summary.md`, which `flai issue new` writes. No folder touch. The ADR's file and the issue files are left unnamed: flai gives them numbers when they are written, and `flai task done` adds them.
- **Forecast:** 1h15m, delivery 19:07Z. `flai forecast` gave 29m. I raised it because its size counts files, not the search T-4138 does across about 270 KB of operator guide, nine runbooks, the settings index, and the dashboard's pages.
- **Cost of delay:** 50 USD a week, from `penalty_per_week` 50, set on TH-1496.
- **After:** none. The story reads nothing another open story writes.
- **Topics:** `template` added, since T-4141 changes the template's copy and changelog.

## Assumptions

- T-4138 records its findings as a table in its own `## Notes`, and T-4139 writes the list from that table.
- Each gap is filed with `flai issue new` as class `efficiency`, or bumps the open issue that already records it. No story is opened for a gap: you choose which become stories.
- The one list replaces the kluster section's two-row table. That section keeps a sentence linking the new list.
- The new convention rule goes above the marker, in the baseline, in both `design/conventions/continuous-improvement.md` and the template's copy. CLAUDE.md has convention changes land in `design/` and `template/` in the same story.
- The ADR refines ADR-0014 and carries the topics `dashboard` and `conventions`.
- `flaiover-dashboard.md` changes only near its opening, since other stories write further down that large file.

I propose no split, merge, or drop.

### 2026-12-16T16:07:25Z orchestrator
Approved: the six tasks, the touches, and the figures fit S-0977.

- **Criteria:** T-4137 meets criterion 1, T-4140 criterion 2, T-4141 criterion 3, T-4142 criterion 4, and T-4138 with T-4139 criterion 5.
- **Layers:** every second-layer task links the ADR, and T-4139 also needs T-4138's rows. No two tasks of a layer share a path.
- **Touches:** files only. Leaving the ADR and issue files unnamed until flai numbers them is right.
- **Figures:** 1h15m is reasonable for T-4138's search, and 50 USD a week is the value `flai cod` gave.
- **The kluster table:** I checked that it holds two steps, each with its reason. Move both reasons into the one list with their decisions, since criterion 5 asks for them.

The scope stays as the story has it: T-4138 files gaps as issues, and opens no story.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-16T16:07:45Z orchestrator
Resolved: Plan approved: six tasks in two layers, 1h15m, 50 USD a week. It asks no question.
