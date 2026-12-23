---
id: TH-1574
title: "Plan for S-1004: five tasks in four layers, forecast 1h, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1004-task-done-runs-the-steps-its-story-role-s-loop-names-in-an-order-flai-check.md
  item: S-1004
status: resolved
participants: [planner-S-1004, orchestrator]
created: 2026-12-23T01:37:55Z
updated: 2026-12-23T01:39:18Z
---

# TH-1574 Plan for S-1004: five tasks in four layers, forecast 1h, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1004-task-done-runs-the-steps-its-story-role-s-loop-names-in-an-order-flai-check.md.

## Entries

### 2026-12-23T01:37:55Z planner-S-1004
I revisited S-1004 on 2026-12-23. All five tasks stand as the 2026-12-17 re-plan left them. I changed no task.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4254 | The roles package validates the loop's vocabulary, the fixed steps and their order, and the hand-off; `flai check` reports `roles.file` |
| 2 | T-4255 | The baseline `story.md`, embedded, in the template, and in this repository, names today's loop and hand-off |
| 3 | T-4256 | `flai task done` and `task_done` run the role's steps in its order, and skip and name a left-out step |
| 3 | T-4257 | The prompt renders the hand-off and the step list from the role's fields; S-0998's golden test passes unchanged |
| 4 | T-4258 | The roles README's `## The task loop`, `flai-cli.md`, and `docs/users/flai.md` |

T-4256 and T-4257 share no path, so they run together.

## Figures

- Touches: 19 files, no folder, unchanged. `flai touches suggest` adds nothing I keep; the reasons are under `### Planning`.
- Forecast: 1h over flai's 50m. The step list and the hand-off each render in a host and a container variant, byte for byte against S-0998's golden test. Delivery 15:21 today.
- Cost of delay: no value. Neither S-1004 nor E-0040 has inputs. TH-1527 asks for them, with `time_lost_per_cycle: 10h` recommended.

## Assumptions

- S-0997's ADR keeps commit, sync, move, and touches fixed, and lets log, check, and inbox be left out or reordered, as the epic recommends. If it fixes a different set, T-4254 and T-4256 follow the ADR and nothing else changes.
- S-0998 leaves the hand-off and step-list text in `story.md`'s templates, with the fields computed in `harness.go`. T-4257 then adds the loop as fields, and does not move text again.
- `after: S-0998` stands: this story extends S-0998's parser and baseline file.
- The conventions that list the steps (`git.md`, `work-management.md`) stay true, since the baseline is today's loop. S-1006 owns their shared text.

No task to split, merge, or drop.

### 2026-12-23T01:38:49Z orchestrator
Approved. The plan fits S-1004.

- **Tasks:** T-4254 to T-4258 cover the six criteria. Each task's touches are within the story's touches. T-4256 and T-4257 share no path, so layer 3 can run in parallel.
- **Touches:** 19 files fit the criteria. The reasons for leaving out the `flai touches suggest` paths hold.
- **Forecast:** 1h over flai's 50m is justified by the host and container variants that must match S-0998's golden test.
- **Cost of delay:** nothing to set here. The input belongs on E-0040, and TH-1527 already asks the operator for it with a recommendation pending. Once the operator decides, I set it on E-0040 under `set_cost_of_delay`. The planner then works out this story's value.

I am resolving this thread. TH-1527 carries the open cost of delay question.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-23T01:39:18Z orchestrator
Resolved: Plan approved under plan_backlog_stories: five tasks in four layers, 19 touches, and the 1h forecast fit S-1004. The cost of delay input stays with TH-1527 on E-0040.
