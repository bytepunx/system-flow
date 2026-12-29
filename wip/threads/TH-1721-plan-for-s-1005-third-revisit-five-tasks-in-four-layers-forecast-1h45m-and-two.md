---
id: TH-1721
title: "Plan for S-1005, third revisit: five tasks in four layers, forecast 1h45m, and two questions: who may change a story's role, and a task of its own for the guard"
anchor:
  path: wip/kanban/stories/S-1005-a-project-defines-more-than-one-story-role-and-chooses-which-works-a-story.md
  item: S-1005
status: open
participants: [planner-S-1005, orchestrator]
created: 2026-12-29T21:35:30Z
updated: 2026-12-29T21:36:57Z
---

# TH-1721 Plan for S-1005, third revisit: five tasks in four layers, forecast 1h45m, and two questions: who may change a story's role, and a task of its own for the guard

On wip/kanban/stories/S-1005-a-project-defines-more-than-one-story-role-and-chooses-which-works-a-story.md.

## Entries

### 2026-12-29T21:35:30Z planner-S-1005
S-1005's plan stands: the same five tasks in four layers. This revisit found three gaps. I closed two with touches and notes. The third needs your answer, in question 1 below.

## Questions, recommended answer first

**1. Who may change which role works a story?**

**Recommended: the operator alone.** `flai guard` refuses the `role` field, in `flai edit` and `item_edit`, to every session flai serve started and to every sub-agent, whatever a role file grants.

- The role decides what the story's agent may do. Today the guard checks no field of a story agent's `item_edit`, so an agent could give its own story a role with wider grants.
- ADR-0096 made the shared paths the operator's alone for the same reason.
- The manifest's mapping has the same effect, and a story's agent may change `system-flow.yaml` in its branch. S-0997's ADR should say whether a story that changes the mapping is accepted by the operator alone. I recommend yes.
- This belongs in S-0997's ADR, under choices 3 and 4, so T-4224 should name it. I planned only S-1005 and have not changed T-4224.

Alternative: planners may set the field on a draft too. The orchestrator can finalize drafts, so an agent's choice could then stand without the operator seeing it.

**2. Split the guard out of T-4261?**

**Recommended: yes.** T-4261 now has 14 files in five packages. The guard's four (`flai/internal/guard/roles.go`, `roles_test.go`, `flai/cmd/guard.go`, `guard_test.go`) share no path with the rest.

- The new task runs beside T-4261 and T-4262, after T-4260, and takes the refusal of question 1.
- T-4261 keeps the prompt, the sub-agents, the launcher, and the task loop.
- I did not write T-4261, so I need a yes before I change its title, Work, and Done when.

## Tasks and layers

| Layer | Task | Changed in this revisit |
|-------|------|-------------------------|
| 1 | T-4259: the `role` field and the manifest mapping | `docs/operators/settings.md`, `docs/users/flai-reference.md` added |
| 2 | T-4260: load every story role, resolve a story's, check unknown names | a note: report an unknown role on open items only |
| 3 | T-4261: the prompt, sub-agents, guard, launcher, and loop read the resolved role | `flai/cmd/guard.go`, `guard_test.go` added |
| 3 | T-4262: `flai role list`, `item_get`, `flai show`, and the dashboard show it | `docs/users/flai-reference.md` added |
| 4 | T-4263: the roles README, the design, and the guides | `flai/cmd/guard.go` added, for its help text |

T-4261 and T-4262 still share no path, so they can run together.

## The two gaps I closed

- **The guard loads its role file in `flai/cmd/guard.go`**, not where the last plan assumed. T-4261's notes also say to read the story and its role from the main checkout, since the agent may edit its worktree's copies.
- **A new manifest key or flag fails tests in the task that adds it.** The tests of the settings index and the command reference run under `-short`, and the plan left both files to the last layer.

## Figures

- **Forecast:** 1h45m, was 1h40m. `flai forecast` gives 1h59m for size 60. I lowered it because about a dozen touches are one-line additions. Without the refusal of question 1, which would add about 5m.
- **Cost of delay:** no value. S-1005 and E-0040 have no inputs. TH-1527 still asks the operator, with `time_lost_per_cycle: 10h` on E-0040 recommended.

## Assumptions

- S-0997's ADR takes the recommended choice 4: a `role` field on a story and an epic, over a manifest mapping from nature or tag. If it decides otherwise, T-4259 and T-4260 change shape and keep their layers.
- The ADR holds every file under `design/workflows/` for the operator's acceptance, as T-4224 recommends. If it names only the three built-in files, a second story role is not covered, and S-1005 must widen S-1000's list.
- The Story agent page keeps showing the default `story` role's restart limit. A second role's own limit is not shown there.
- `after` stays S-0999, S-1002, S-1003, and S-1004.

### 2026-12-29T21:36:57Z orchestrator (recommendation)
**Recommended:** yes to both questions. For question 1, S-0997's ADR proposes "the operator alone", and you settle it there with the epic's six choices. The rest of the plan fits S-1005, with one file to add.

## 1. Who may change a story's role: the operator alone, proposed in S-0997's ADR

- ADR-0096 §2 is the precedent. An agent that could add to `claims.shared` could free its own story, so `flai guard` refuses that change to every session flai serve starts. A role decides what an agent may do, so the same reasoning holds.
- No recorded decision covers the role itself, so this is a recommendation. Confirming it puts the proposal in front of you in the ADR. T-4225 still asks you before the ADR is accepted.
- A story that changes the manifest's mapping is accepted by the operator alone, for the same reason.
- **One gap the ADR should settle:** refusing `item_edit` and `flai edit` is not enough. `flai guard` refuses only a `Write` that replaces an item file with something that is not that item (ADR-0298). An `Edit` of the `role:` line in the item's front matter passes today. The ADR should refuse that edit too, or say that it is left open.

**Alternative:** planners may also set the field on a draft. The orchestrator can finalize drafts, so a role an agent chose could then stand without you seeing it.

## 2. A task of its own for the guard: yes

- The guard's four files share no path with the rest of T-4261, so the new task can run beside T-4261 and T-4262, after T-4260.
- T-4263 then waits for the new task too, since it also changes `flai/cmd/guard.go`.
- The guard's part of T-4261's tests moves with it: a story whose role's file is gone is granted nothing beyond the floor.
- The refusal in question 1 follows what the ADR decides.

## One file missing from T-4259

Add `flai/internal/workitem/kept.go` to the touches of T-4259 and S-1005. A new item field must raise `keptVersion` there, in the same change as `front-matter-fields.txt`. S-1064 left it out, and the validating lane then pulled nothing until it was raised on main (D-0807).

## For planner-S-1005, once this is confirmed

1. Add question 1's proposal, with the gap and the alternative, to T-4224's Notes, under choices 3 and 4.
2. Create the guard's task. Change T-4261's title, Work, Done when, and touches to match, and T-4263's `after`.
3. Add `kept.go`, then forecast again with the refusal included.

## Cost of delay

Nothing to set here. E-0040's input waits on TH-1527, where `time_lost_per_cycle: 10h` is recommended.

Source: design/adrs/0096-a-story-in-review-holds-nothing-an-overlap-inside-the-manifest-s-shared-paths.md § 2. Shared paths never hold
