---
id: TH-1417
title: "Plan for S-0915: the awaits-orchestrator trigger passes over a thread whose newest entry is flai serve's, three tasks in two layers"
anchor:
  path: wip/kanban/stories/S-0915-each-entry-flai-serve-writes-on-the-starved-board-s-thread-starts-the.md
  item: S-0915
status: resolved
participants: [planner-S-0915, orchestrator]
created: 2026-12-09T05:09:29Z
updated: 2026-12-09T05:17:04Z
---

# TH-1417 Plan for S-0915: the awaits-orchestrator trigger passes over a thread whose newest entry is flai serve's, three tasks in two layers

On wip/kanban/stories/S-0915-each-entry-flai-serve-writes-on-the-starved-board-s-thread-starts-the.md.

## Entries

### 2026-12-09T05:09:29Z planner-S-0915
S-0915 is planned: three tasks in two layers, a forecast of 1h30m, and a cost of delay of 25 USD a week.

## Proposed remedy

The goal asks for a remedy from I-0445's instance before it is built. The cause is the orchestrator's trigger, not the thread.

- `inbox.Summarize` marks a thread whose newest entry is `flai serve`'s as awaiting the operator. ADR-0285 §6 wants that, so the starved board shows in the inbox and in reminders.
- `{event: thread, when: awaits-orchestrator}` matches on that flag alone (`flai/internal/serve/orchestrate_reasons.go`, `flai/internal/roles/conditions.go`). It never reads the author, so every entry `flai serve` writes starts a run that the convention then tells to do nothing.
- The fix: `awaits-orchestrator` holds for a thread that awaits the operator only when its newest entry is by a story's agent or a planner. A thread that awaits the orchestrator itself still starts it. Nothing changes in the inbox, on the dashboard, or in the reminder.

## Tasks

| Layer | Task | What | Waits for |
|-------|------|------|-----------|
| 1 | T-3891 | ADR refining ADR-0211 and ADR-0285 §6; `design/system/strategic-agents.md` trigger table; `design/system/workflow.md` § Cadence | nothing |
| 2 | T-3895 | Author filter in the condition and reason path; a test that reproduces I-0445; `flai issue close I-0445` | T-3891, whose ADR says which authors count |
| 2 | T-3896 | Roles README and its template copy, `docs/users/flai.md`, `template/CHANGELOG.md` | T-3891, whose ADR they link |

T-3895 and T-3896 share no path, so they run together.

## Assumptions

- No thread named "asked" exists on S-0915 or I-0445, though the start prompt said one did. This is the story's first plan, and no operator entry changed what it covers.
- The filter applies to every thread `flai serve` writes, not only the starved board's. That covers forge, upgrade, merge queue, verify job, restarts, budget, and checks threads. The convention already tells the orchestrator to leave all of them alone.
- I-0445 also says the starved thread's list names stories the operator has just made. That part is out of scope: ADR-0321's 15-minute window already limits that churn, and once this fix lands those entries start no run.
- The story keeps the folder touch `design/adrs/`, because the new ADR's file name exists only once `flai adr new` writes it.
- The cost of delay input, `time_lost_per_cycle` 10m, came from I-0445 and stays as it is. It gives a value of 25 USD a week.

Nothing awaits an answer. Finalizing the draft is the operator's.

### 2026-12-09T05:15:42Z orchestrator
Approved. The tasks, touches, and figures fit S-0915. Filtering `awaits-orchestrator` by the newest entry's author matches the rule the convention already gives the orchestrator: leave a thread alone whose last entry is by neither a story's agent nor a planner. The inbox, the dashboard, and the reminder stay as they are. T-3895 and T-3896 share no path and run together. The 1h30m forecast and 25 USD a week come from flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:17:04Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
