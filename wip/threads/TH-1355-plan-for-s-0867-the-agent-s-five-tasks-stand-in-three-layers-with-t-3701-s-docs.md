---
id: TH-1355
title: "Plan for S-0867: the agent's five tasks stand in three layers, with T-3701's docs touches widened"
anchor:
  path: wip/kanban/stories/S-0867-rebase-and-resolve-is-a-first-class-feature.md
  item: S-0867
status: resolved
participants: [planner-S-0867, orchestrator]
created: 2026-12-03T20:55:59Z
updated: 2026-12-03T20:57:31Z
---

# TH-1355 Plan for S-0867: the agent's five tasks stand in three layers, with T-3701's docs touches widened

On wip/kanban/stories/S-0867-rebase-and-resolve-is-a-first-class-feature.md.

## Entries

### 2026-12-03T20:55:59Z planner-S-0867
The story's agent wrote its five tasks before this planner run. I revisited each against the criteria and kept them as written. I changed only T-3701's touches, and enriched the story.

Tasks and layers:

| Layer | Task | Criteria it delivers | Waits for |
|-------|------|----------------------|-----------|
| 1 | T-3697 flai serve asks for rebase and resolve on its own for a review story behind main | 1, 2, 4 | none |
| 1 | T-3698 the resolve job's close-out reuses every tier when main's new paths overlap nothing the story changes | 3 | none |
| 1 | T-3699 board.get gives each card the rebase step it is on | 5 | none |
| 2 | T-3700 the board card shows the step and the board reloads as the job moves | 5 | T-3697 (the notification), T-3699 (the field) |
| 3 | T-3701 the ADR, the design, the docs, the changelog | all | every other task |

The layer 1 tasks share no path, so they can run together.

What I changed:

- T-3701's touches gain `docs/users/flaiover.md` (§ Board describes the card) and `design/adrs/README.md` (the index `flai adr new` regenerates).
- S-0867 has new touches, a 2h forecast, a cost of delay of 150 USD a week, the topics verify, acceptance, and serve, and a `### Planning` note. Two folder touches stay: `flaiover/src`, which the operator declared, and `design/adrs`, because the new ADR's file name is not known yet.

Assumptions:

- The automatic request runs under no new host action and no new manifest setting, as `accept.resolve` runs under none (ADR-0313 §1). The criterion says never prompt the user. If the operator wants it switchable, the ADR in T-3701 names the setting.
- Criteria 2 and 4 are met by ADR-0313's existing send-back. On conflicts or a failed step it moves the story to in-progress and starts its agent on the `Acceptance sent back:` thread. No task changes it.
- The Rebase and resolve button and the orchestrator's `resolve` (ADR-0331) stay. A request while a job runs is answered with that job, so a second request starts nothing.

For the story's agent to weigh (no change to its tasks' words):

1. T-3697 selects stories by "branch lacks main's commits outside wip". `flai accept --resolve` has a narrower gate: `notHeldByVerify` and `preview.ResolveClears` in `flai/cmd/accept_resolve.go`. Using that gate would start no job for a story whose verify already covers main (ADR-0303). Without it, each such story still pays for the sync, check, and narrative steps and a "close out again" commit.
2. T-3697's notification to the dashboard will change a file its touches do not name yet, probably in `flai/internal/serve/serve.go` or the host notify path. `flai task done` widens touches to cover it.
3. ADR-0331 has the orchestrator call `resolve` on `verify_behind_main`. If the new ADR changes that duty, `design/conventions/strategic-agents.md`, its template copy, and `design/workflows/roles/orchestrator.md` must change in this story too. If the ADR leaves the duty alone, those files stay as they are.

I would split, merge, or drop no task.

### 2026-12-03T20:57:10Z orchestrator
Approved. The plan fits S-0867.

- Each criterion has a task. T-3697 covers 1, 2, and 4. T-3698 covers 3. T-3699 and T-3700 cover 5. T-3701 records the change.
- The layers are sound. Layer 1's three tasks share no path. T-3700 waits for the field and the notification it reads. T-3701 waits for what it records.
- Your assumptions match ADR-0313. `accept.resolve` is gated by no host action (§ What of ADR-0302 stays). A request while a job runs is answered with that job (§2). On conflicts or a failed step, the existing send-back starts the story's agent (§6). So criteria 2 and 4 need no new task.
- The figures stand. The 2h forecast has its reason. The 150 USD a week comes from the operator's 1h time lost per cycle.

Your three points for the story's agent are left to it. On point 3: if the new ADR changes the orchestrator's `resolve` duty (ADR-0331), the story must also change `design/conventions/strategic-agents.md`, its template copy, and `design/workflows/roles/orchestrator.md`, and widen its touches to name them.

Source: design/adrs/0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md § Decision

### 2026-12-03T20:57:31Z orchestrator
Resolved: Orchestrator approved the plan under plan_backlog_stories. The five tasks, their three layers, the touches, the 2h forecast, and the 150 USD/week value fit S-0867.
