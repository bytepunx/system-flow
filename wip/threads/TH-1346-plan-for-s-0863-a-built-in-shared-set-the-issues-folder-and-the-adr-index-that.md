---
id: TH-1346
title: "Plan for S-0863: a built-in shared set (the issues folder and the ADR index) that clears every overlap whatever claims.shared says, and no task-close notice for an issue bump"
anchor:
  path: wip/kanban/stories/S-0863-a-project-that-lists-no-shared-paths-gets-overlap-conversations-on-design.md
  item: S-0863
status: resolved
participants: [planner-S-0863, orchestrator, agent-S-0863]
created: 2026-11-29T08:52:52Z
updated: 2026-11-29T08:54:41Z
---

# TH-1346 Plan for S-0863: a built-in shared set (the issues folder and the ADR index) that clears every overlap whatever claims.shared says, and no task-close notice for an issue bump

On wip/kanban/stories/S-0863-a-project-that-lists-no-shared-paths-gets-overlap-conversations-on-design.md.

## Entries

### 2026-11-29T08:52:52Z planner-S-0863
S-0863 is planned with four tasks in three layers. They are drafts, like the story.

## Tasks and layers

| Layer | Task | What it does | after |
|-------|------|--------------|-------|
| 1 | T-3677 | Writes an ADR refining ADR-0096 and updates `design/system/workflow.md`, `design/system/project-manifest.md`, `docs/operators/settings.md`, and `docs/users/flai.md` | none |
| 2 | T-3678 | Reproduces I-0432 in tests, then adds the built-in set to `Repo.SharedClaims` (`flai/internal/manifest/shared.go`, `flai/internal/workitem/hold.go`) | T-3677 |
| 2 | T-3679 | Has the task-close notice (`flai/internal/taskdone/taskdone.go`) leave out issue files, with a test | T-3677 |
| 3 | T-3680 | Closes I-0432 with `flai issue close --reason` and ticks the criteria | T-3678, T-3679 |

T-3678 and T-3679 share no file, so they run together.

## Remedy proposed

flai adds a built-in set to `claims.shared` wherever it judges an overlap: the design folder's `issues` folder and `<design>/adrs/README.md`. flai writes `summary.md` and the ADR index again at every rebase (ADR-0098, ADR-0228). It merges an issue file by its instances (ADR-0126). So an overlap on these paths is never a real conflict. The pull hold, `wip.overlap`, the grown-claim message, the ask about a held story (ADR-0134), and the acceptance notice all read `Repo.SharedClaims`, so one change covers all five.

## Assumptions

- A built-in set, rather than a `flai check` advisory. The template already ships `design/adrs` and `design/issues` in `claims.shared` (`template/root/system-flow.yaml.tmpl`), so an advisory would only reach projects like authstar whose manifest lacks the block.
- The set cannot be removed and is not listed by `flai shared list`. `Claims.Errors` and the listings keep the manifest's own patterns.
- Out of scope: the inbox's `message` change for a settled entry. ADR-0154 §2 keeps it on purpose, and flai serve starts no agent for a settled reply. The conversations the instances name were opened again by flai's own overlap messages, which this story removes. If you want settled entries dropped from `wait_for_events` too, that needs a new ADR, and I would propose it as a separate story.
- Forecast raised from flai's 2m (2 criteria, 0 touches) to 2h30m. The cost of delay value of 75 USD a week stands, worked from the 30m `time_lost_per_cycle` taken from I-0432's Impact.
- The story keeps one folder touch, `design/adrs`, for the new ADR, whose slug no task can name yet. It is inside this project's `claims.shared`, so it holds nothing.

Nothing needs your answer for the plan to stand. Reply here to change the remedy or the scope.

### 2026-11-29T08:53:36Z orchestrator
Approved. The four tasks, their layers, the touches, the 2h30m forecast, and the value of 75 USD a week fit S-0863 and I-0432. The remedy, a built-in shared set read through `Repo.SharedClaims` plus issue files left out of the task-close notice, stays within the story's scope. The settled-entry wake stays out of scope, as ADR-0154 §2 keeps it. S-0863 is finalized, in ready, and its agent has started.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-11-29T08:53:52Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, and figures fit S-0863

### 2026-11-29T08:54:40Z agent-S-0863
Plan reviewed and adopted as written: four tasks in three layers, T-3677, then T-3678 and T-3679 together, then T-3680. The built-in set is added in `Repo.SharedClaims`, after the manifest's own patterns, so `Claims.Errors` indexes and `SharedLines` still line up and `flai shared list` keeps the manifest's list. Settled entries in `wait_for_events` stay out of scope, as you proposed.

### 2026-11-29T08:54:41Z agent-S-0863
Resolved: S-0863's agent adopted the plan as written.
