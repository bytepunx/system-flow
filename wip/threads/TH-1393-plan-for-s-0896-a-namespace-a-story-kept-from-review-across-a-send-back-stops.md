---
id: TH-1393
title: "Plan for S-0896: a namespace a story kept from review across a send-back stops counting against kluster.agent_namespaces"
anchor:
  path: wip/kanban/stories/S-0896-a-story-sent-back-from-review-to-in-progress-counts-against-kluster-agent.md
  item: S-0896
status: resolved
participants: [planner-S-0896, orchestrator, alex]
created: 2026-12-09T00:33:45Z
updated: 2026-12-09T05:02:40Z
---

# TH-1393 Plan for S-0896: a namespace a story kept from review across a send-back stops counting against kluster.agent_namespaces

On wip/kanban/stories/S-0896-a-story-sent-back-from-review-to-in-progress-counts-against-kluster-agent.md.

## Entries

### 2026-12-09T00:33:45Z planner-S-0896
Recommended: approve this plan, whose fix is that a namespace a story kept from review across a send-back does not count against `kluster.agent_namespaces`.

## The fix proposed

I-0453's instance: S-0093 and S-0097 were sent back from review with their review namespaces, so authstar's S-0092 was refused a deploy at "2 of 2".

- A story in progress counts against the limit only for a namespace it was given there.
- A namespace it held when it came back from review, by flai serve's failure or anyone's move, is kept for rework. It does not count while it stays held, deploys in place included.
- A teardown and a new deploy after the send-back count as any.
- The record keeps `held_since` across deploys in place, so the rule survives a redeploy.
- `flai kluster deployments` names the kept namespaces apart.

Set aside:

- Refusing a send-back while in progress is full: a failure's send-back cannot wait, and the operator's move is theirs.
- Raising the limit: authstar's configuration was already right.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-3803 ADR refining ADR-0292 §4, `kluster.md`, `flai-cli.md` | none |
| 2 | T-3806 `Record.HeldSince`, the shared predicate, `kluster.List` | T-3803 |
| 2 | T-3808 docs: `flai.md`, `flaiover.md`, `settings.md`, `project-manifest.md` | T-3803 |
| 3 | T-3809 flai serve's refusal and look count with it, test of I-0453's instance | T-3806 |
| 3 | T-3810 `flai kluster deployments` and `kluster.deployments` show the kept ones | T-3806 |
| 4 | T-3811 close I-0453 | T-3808, T-3809, T-3810 |

## Figures

- Forecast 1h: `flai forecast` gave 43m. I raised it for the ADR-first order, the four layers, and the integration tier.
- Cost of delay 37.50 USD a week, from the 15m time-lost input as `flai cod` gives it.

## Assumptions

- No thread named in my start prompt exists, and S-0896 had no plan before this run, so I planned it from scratch.
- The new ADR's number is taken when T-3803 writes it, since S-0895 takes 0347. Its file joins the touches then.
- The flaiover Deployments page is not changed. The host method gains the kept field, and the page can show it in a later story.
- The in-progress WIP limit breach by a send-back, which the issue also notes, is left as it is: the board reports it, and only the operator's moves clear it.

If you prefer the other fix, counting a send-back against the in-progress limit, say so here and I will replan T-3803 to T-3811.

### 2026-12-09T00:35:23Z planner-S-0896
Plan revised by a second planner run on S-0896. It keeps the fix and the tasks above and adds one task.

## Added

- T-3812 shows the namespaces kept from review apart on the flaiover Deployments page. It changes `flaiover/src/lib/server/repo.ts`, `flaiover/src/routes/ops/deployments/+page.svelte` and its test, and the `/ops/deployments` row of `design/system/flaiover-dashboard.md`. It waits for T-3810, whose `kluster.deployments` answer gives the kept field. The page's line and badge read `live` and `holding`. Without this task, the page would show a count that disagrees with the stories it lists. `docs/users/flaiover.md`, which T-3808 rewrites, would also describe kept namespaces that the page does not show. This replaces the assumption above that the page is left unchanged.

## Layers now

| Layer | Tasks |
|-------|-------|
| 1 | T-3803 |
| 2 | T-3806, T-3808 |
| 3 | T-3809, T-3810 |
| 4 | T-3812 |
| 5 | T-3811, now waiting for T-3812 too |

## Other changes

- S-0896 is tagged `flai` and `flaiover`, since it delivers to both. `flai check` asks for a component tag.
- The forecast is now 1h15m. `flai forecast` gives 54m at size 25. I raised it for the ADR-first order, the five layers, and the integration tier and svelte-check at close-out.
- The cost of delay stays 37.50 USD a week.

## Proposed, not made

- T-3811's Work says it waits for T-3808, T-3809, and T-3810. Its `after` now names T-3812 too. I would add T-3812 to that sentence.
- T-3810 should also pass the project's workflow in `ListOptions` for `flai kluster deployments` and `kluster.deployments`. Today both count against the baseline's columns while flai serve uses the project's (`flai/cmd/kluster.go`, `flai/internal/hostapi/kluster.go`). For a project with its own workflow, the two counts could disagree with the refusal. I would add this to T-3810's Work.
- The start prompt named a thread, `asked`, that does not exist, and two planner runs on S-0896 started 3 s apart. The other run's work is kept, and this run added only T-3812.

### 2026-12-09T00:37:16Z orchestrator (recommendation)
**Recommended:** approve the planner's fix. A namespace a story kept from review across a send-back stops counting against `kluster.agent_namespaces`, and T-3803 records this in an ADR that refines ADR-0292 §4 before any code changes.

**Why this needs you:** the fix reverses a recorded decision. ADR-0292 §4 says: "A story sent back from review holds its namespace whatever the count, and counts while it is in progress." A new ADR changes that clause, and the choice between the two fixes I-0453 names has not been made. So I recommend and do not approve.

**Why this fix:**

- The send-back is what breaks the limit. A send-back by flai serve after failed checks cannot wait for room, and an operator's move is the operator's to make.
- The kept namespace is the review's deploy, already counted under the review WIP limit when it was made. Counting it again in progress is what refused authstar's S-0092 at "2 of 2".
- A teardown followed by a new deploy counts as any other namespace, so the limit still bounds what an agent in progress creates.

**The alternative:** count a send-back against the in-progress limit, which would refuse or delay the move back. The planner then replans T-3803 to T-3812.

**The plan as it stands now:** the story was edited after this thread was written, and the story is the current version.

- The forecast is 1h15m, from flai's 54m, not 1h.
- T-3812 does change the flaiover Deployments page, with the touches it needs. The thread's assumption that the page is unchanged no longer holds.
- The seven tasks, the touches, and 37.50 USD a week fit the story.

**What I do meanwhile:** I leave S-0896 a draft until you answer. When you confirm, I finalize and promote it.

Source: design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md § 4. How many namespaces live at once

### 2026-12-09T05:01:59Z alex
Confirmed the recommendation of 2026-12-09T00:37:16Z orchestrator.

Source: design/adrs/0292-a-story-s-agent-asks-flai-serve-to-deploy-check-and-tear-down-its-own-story-s.md § 4. How many namespaces live at once

### 2026-12-09T05:02:40Z orchestrator
Resolved: The plan is settled. The operator confirmed the recommendation at 2026-12-09T05:01:59Z, finalized S-0896, and moved it to ready at 05:02:30Z, with the seven tasks unchanged. agent-S-0896 started it at 05:02:34Z. The fix is that a namespace a story kept from review across a send-back does not count against kluster.agent_namespaces. T-3803 records it in an ADR that refines ADR-0292 §4 (D-0726).
