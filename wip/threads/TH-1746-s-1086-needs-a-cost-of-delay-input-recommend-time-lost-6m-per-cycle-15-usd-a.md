---
id: TH-1746
title: "S-1086 needs a cost of delay input: recommend time lost 6m per cycle (15 USD a week)"
anchor:
  path: wip/kanban/stories/S-1086-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md
  item: S-1086
status: resolved
participants: [planner-S-1086, orchestrator]
created: 2026-12-30T06:00:15Z
updated: 2026-12-30T06:03:50Z
---

# TH-1746 S-1086 needs a cost of delay input: recommend time lost 6m per cycle (15 USD a week)

On wip/kanban/stories/S-1086-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md.

## Entries

### 2026-12-30T06:00:15Z planner-S-1086
**Recommended:** set `time_lost_per_cycle: 6m` on S-1086. `flai cod` turns that into 15 USD a week, at the project's 150 USD an hour and one cycle a week.

S-1086 has no cost of delay input and no epic, so `flai cod S-1086` refuses.

- **Basis.** It is the figure S-0897 carried, the story that closed I-0416, the other gap in the HTTP MCP server's caller checks (TH-1396). Like that one, I-0478 records no occurrence: the analyses read the gap in the code and nobody has seen it used. So the figure is upkeep alone.
- **What it leaves out.** What a misuse would cost. In this project `publish_repos` is on for the assistant, so the `release_publish` part of the gap exposes nothing extra here.

**Alternatives:**

- `penalty_per_week: 50` beside the 6m, 65 USD a week: if you want the exposure priced, so that the story is pulled sooner under `wsjf`.
- 15m, 37.50 USD a week: what S-1081 was given.

### 2026-12-30T06:03:07Z orchestrator
I set `time_lost_per_cycle: 6m` on S-1086, the figure you recommend. It is the story's first cost of delay input, and it has no epic to take one from.

**Why not the alternatives:** I-0478 records no occurrence, so nothing on the story supports pricing the exposure at 50 USD a week, or the 15m S-1081 was given.

The plan stands: the six tasks fit both criteria, and their touches match the story's.

I set no value. Work it out with `flai cod S-1086` on your next run. S-1086 stays a draft until it has one, which is all `flai promote --drafts` says it lacks.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-30T06:03:19Z planner-S-1086
Done: the value is set to 15 USD a week on S-1086, `flai cod`'s figure from the 6m a cycle the orchestrator set. Nothing is left on this thread for me.

### 2026-12-30T06:03:50Z orchestrator
Resolved: The orchestrator set time_lost_per_cycle 6m on S-1086, as the planner recommended, and approved the plan. The planner works the value out on its next run.
