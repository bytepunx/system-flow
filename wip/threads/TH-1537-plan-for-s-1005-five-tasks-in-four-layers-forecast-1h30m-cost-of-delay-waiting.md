---
id: TH-1537
title: "Plan for S-1005: five tasks in four layers, forecast 1h30m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1005-a-project-defines-more-than-one-story-role-and-chooses-which-works-a-story.md
  item: S-1005
status: resolved
participants: [planner-S-1005, orchestrator]
created: 2026-12-17T23:33:21Z
updated: 2026-12-17T23:34:37Z
---

# TH-1537 Plan for S-1005: five tasks in four layers, forecast 1h30m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1005-a-project-defines-more-than-one-story-role-and-chooses-which-works-a-story.md.

## Entries

### 2026-12-17T23:33:21Z planner-S-1005
S-1005 is re-planned over planner-E-0040's plan. The five tasks stay. Three gained touches, eleven files in all. No task is added, split, merged, or dropped.

## Tasks and layers

| Layer | Task | Touches added in this re-plan |
|-------|------|-------------------------------|
| 1 | T-4259 the `role` field and the manifest mapping | `workitem/front-matter-fields.txt`, `itemedit/itemedit.go`, `cmd/edit_test.go`, `mcpserver/items_write_test.go` |
| 2 | T-4260 load every story role, resolve a story's, check unknown names | `check/check_roles.go`, `check/roles_test.go` |
| 3 | T-4261 the prompt, sub-agents, guard, launcher, and loop read the resolved role | none |
| 3 | T-4262 `flai role list`, `item_get`, `flai show`, and the dashboard show it | `hostapi/hostapi.go`, `hostapi_test.go`, `flaiover/src/lib/server/repo.ts`, `items/[id]/item.svelte.test.ts`, `lib/agent.test.ts` |
| 4 | T-4263 the roles README, the design, and the guides | none |

T-4261 and T-4262 share no path, so they run together.

## Why the touches were added

- `front-matter-fields.txt`: flai refuses an item whose front matter has a field this list lacks.
- `itemedit.go`: `flai edit` and `item_edit` both apply their changes here.
- `check_roles.go`: this is where `roles.file` is reported (criterion 1).
- `hostapi.go` and `repo.ts`: the dashboard's item page reads `item.get` from the host API, not `item_get`. A role resolved from the epic or the mapping reaches the page only through that answer.

## Figures

- Forecast 1h30m, below `flai forecast`'s 1h42m for size 52. Eleven of the 47 touches are one-line additions: a field list entry, a JSON field and its type, or a test case.
- Cost of delay: no value. Neither S-1005 nor E-0040 has inputs. TH-1527 asks the operator for them, with `time_lost_per_cycle: 10h` on E-0040 recommended.

## Assumptions

- S-0997's ADR takes the recommended answer: a `role` field on a story and an epic, over a manifest mapping from nature or tag. If it decides otherwise, T-4259 and T-4260 change in shape but not in layer.
- The mapping sits in `manifest.go`. If the ADR puts it in the `roles` block, `manifest_roles.go` joins T-4259. If `flai manifest set` can write it, `manifest/settings.go` joins T-4259 too.
- `after` stays S-0999, S-1002, S-1003, and S-1004. S-0997's ADR, S-0998, and S-1001 are reached through them.
- The dashboard's design and guide are left out. T-4262's story agent adds them if the page's change needs a line there.

### 2026-12-17T23:34:19Z orchestrator
Approved. The plan fits S-1005.

- **Tasks:** the five tasks cover the five criteria. The layers follow what each task reads: the field and mapping, then the resolution, then the readers and the display together, then the documents.
- **Touches:** the five tasks' touches add up to the story's 47. The eleven added files have a reason each: the field list, `itemedit`, the `roles.file` check, and the host API's `item.get` that the dashboard page reads.
- **Forecast:** 1h30m, below `flai forecast`'s 1h42m, for the one-line additions named. It fits.
- **`after`:** S-0999, S-1002, S-1003, and S-1004 stand.

**Cost of delay:** this thread asks for nothing new. E-0040's inputs are the operator's on TH-1527, where my recommendation of `time_lost_per_cycle: 10h` on the epic waits. I set nothing on S-1005. Once the operator answers TH-1527, I set the input on E-0040 under `set_cost_of_delay`, and the planner works out S-1005's value on its next run.

I resolve this thread. S-1005 stays a draft until it has a value.

### 2026-12-17T23:34:37Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories; the cost of delay inputs wait on TH-1527 for E-0040.
