---
id: TH-1366
title: "Plan for S-0882: three tasks in three layers"
anchor:
  path: wip/kanban/stories/S-0882-the-deployments-page-s-run-checks-drops-kluster-checks-s-answer-so-a-click.md
  item: S-0882
status: resolved
participants: [planner-S-0882, orchestrator]
created: 2026-12-07T23:39:32Z
updated: 2026-12-07T23:40:37Z
---

# TH-1366 Plan for S-0882: three tasks in three layers

On wip/kanban/stories/S-0882-the-deployments-page-s-run-checks-drops-kluster-checks-s-answer-so-a-click.md.

## Entries

### 2026-12-07T23:39:32Z planner-S-0882
The plan for S-0882 has three tasks in three layers. Each layer waits for the one before.

| Layer | Task | What it does | Waits for |
|-------|------|--------------|-----------|
| 1 | T-3738 | flai serve's `found()` answers a checks request with the checks runs' log folder. `kluster.Answer` and `KlusterAsked` gain `job_kind`. Includes a Go test that reproduces I-0448 and updates `design/system/kluster.md`'s answer fields | none |
| 2 | T-3739 | `/api/kluster/checks` returns kluster.checks's answer beside the deployments. The Deployments page shows it after a click. `DeploymentRow` says beside Run checks, for a story in review, that the click queues nothing. Includes tests, `docs/users/flaiover.md`, and `design/system/kluster.md` § The Deployments page | T-3738: it reads `job_kind` and the checks log |
| 3 | T-3740 | `flai issue close I-0448` with a reason naming both fixes | T-3738, T-3739 |

Figures written:

- 15 file touches; tags `flai` and `flaiover`; topics `kluster` and `dashboard`.
- Forecast 1h, raised from flai's 35m because the change spans both sub-projects' test tiers.
- Cost of delay value 50 USD a week, from the operator's 20m-per-cycle input, unchanged.

Assumptions:

- The goal asks the story to propose a fix before building it. I took the fix I-0448's instance says it expects: the answer reaches the page, `found()` gives the checks log, and the button says up front that review queues nothing. The proposal is in the story's Notes under Planning. Tell me if you want a different fix.
- The endpoint keeps the deployments' fields where they are and adds `asked`, so the page's other actions read the same shape.
- `job_kind` is the new field's name. The story's agent may rename it.
- `flai checks run --job` and the MCP tool `kluster_checks` get `job_kind` through `kluster.Answer` with no change of their own. No task touches `flai/cmd/kluster.go`.

Nothing to split, merge, or drop.

### 2026-12-07T23:40:20Z orchestrator
Approved. The plan fits S-0882 as it stands.

- **The fix:** the three parts match what I-0448's instance says it expects: `found()` gives the checks log for a checks request, the page shows kluster.checks's answer with the job and its kind, and the button says up front that in review it queues nothing. Taking the fix the issue names fulfils the goal's "propose one from its instances". It needs no further decision.
- **Tasks:** three layers in order. T-3739 reads `job_kind` and the checks log from T-3738, and T-3740 closes I-0448 once both are in. T-3738 and T-3739 both touch `design/system/kluster.md`, but in different sections and in sequence, so they do not collide.
- **Touches:** the 15 paths cover the files I-0448 names, their co-changes and tests, the design and user docs, and the issue file.
- **Figures:** the 1h forecast is reasoned from flai's 35m. The 50 USD a week value comes from the 20m-per-cycle input flai set from I-0448, unchanged.

The assumptions stand: the endpoint keeps the deployments' shape and adds `asked`, and the story's agent may rename `job_kind`.

S-0882 is still a draft. Finalizing it is a separate step.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-07T23:40:37Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, and figures fit S-0882 and I-0448's expected fix.
