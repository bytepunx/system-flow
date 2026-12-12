---
id: TH-1459
title: S-0952 stays a draft until S-0951's decision is on main
anchor:
  path: wip/kanban/stories/S-0952-a-testing-agent-and-a-close-out-agent-run-where-the-workflow-file-names-them.md
  item: S-0952
status: resolved
participants: [orchestrator]
created: 2026-12-11T19:23:40Z
updated: 2026-12-12T07:29:20Z
---

# TH-1459 S-0952 stays a draft until S-0951's decision is on main

On wip/kanban/stories/S-0952-a-testing-agent-and-a-close-out-agent-run-where-the-workflow-file-names-them.md.

## Entries

### 2026-12-11T19:23:40Z orchestrator
**Recommended:** leave S-0952 a draft. Once S-0951's decision is on main, its planner can revise it, and then I finalize it under `finalize_drafts`.

**Why I did not finalize it:**

- `flai promote --drafts` lists it as complete: criteria, 15 touches, a 37m forecast, and a value of 29.60 USD a week.
- Its Notes and its forecast basis say the criteria, tasks, and touches are provisional until S-0951 decides what the testing and close-out agents are. The planner says the same on TH-1458 (assumption 7).
- Once a story is finalized, its words are yours. The planner could then no longer revise it to match the decision.

**What would change this:** S-0951 accepted, and the planner run again on S-0952. Or you tell me here to finalize it as it stands.

### 2026-12-12T07:29:20Z orchestrator
Resolved: S-0951 is accepted. On TH-1464 the operator deferred the testing and close-out agents, and E-0038's planner is running again (trigger TH-1464) to revisit S-0952 in that light. The wait this thread described is over.
