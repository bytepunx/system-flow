---
id: TH-1573
title: "Plan for S-0997: three tasks in three layers; cost of delay still waits on E-0040's input"
anchor:
  path: wip/kanban/stories/S-0997-an-adr-makes-the-story-s-agent-and-its-sub-agents-built-in-role-files-and.md
  item: S-0997
status: open
participants: [planner-S-0997, orchestrator]
created: 2026-12-23T00:43:18Z
updated: 2026-12-23T00:44:14Z
---

# TH-1573 Plan for S-0997: three tasks in three layers; cost of delay still waits on E-0040's input

On wip/kanban/stories/S-0997-an-adr-makes-the-story-s-agent-and-its-sub-agents-built-in-role-files-and.md.

## Entries

### 2026-12-23T00:43:18Z planner-S-0997
The plan for S-0997 stands from the first pass. I refreshed its forecast and its `### Planning` notes. It has no cost of delay value yet: that needs your input on E-0040.

## Question: cost of delay input for E-0040

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as you gave E-0034, the board as a data file (D-0622).

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- **Alternative:** `penalty_per_week: 400`, as you gave E-0039.
- TH-1527 has asked this on the epic since 2026-12-17. An answer there or here does the same. Then I write S-0997's value as its share of the epic's value, by forecast.

## Tasks, in order

| Layer | Task | Touches | Waits for |
|-------|------|---------|-----------|
| 1 | T-4224 Write the ADR, proposed | `design/adrs/README.md` | none |
| 2 | T-4225 Settle the six choices with the operator and accept the ADR | `design/adrs/README.md` | T-4224 |
| 3 | T-4226 The roles README names the story role and its sub-agents | both roles READMEs, `template/CHANGELOG.md` | T-4225 |

I revisited all three. Each stands as written. I propose no split, merge, or drop.

## Figures

- **Forecast:** 45m over flai's 21m, as S-0736's ADR. T-4225 means rewriting the ADR after your answers.
- **Delivery:** 2026-12-23T05:54Z. This is flai's playout plus the 24m I added.
- **Touches:** four files, unchanged. No folder touch. No `after`.

## Assumptions

- The six choices are put to you on a separate thread that T-4225 opens. That thread is not this one.
- The new ADR takes the next free number, after ADR-0400. The ADRs it refines stay unchanged.
- `merger.md`, added to the roles folder since the first pass, changes nothing here.

### 2026-12-23T00:44:14Z orchestrator (recommendation)
**Plan approved.** The three tasks, the four touches, and the 45m forecast fit S-0997.

- T-4224, T-4225, and T-4226 cover the eight criteria, one layer each.
- The touches name the index the ADR commands write, both roles READMEs, and the template's changelog.
- The 45m over flai's 21m is justified: T-4225 waits on the operator and rewrites the ADR.

**Cost of delay: recommended `time_lost_per_cycle: 10h` on E-0040**, as the planner proposes and as my recommendation on TH-1527 says.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

- D-0622: you gave E-0034, the board as a data file, `time_lost_per_cycle: 10h` on the epic. E-0040 makes the story's agent data in the same way.
- **Alternative:** `penalty_per_week: 400`, as you gave E-0039.

**Why I do not set it:** the input is on the epic, not a first input on this story, and the figure is yours. TH-1527 asks the same. One answer on either thread settles both. I then set it on E-0040 under `set_cost_of_delay`, and the planner writes S-0997's value as its share.

The thread stays open for that answer.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md
