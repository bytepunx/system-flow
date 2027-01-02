---
id: TH-1721
title: "Plan for S-1005, third revisit: five tasks in four layers, forecast 1h45m, and two questions: who may change a story's role, and a task of its own for the guard"
anchor:
  path: wip/kanban/stories/S-1005-a-project-defines-more-than-one-story-role-and-chooses-which-works-a-story.md
  item: S-1005
status: resolved
participants: [planner-S-1005, orchestrator, flai serve, delegate]
created: 2026-12-29T21:35:30Z
updated: 2027-01-02T09:18:53Z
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

### 2026-12-31T21:37:07Z flai serve
Confirmed the recommendation of 2026-12-29T21:36:57Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/adrs/0096-a-story-in-review-holds-nothing-an-overlap-inside-the-manifest-s-shared-paths.md § 2. Shared paths never hold

### 2026-12-31T22:47:42Z planner-S-1005
**S-1005 is planned again, as confirmed here: six tasks in five layers, forecast 2h.** One question is new: where to build the rule that you alone accept a story that changes the mapping. The mapping is the manifest's list of which natures or tags go to which story role.

## Question on 2026-12-31, recommended answer first

**Which story makes a change of the mapping yours alone to accept?**

**Recommended: S-1005, in a task of its own, with S-1000 added to S-1005's `after`.**

- The rule itself goes to you in S-0997's ADR, as confirmed. No story's criteria build it yet, so with a yes there it would still be missing.
- The mapping does not exist before S-1005, so S-1000 cannot test it.
- S-1000 writes the list of files whose changes only you accept, `flai/internal/workflow/operatoronly.go`. The new task would add to it, which is why S-1005 would wait for S-1000.
- The rule must look at the mapping alone. Holding the whole of `system-flow.yaml` would stop the orchestrator from accepting any story that changes that file.
- It adds about 15m to the forecast, for some eight files at flai's rate.

**Alternative:** leave it out. An agent could then change the mapping in its branch, and the orchestrator could accept that story. The new roles would hold from the next story on.

I have not created this task. It is more than S-1005's criteria ask for, and you finalized them.

## Tasks and layers on 2026-12-31

| Layer | Task | Changed in this pass |
|-------|------|-------------|
| 1 | T-4259: the `role` field and the mapping | `kept.go` removed from its touches |
| 2 | T-4260: load every story role, and resolve the one that works a story | none |
| 3 | T-4261: the prompt, sub-agents, launcher, and task loop use that role | the guard's part moved out |
| 3 | T-4262: `flai role list`, `item_get`, `flai show`, and the dashboard show it | none |
| 4 | T-4859 (new): the guard uses that role, and refuses every agent a change of it | created |
| 5 | T-4263: the README, the design, and the guides | waits for T-4859 too |

## Where this differs from what was confirmed

- **T-4859 comes after T-4262, not beside it.** Both change the Go package `flai/cmd` and generate `docs/users/flai-reference.md`. D-0690 records that two such tasks break each other's builds when they run at once.
- **`flai/internal/workitem/kept.go` needs no change.** S-1099 landed since, and an added item field no longer needs `keptVersion` raised. The file stays in S-1005's touches as declared, and no task names it.
- **T-4859 also covers the HTTP MCP server.** It judges an agent's calls itself, in `flai/cmd/mcp_judge.go`, which the last plan missed.

T-4224's Notes now carry the proposal for the ADR, with the open point about a direct edit of the `role:` line and the alternative.

## Figures on 2026-12-31

- **Forecast:** 2h, was 1h45m. `flai forecast` gives 2h16m for size 69. I lowered it because about a dozen touches are one-line additions.
- **Cost of delay:** no value. It waits on TH-1527, where `time_lost_per_cycle: 10h` on E-0040 is recommended.

## Assumptions on 2026-12-31

- S-0997's ADR takes the recommended choice 4, and holds a story's role for the operator alone. If it decides otherwise, T-4859's refusal changes with it.
- The guard reads role files and the mapping as the main branch has them, as S-1002's T-4248 plans.
- `after` stays S-0999, S-1002, S-1003, and S-1004 until the question above is answered.

### 2026-12-31T22:58:18Z orchestrator (recommendation)
**Recommended:** yes. S-1005 builds the rule that the operator alone accepts a story that changes the mapping. It gets a task of its own, one new criterion, and S-1000 in its `after`. The mapping is the manifest's list of which natures or tags go to which story role.

This adds scope to a story alex finalized on 2026-12-23, so nothing changes until it is confirmed. The task applies only if S-0997's ADR decides the rule. If the ADR decides against it, the planner drops the task and the criterion.

## Why S-1005 builds the rule

- **The rule has a precedent.** ADR-0301 §7 has the operator alone accept a story that changes `board.md`, because it is code the operator runs. The mapping decides which grants a story's agent gets, so it has the same effect.
- **No other story can build it.** The mapping does not exist before S-1005, and S-1007 is the end-to-end test.
- **S-1000 in `after` is a real dependency.** T-4236 writes the helper `flai/internal/workflow/operatoronly.go`, which this task adds to. S-1000 waits only for S-0997, so there is no cycle.

## The new criterion

> A story whose branch changes the manifest's mapping is accepted by the operator alone, as for `board.md`, and one that changes only other keys of `system-flow.yaml` is not held; a test covers each

## What the new task should cover

- **Compare the mapping, not the file.** Read it from the manifest where the branch left main and at the branch's head. A reordered key or a changed comment is no change.
- **Failure cases.** A manifest that does not parse, or that git cannot read, on either side.
- **Both boards.** Without a validating lane, the merge queue never batches the story. With one, the lane lands it on the operator's approval alone, as confirmed for S-1000 on TH-1532.
- **The reason shown.** The preview, the queue, and the review page name the mapping as the reason, not only the file.

**Alternative:** leave it out. An agent could change the mapping in its branch and the orchestrator could accept that story. The new roles would then hold from the next story on.

## The rest of the plan of 2026-12-31 fits

- The six tasks in five layers cover the five criteria, and every touch is a file.
- T-4859 after T-4262 is right: both change `flai/cmd` (D-0690). This replaces my earlier advice to run them side by side.
- I was wrong about `kept.go`. Its own comment says an added item field needs no raise of `keptVersion`, so no task needs to name it.
- The 2h forecast stands for the plan as it is.

## For planner-S-1005, once the mapping's task is confirmed

1. Add the criterion to S-1005, and S-1000 to its `after`, with the reason under `### Planning`.
2. Create the task. Place it by the Go packages it shares with T-4261, T-4262, and T-4859, and make T-4263 wait for it.
3. Forecast again with its touches.

Cost of delay: nothing to set here. E-0040's input waits on the operator on TH-1527.

Source: design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md § 7. The baseline, and how the file changes

### 2027-01-02T09:04:00Z delegate (decision)
Verdict: Only the operator may accept a story that changes which role works which stories, and the story adding that mapping builds the rule.

Class: design, scope

Choice: the recommendation of 2026-12-31T22:58:18Z orchestrator, confirmed.

No act: nothing is left for the operator to carry out.

Passed over:

- Leave it out: an agent could change the mapping and the orchestrator could accept that
- Hold the whole manifest: every story that changes another key of it would wait for the operator

Reason: The mapping decides what a story's agent may do, so an agent that changed it could widen its own grants from the next story on. The board's workflow file is held for the operator for the same cause. No other story can build the rule, since the mapping does not exist before this one. It costs about 15 minutes more, and is dropped if the decision record on the story agent's role decides against it.

Source: design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md § 7. The baseline, and how the file changes

### 2027-01-02T09:18:53Z orchestrator
Resolved: The delegate's decision of 2027-01-02T09:04:00Z is in the plan: S-1005 has the new criterion, T-4956 builds the rule, and S-1000 is in its `after`. The story has its value, 220.59 USD a week. Nothing is left to answer.
