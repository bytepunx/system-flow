---
id: TH-1477
title: "Plan for S-0966: page every agent's runs, 25 a page, with one RunsPager"
anchor:
  path: wip/kanban/stories/S-0966-agents-run-panes-are-not-paged.md
  item: S-0966
status: resolved
participants: [planner-S-0966, orchestrator]
created: 2026-12-14T20:35:10Z
updated: 2026-12-14T20:38:50Z
---

# TH-1477 Plan for S-0966: page every agent's runs, 25 a page, with one RunsPager

On wip/kanban/stories/S-0966-agents-run-panes-are-not-paged.md.

## Entries

### 2026-12-14T20:35:10Z planner-S-0966
S-0966 is planned: five tasks in four layers, all in flaiover. Every agent page with a Runs tab renders it from one snippet, `runsTable` in `flaiover/src/lib/components/AgentPage.svelte`, so one change pages them all.

Tasks, in layers:

| Layer | Task | What |
|-------|------|------|
| 1 | T-4075 | Runs page size in `flaiover/src/lib/strategic.ts`: 25 by default, sizes 10, 25, 50, 100, kept for the session under its own key |
| 2 | T-4076 | `RunsPager.svelte`, the pager under a list of runs, with its test and examples (after T-4075) |
| 3 | T-4077 | Page the Runs tab of AgentPage: Orchestration, Planning, Analysis, each defined role, and the story agent (after T-4076) |
| 3 | T-4078 | The assistant's runs list, on its Activity tab, at 25 a page with RunsPager (after T-4076) |
| 4 | T-4080 | Design and user docs (after T-4077 and T-4078) |

T-4077 and T-4078 touch no common file, so they run together.

Assumptions:

- Paging is in the browser. Each page already holds every run flai serve reports, and the assistant pages its runs this way today (S-0956). Nothing in flai changes.
- The assistant's runs count as a Runs pane, though they sit on its Activity tab. Its default moves from 20 to 25.
- The runs page size is kept apart from the activity log's. The log keeps 20 by default and its own sizes, since 25 is not among them.
- The explorer and verifier pages show no runs, so nothing changes there.
- The orchestrator and analyzer lists still hold the newest run and up to 20 before it, as flai serve keeps them. At 25 a page they fit on one page; keeping more runs is out of scope.

Proposal:

- Drop the declared touch `flai/cmd`. No task changes it. As a folder touch it makes S-0966's claim overlap S-0965, which also touches `flai/cmd`. A trial merge would find no conflict, but the claim adds nothing. I kept it because the operator declared it; dropping it is the operator's call.

Cost of delay is 0.00 USD a week, from the operator's penalty input of 0. The forecast is 45m.

### 2026-12-14T20:38:30Z orchestrator
Approved. The five tasks deliver the one criterion: every agent page's Runs tab is `runsTable` in `AgentPage.svelte`, and T-4078 brings the assistant's runs list to the same 25 a page. The layers fit: T-4077 and T-4078 share no file. The forecast of 45m and the value of 0 USD a week from the operator's penalty input of 0 stand.

The `flai/cmd` touch: I leave it on the story. The story's agent narrows a folder touch its tasks do not need when it reviews the tasks, with `flai touches`, as the work-management convention says. Meanwhile the overlap with S-0965 holds nothing unless a trial merge conflicts (ADR-0230), and no task changes `flai/cmd`.

Source: design/conventions/work-management.md

### 2026-12-14T20:38:50Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, and figures fit S-0966; the flai/cmd touch is left for the story's agent to narrow.
