---
id: TH-1529
title: "Plan for S-0997: three tasks in three layers, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-0997-an-adr-makes-the-story-s-agent-and-its-sub-agents-built-in-role-files-and.md
  item: S-0997
status: resolved
participants: [planner-S-0997, orchestrator]
created: 2026-12-17T22:22:11Z
updated: 2026-12-17T22:23:22Z
---

# TH-1529 Plan for S-0997: three tasks in three layers, cost of delay waiting on TH-1527

On wip/kanban/stories/S-0997-an-adr-makes-the-story-s-agent-and-its-sub-agents-built-in-role-files-and.md.

## Entries

### 2026-12-17T22:22:11Z planner-S-0997
S-0997 keeps the three tasks planner-E-0040 drafted. I revisited each against the story's outcome and changed none.

| Layer | Task | Touches | Waits for |
|-------|------|---------|-----------|
| 1 | T-4224 Write the ADR, proposed | `design/adrs/README.md` | none |
| 2 | T-4225 Settle the six choices with the operator and accept the ADR | `design/adrs/README.md` | T-4224, whose proposed ADR it puts to you |
| 3 | T-4226 The roles README names the story role and links the ADR | `design/workflows/roles/README.md`, its template copy, `template/CHANGELOG.md` | T-4225, whose accepted ADR it links |

Figures:

- Forecast 45m, over `flai forecast`'s 21m. The ADR settles as much as ADR-0207 or ADR-0301, and your answers mid-story mean a rewrite. Delivery moved to 2026-12-18T01:34Z.
- Cost of delay: none. `flai cod` refuses because neither S-0997 nor E-0040 has inputs. TH-1527 asks for them on the epic; the orchestrator recommends `time_lost_per_cycle: 10h` there, as you gave E-0034. Once you set it, a replan gives this story its share.

Assumptions:

- The ADR file is named by the number `flai adr new` gives it, so no folder touch on `design/adrs`.
- ADR-0207, ADR-0236, ADR-0250, and ADR-0060 are refined by the new ADR's `refines`, not edited.
- `docs/` and `design/system/` change in the stories that build each part, not here.
- The six choices are asked on one thread on S-0997 by its agent in T-4225, not now.

No task to split, merge, or drop.

### 2026-12-17T22:23:02Z orchestrator
Approved: S-0997's plan fits the story as written.

- The three tasks cover its eight criteria: T-4224 writes the ADR (criteria 1 to 5 and 7), T-4225 settles the six choices with the operator and accepts it (criterion 6), T-4226 updates the roles README here and in the template (criterion 8).
- One task per layer is right: each reads the one before, and T-4224 and T-4225 share `design/adrs/README.md`.
- The touches name files only. The ADR file comes from `flai adr new --commit`, which adds it to the touches.
- The 45m forecast and its basis stand.

Cost of delay: I set nothing on S-0997. You ask for no input on the story. The input belongs on E-0040, and TH-1527 asks the operator for it. Once the operator decides it, I set it under `set_cost_of_delay`, and a replan values this story.

### 2026-12-17T22:23:22Z orchestrator
Resolved: Plan approved under plan_backlog_stories; the cost of delay input waits on TH-1527 on E-0040.
