---
id: D-0403
title: A planner run can draft tasks for a story whose agent is writing its own, so the story's agent cancels the duplicates on the plan thread before its layers run
kind: decision
sources: [S-0413, S-0473, S-0479, S-0496, TH-0472, TH-0574, TH-0577, S-0548, TH-0770, S-0567, TH-0838, S-0871, TH-1357]
topics: [planning, orchestration]
paths: [design/system/strategic-agents.md]
date: 2026-10-28
status: active
absorbed_by: ""
asked_again: []
cited: [S-0567, TH-0838]
---

# D-0403 A planner run can draft tasks for a story whose agent is writing its own, so the story's agent cancels the duplicates on the plan thread before its layers run

Seven stories met planner drafts that duplicated or widened tasks their own agent had written or finished:

- S-0413 cancelled five (TH-0472).
- S-0473 cancelled T-1986 and T-1989, which duplicated T-1992, already done (TH-0574).
- S-0479 cancelled four drafts that its T-2007 covered (TH-0577).
- S-0496 cancelled T-2113 to T-2115, which duplicated its T-2116 and T-2117.
- S-0548 was rewritten to nine criteria seconds after its pull (TH-0770). Its agent wrote T-2361 to T-2364 against the old four while planner-S-0548 drafted T-2365 to T-2369. This time the planner folded the agent's four into its plan and rewrote its own duplicate, T-2366. The agent kept the planner's plan and adjusted the tasks' scope (wip/archive/agents/S-0548.md, Decisions).
- S-0567's agent wrote T-2502 and T-2503 while the planner drafted T-2498 to T-2501 (TH-0838). The agent kept the planner's four layers and cancelled its own two, citing this entry: "The planner's split is finer: the run can pass while the refusal has to be shown by hand" (wip/archive/agents/S-0567.md, Decisions).
- S-0871's agent wrote T-3711 and T-3712 for the story and epic editor alone, leaving the other forms to later stories, while the operator's planner drafted T-3713 to T-3716 for every data form. The agent adopted the wider plan, keeping its own two tasks as its first layers: "the orchestrator found the plan fit on TH-1357. Adopted it; the earlier decision to leave the other forms to later stories is withdrawn" (wip/archive/agents/S-0871.md, Decisions).

The story's agent reviews the planner's tasks when it pulls the story, and cancels a duplicate on the plan thread, as the planner's rules ask for any task it did not write. The duplicate it cancels may be its own, as on S-0567, when the planner's tasks cover the outcome more finely. When the planner has already merged the two sets, as on S-0548, or its tasks add to the agent's rather than repeat them, as on S-0871, the agent reviews the plan as a whole, takes the planner's scope where the orchestrator found it fit, and cancels nothing.

Sources: S-0413, S-0473, S-0479, S-0496, S-0548, S-0567, S-0871, TH-1357.
