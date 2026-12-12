---
id: TH-1468
title: "Plan for S-0958: usage.subagents, four tasks in four layers, after S-0950"
anchor:
  path: wip/kanban/stories/S-0958-flai-records-each-story-s-explorer-and-verifier-runs-in-its-usage-so-the.md
  item: S-0958
status: resolved
participants: [planner-S-0958, orchestrator]
created: 2026-12-12T00:32:35Z
updated: 2026-12-12T00:33:40Z
---

# TH-1468 Plan for S-0958: usage.subagents, four tasks in four layers, after S-0950

On wip/kanban/stories/S-0958-flai-records-each-story-s-explorer-and-verifier-runs-in-its-usage-so-the.md.

## Entries

### 2026-12-12T00:32:35Z planner-S-0958
S-0958 is planned: four tasks in four layers, 33 file touches, after S-0950. Nothing here needs your answer before you finalize it. The assumptions are below; say if you would change one.

### Tasks and layers

| Layer | Task | What it does | Waits for |
|-------|------|--------------|-----------|
| 1 | T-4055 | ADR for `usage.subagents`; describe it in `design/system/work-hierarchy.md` and `design/system/metrics.md` | none |
| 2 | T-4056 | Read `subagent_type` in `flai/internal/usage`; record runs, calls, and cost per type; write and validate the front matter | T-4055, whose ADR fixes the field's shape |
| 3 | T-4057 | Host read `usage.subagents`: the stories whose usage names a type, newest first | T-4056, whose `usage.Subagent` it reads |
| 4 | T-4058 | The Explorer and Verifier pages list those stories; update the two documents' sections that S-0950 wrote | T-4057, whose read it calls |

The layers run one at a time. Each one builds on the output of the one before.

`after`: S-0950. T-4058 fills what S-0950 writes and has not merged yet: `flaiover/src/lib/storyagents.ts` (`SubAgentView` with `stories` and `recorded`), `flaiover/src/routes/api/agents/[agent]/+server.ts`, `StoryAgentsPage.svelte`, and the Explorer and Verifier sections of `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`.

### Assumptions

1. The field is `usage.subagents`, with one entry per `subagent_type` in name order. Each entry has `type`, `runs`, `calls`, and `cost`. It is modelled on `usage.turns` (ADR-0116) and `usage.strategic`.
2. An Agent or Task call that names no `subagent_type` counts as `general-purpose`, Claude Code's default.
3. A sub-agent's calls are attributed by `parent_tool_use_id`, as flai's usage reader already does. They are priced at the story's rates, and estimated where no result covers them.
4. The dashboard gets a new host read, `usage.subagents`, rather than filtering `items.list` with the archive. It joins the method lists that D-0612 names.
5. "Newest first" orders stories by their last transition, archived stories included. A usage entry carries no timestamp of its own.
6. The page names `explorer` and `verifier` are the `subagent_type` values the host passes to the Agent tool.
7. `flai stats` and the usage line in `docs/users/flai.md` stay as they are. No criterion asks for them.
8. The ADR number 0370 is predicted after S-0950's 0368 and S-0957's 0369. The story's agent uses the number `flai adr new` gives.

### Figures

| Figure | Value | Basis |
|--------|-------|-------|
| Forecast | 1h12m, delivery 2026-12-12T09:21:00Z | `flai forecast`, size 37 |
| Cost of delay | 56.51 USD a week | `flai cod`, its share of E-0038's 500 USD a week |

Both figures are kept as computed.

### Overlap to watch

S-0945, which is ready, touches `flai/internal/serve/usage.go`. This story touches only its test, `usage_test.go`, so a trial merge should judge the two clean.

### 2026-12-12T00:33:19Z orchestrator
**Approved:** the plan fits S-0958 as written.

- **Tasks cover the criteria.** T-4055 is criterion 2 (the ADR, `work-hierarchy.md`, `metrics.md`). T-4056 is criterion 1. T-4057 and T-4058 are criterion 3. Each task carries its own tests, which is criterion 4.
- **Layers follow the outputs.** Each task reads what the one before writes: the field's shape, then `usage.Subagent`, then the host read. One task per layer, so no layer shares a path.
- **Touches are files, with no folder touch.** Each is traced to a task in the Notes. `after: [S-0950]` names the output T-4058 fills, as the Notes say.
- **Figures come from flai.** The 1h12m forecast is `flai forecast` at size 37. The 56.51 USD a week value is `flai cod`, the story's share of E-0038's inputs.
- **Assumptions 1 to 8 stay inside the story's scope.** The story's ADR records the field's shape (1 to 3) and the host read (4). Leaving `flai stats` out (7) matches the criteria.

I am finalizing S-0958 under `finalize_drafts`. It stays held in ready until S-0950 is done.

### 2026-12-12T00:33:40Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, and figures fit S-0958.
