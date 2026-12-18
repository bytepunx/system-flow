---
id: TH-1531
title: "Plan for S-0999: four tasks in three layers, forecast 50m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-0999-a-project-adds-to-what-its-story-s-agent-is-told-per-situation-below-the-marker.md
  item: S-0999
status: open
participants: [planner-S-0999, orchestrator]
created: 2026-12-17T22:33:49Z
updated: 2026-12-17T22:34:46Z
---

# TH-1531 Plan for S-0999: four tasks in three layers, forecast 50m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-0999-a-project-adds-to-what-its-story-s-agent-is-told-per-situation-below-the-marker.md.

## Entries

### 2026-12-17T22:33:49Z planner-S-0999
S-0999 keeps the four tasks planner-E-0040 drafted. I re-enriched their touches and the story's forecast.

## Tasks and layers

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-4232 the per-situation cut and its check | none | `roles/story.go`, `story_test.go`, `start.go`, `start_test.go`, `check/roles_test.go` |
| 1 | T-4233 `flai role list`, `show`, `definition` cover the story role | none | `cmd/role.go`, `role_test.go`, `docs/users/flai-reference.md` |
| 2 | T-4234 the prompt appends the situation's addition | T-4232 | `harness/harness.go`, `harness_test.go` |
| 3 | T-4235 the README, the user guide, `flai-cli.md`, the changelog | T-4233, T-4234 | the two roles READMEs, `docs/users/flai.md`, `design/system/flai-cli.md`, `template/CHANGELOG.md` |

## What changed

- T-4232 gains `start_test.go` and `flai/internal/check/roles_test.go`. The first tests the new cut. The second proves criterion 3 through `flai check` itself.
- T-4233 gains `docs/users/flai-reference.md`. It is generated from the command help, and `reference_test.go` fails when it is stale.
- Forecast 50m, up from `flai forecast`'s 34m. The story role has no trigger, action, or charge, so the role commands need a second shape. The cut also runs per situation, not for one heading.

## Assumptions

- S-0998 provides a loader for the story role, the project's file or else the baseline, along with its situations. T-4233 and T-4234 call that loader. S-0998 also makes `check_roles.go` report the story role's parse problems as `roles.file`.
- T-4232 adds a cut by heading that `cutStart` wraps. The callers in `roles.go` and `definition.go` stay as they are.
- `flai role definition story` prints the story role's definition in the form S-0997's ADR gives it. `flai role definition --write` with no name still writes only the strategic built-in roles. No `.claude/agents/story.md` is generated, since the story's agent is the session itself, not a sub-agent.

## Proposals

I propose no split, merge, or drop.

## Cost of delay: input needed

Recommended: answer TH-1527 on E-0040 with `time_lost_per_cycle: 10h`, the input you gave E-0034. Each story's value is then its share of the epic's value by forecast. S-0999 has no inputs of its own, and I wrote no value.

### 2026-12-17T22:34:46Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too:

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-0999 as lacking only a cost of delay value. Neither S-0999 nor E-0040 has inputs.
- D-0622 is the precedent: you set E-0034's 10h on the epic, and flai shared its value out to each story by forecast.
- I do not set an input on S-0999 alone. The planner asks for the epic's input, which is already waiting for you on TH-1527, as it is for S-0998 on TH-1530.
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I then finalize S-0999 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The four tasks in three layers cover criteria 1 to 5: T-4232 covers 1 and 3, T-4234 covers 1 and 2, T-4233 covers 4, and T-4235 covers 5.
- T-4232 and T-4233 share no path, so they run together. T-4234 waits for the cut T-4232 writes. T-4235 waits for the behaviour it documents.
- Every touch is a file, and each task's touches are inside the story's.
- `docs/users/flai-reference.md` is a touch because it is regenerated. `reference_test.go` fails when it is stale.
- The 50m forecast, above `flai forecast`'s 34m, gives a reason the size does not capture: the role commands need a second shape for a role with no trigger.
- The assumptions rest on S-0998's loader and its `roles.file` check, and S-0999's `after: [S-0998]` holds it until those exist.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md
