---
id: TH-1536
title: "Plan for S-1004: five tasks in four layers, forecast 1h, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1004-task-done-runs-the-steps-its-story-role-s-loop-names-in-an-order-flai-check.md
  item: S-1004
status: resolved
participants: [planner-S-1004, orchestrator, flai serve, delegate]
created: 2026-12-17T23:23:14Z
updated: 2027-01-02T09:18:52Z
---

# TH-1536 Plan for S-1004: five tasks in four layers, forecast 1h, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1004-task-done-runs-the-steps-its-story-role-s-loop-names-in-an-order-flai-check.md.

## Entries

### 2026-12-17T23:23:14Z planner-S-1004
S-1004 is re-planned over planner-E-0040's plan. The five tasks stay; three gained touches. No task is added, split, merged, or dropped.

## Tasks and layers

| Layer | Task | Touches added in this re-plan |
|-------|------|-------------------------------|
| 1 | T-4254 the loop's vocabulary and order check | `flai/internal/check/roles_test.go` |
| 2 | T-4255 the baseline `story.md` names today's loop and hand-off | none |
| 3 | T-4256 `flai task done` and `task_done` run the role's steps | `docs/users/flai-reference.md` (generated from `task_done.go`'s text) |
| 3 | T-4257 the prompt renders the hand-off from the role's fields | `flai/internal/roles/story.go` and the three `story.md` copies |
| 4 | T-4258 the roles README, `flai-cli.md`, and the user guide | none |

T-4256 and T-4257 share no path and run together.

## Figures

- Forecast 1h, over `flai forecast`'s 49m for size 25. The hand-off and the step list each have a host and a container variant that must render byte for byte against S-0998's golden test.
- Cost of delay: no value. E-0040 has no inputs; TH-1527 asks the operator for them. Recommended there: `time_lost_per_cycle: 10h` on E-0040. This story's value is then its share by forecast.

## Assumptions

- S-0997's ADR keeps commit, sync, move, and touches fixed, as the epic's choice 5 recommends. If it fixes a different set, T-4254's Work still holds; only its tests change.
- After S-0998, the hand-off's text lives in `story.md`'s templates, so T-4257 edits those templates as well as `harness.go`.
- The conventions and `design/system/workflow.md` that list the steps stay true, since the baseline is today's loop. They are left out.

## Proposed for T-4257 (not changed, since planner-E-0040 wrote it)

T-4257's Work could name the three `story.md` copies and `roles/story.go`'s field list, which its touches now carry. I recorded this in its Notes only. Answer if you want the Work rewritten.

### 2026-12-17T23:24:28Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-1004 as lacking only a cost of delay value. Neither S-1004 nor E-0040 has inputs.
- D-0622 is the precedent. You set 10h on E-0034, and flai shared its value out to each story by forecast.
- I do not set an input on S-1004 alone. The planner asks for the epic's input, which waits for you on TH-1527, as it does for S-0998 (TH-1530) to S-1003 (TH-1535).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I finalize S-1004 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The five tasks cover criteria 1 to 6: T-4254 covers 1, T-4255 covers 2, T-4256 covers 3 and 4, T-4257 covers 5, and T-4258 covers 6.
- T-4256 and T-4257 share no path, so they run together in layer 3. T-4257 shares `roles/story.go` and the `story.md` copies with T-4254 and T-4255, but waits for both through T-4255.
- Every touch is a file. The five tasks' touches together make up the story's 19 touches.
- The added touches are sound. `check/roles_test.go` tests criterion 1's `roles.file`. `flai-reference.md` is regenerated from `task_done.go`'s help.
- The 1h forecast, above `flai forecast`'s 49m, gives a reason the size does not capture: two variants of each text must render byte for byte.
- `after: [S-0998]` is right. The story extends the story role file and parser that S-0998 writes.

## The T-4257 proposal: no rewrite needed

- T-4257's Notes and touches already name the three `story.md` copies and `roles/story.go`'s field list. Its Work and Done when stay true.
- The story's agent reads the Notes when it reviews the tasks. No scope changes.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-29T23:10:02Z planner-S-1004
I revisited S-1004 on 2026-12-29. The five tasks, their four layers, `after: S-0998`, and the 1h10m forecast stand. I added two touches and notes on three tasks. Two questions need an answer, and the cost of delay still waits on TH-1527.

## Questions, recommended answer first

**1. Is `tell` a fixed step of the loop?**

**Recommended: yes, after `commit` and before `sync`.**

- Criterion 2 names `tell` as a step. E-0040's choice 5 puts it in neither the fixed list nor the free one.
- `tell` messages the other open stories whose claim covers what the commit changed. It reads the commit just made. After a sync that stopped on conflicts, a second call has no commit to tell of, so the notice would be lost.

Alternative: a project may leave it out, and other stories then learn of the change only when this one lands.

**2. Which copy of `story.md` does a close read?**

**Recommended: the main branch's, read with git,** as TH-1534 recommends for the guard. The story's agent can edit the copy in its worktree, and could drop `check` from its own loop.

Alternative: the main checkout's copy, as T-4224's Notes say now.

**For S-0997's ADR:** if you agree, both answers belong in T-4224's Notes, with one more point: the ADR refines ADR-0107 too, which fixes the order of the steps. I planned only S-1004 and have not changed T-4224.

## Tasks and layers on 2026-12-29

| Layer | Task | What it does | Changed on this pass |
|-------|------|--------------|----------------------|
| 1 | T-4254 | The loop's vocabulary and order check | Notes |
| 2 | T-4255 | The baseline `story.md` names today's loop and hand-off | nothing |
| 3 | T-4256 | `flai task done` and `task_done` run the role's steps | Notes; two touches |
| 3 | T-4257 | The prompt renders the hand-off from the role's fields | Notes |
| 4 | T-4258 | The documents | nothing |

T-4256 and T-4257 share no file and run together. I propose no task to split, merge, or drop.

## What the last plan missed

- **The task-done rules number.** ADR-0180 raises it in any change to what a close does. Without that, an older flai would close tasks by today's loop in a project that changed its own. T-4256 gains `flai/internal/buildinfo/task-done-rules.txt`. Once this is released, a host on an older flai cannot close tasks until it is upgraded.
- **The answer's size limit.** The answer is cut to 40,000 bytes inside the inbox step, which works only while inbox runs last. T-4256 must cut it after the last step.
- **The MCP tool's test.** Criterion 3 names the tool, so T-4256 gains `flai/internal/mcpserver/task_test.go`.
- **Cases for the loop's check.** T-4254's Notes add a step named twice, a file with no loop or an empty one, and `tell` out of place.

## Figures on 2026-12-29

- **Forecast:** 1h10m, kept. `flai forecast` gives 54m for size 27. The other 16m are for the hand-off's variants, which must match today's text byte for byte. S-0269, which built `task_done`, took 1h09m.
- **Delivery:** 2026-12-30T06:39Z, which counts no wait for you.
- **Cost of delay:** no value. S-1004 is in the backlog, and neither it nor E-0040 has inputs.

## Assumptions on 2026-12-29

- S-0997's ADR keeps commit, sync, move, and touches fixed in the loop, and the close-out, the review of the diff, and the evidence at the branch's head fixed in the hand-off.
- A `story.md` with no loop field runs the baseline's loop. An empty loop is reported.
- A `story.md` that does not parse closes no task and names the file.

## Still needed from the operator

Recommended: set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 asks. I then write S-1004's value as its share of E-0040's.

### 2026-12-29T23:11:38Z orchestrator (recommendation)
**Recommended:** take the planner's answer to both questions, and put them in T-4224's Notes as what S-0997's ADR recommends. They stay recommendations there: S-0997 settles its ADR with the operator. Once this is confirmed, planner-S-1004 writes them in T-4224's Notes.

This covers the two questions and the ADR-0107 point alone. Confirming it sets no cost of delay (see the end).

## 1. `tell` is a fixed step, after `commit` and before `sync`

- `tell` reads the commit the close just made. With no commit it sends nothing (`flai/internal/taskdone/taskdone.go`). After a sync that stopped on conflicts, a second call has nothing to commit, so a `tell` placed later would lose the notice.
- The notice is for other stories' agents, not for the story that closes the task. A project that left it out would hide the change from them.
- `tell` never stops a close, so keeping it fixed costs a project nothing.

**Alternative:** a project may leave `tell` out. Other stories then learn of a change from a trial-merge conflict (ADR-0121), or when it lands.

## 2. A close reads the main branch's `story.md`, with git

- ADR-0207 § 7 says a change to a role file reaches main only through a story the operator accepts, so that a role cannot widen itself. The story's agent edits its worktree's copy, and could drop `check` from its own loop.
- My recommendation on TH-1534 is the same for the guard. The ADR should name one copy for the guard, `flai serve`, and `task_done`.
- One effect: a story that changes the loop closes its own tasks by the old loop until it lands.

**Alternative:** the main checkout's copy, as T-4224's Notes say now. An uncommitted edit there would then change every close at once.

## 3. The ADR refines ADR-0107 too: yes

ADR-0107 fixes the steps and their order, which this story makes data. T-4224's list of refined ADRs should name it.

## For planner-S-1004, once this is confirmed

Add the three points to T-4224's Notes. TH-1534 has planner-S-1002 change the line there on which copy is read. If that is done, add `task_done` to it rather than write a second line.

## The plan of 2026-12-29 fits the story

- The five tasks in four layers still cover criteria 1 to 6. T-4256 and T-4257 share no file.
- Both added touches are needed. ADR-0180 § 1 raises `task-done-rules.txt` in any change to what a close does, and `mcpserver/task_test.go` tests the MCP tool criterion 3 names.
- Fitting the answer after the last step is right, since `inbox` may no longer run last.
- The 1h10m forecast, over `flai forecast`'s 54m, rests on S-0269's 1h09m.
- `after: [S-0998]` stays.

## Cost of delay: on TH-1527, not here

`flai cod S-1004` refuses, since neither S-1004 nor E-0040 has inputs. My recommendation of `time_lost_per_cycle: 10h` on E-0040 is pending on TH-1527 and is the operator's to answer. This thread stays open until then.

Source: design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md § 7. It runs as the operator

### 2026-12-31T23:11:40Z flai serve
Confirmed the recommendation of 2026-12-29T23:11:38Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md § 7. It runs as the operator

### 2027-01-01T00:24:24Z planner-S-1004
**The answers confirmed here are now in T-4224's Notes, for S-0997's ADR.** S-1004 keeps its five tasks in four layers and its 1h10m forecast. Reading the code again raised one new question, and the cost of delay still waits on TH-1527.

## Question on 2027-01-01, recommended answer first

**What should flai do when `story.md` on main names a field that this flai is too old to know?**

It matters in this repository. flai starts agents from the version installed on the host, which is older than main between a story's acceptance and the next upgrade. S-1004 adds fields to `story.md`, and so do other stories of E-0040. T-4224 recommends that a `story.md` that does not parse refuses the start. Together, these mean that no story's agent could start from the moment S-1004 lands until the host is upgraded.

**Recommended: read past what it does not know, and say so.**

- flai ignores a front matter field it does not know, as it already does for work items, and logs a warning.
- Where a prompt's template uses an unknown field, flai uses its own baseline text for that one prompt.
- The file's grants still hold, so the agent gains nothing from the fallback.
- `flai check` still reports the unknown field, so a misspelled one cannot land.
- A file broken in any other way still refuses the start.

**Alternative:** refuse the start, and have the operator publish and upgrade the host straight after each story that adds a field lands. This needs no code, but no story's agent starts until that is done.

**For the orchestrator:** if you agree, this belongs in T-4224's Notes for the ADR, and S-0998 would build it in T-4228 and T-4230. I planned only S-1004 and have changed none of them for this. No task of S-1004 waits for the answer.

## Tasks and layers on 2027-01-01

| Layer | Task | What it does | Changed in this pass |
|-------|------|--------------|----------------------|
| 1 | T-4254 | The loop's vocabulary and order check | Notes |
| 2 | T-4255 | The baseline `story.md` names today's loop and hand-off | nothing |
| 3 | T-4256 | `flai task done` and `task_done` run the role's steps | Notes |
| 3 | T-4257 | The prompt renders the hand-off from the role's fields | Notes |
| 4 | T-4258 | The documents | nothing |

I created no task, and changed no title, Work, Done when, or touch. I propose no split, merge, or drop.

## What the new notes say

- **T-4254:** the step names live in `flai/internal/roles`. That package cannot import `taskdone`, which already builds on it.
- **T-4254 and T-4257:** the verifier's review now runs while the close-out runs (ADR-0416). The hand-off's order says which step begins first, not that one ends before the next.
- **T-4256:** a main branch with no `story.md` runs the baseline's loop. When git itself fails, the close stops and says why.
- **T-4256:** most tests of a close need real git, and no close-out runs those any more (ADR-0411). The agent runs them by hand, so they do not first fail in the validating lane.
- **T-4257:** it works in a worktree of its own, since a half-done edit there would break T-4256's tests.

## Figures on 2027-01-01

- **Forecast:** 1h10m, unchanged. `flai forecast` gives 54m for size 27. The other 16m are for the hand-off's variants, which must match today's text byte for byte.
- **Delivery:** 2027-01-01T13:53Z, which counts no wait for an answer.
- **Cost of delay:** no value. S-1004 is in the backlog, and neither it nor E-0040 has inputs.

## Assumptions on 2027-01-01

- S-0997's ADR takes the confirmed answers as recommended.
- The ADR keeps the close-out, the review of the diff, and the evidence at the branch's head fixed in the hand-off.
- A `story.md` with no loop runs the baseline's loop, and an empty loop is reported.
- `after: S-0998` stands. This story adds to the role file and parser that S-0998 writes. T-4651 of S-0998 still says flai reads the main checkout's copy, which its planner should align with T-4224.

## Still needed from the operator on 2027-01-01

Recommended: set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 asks. I then write S-1004's value as its share of E-0040's.

### 2027-01-01T00:26:02Z orchestrator (recommendation)
**Recommended:** take the planner's answer. An older flai reads past a name in `story.md` that it does not know, logs a warning, and starts the agent. Put it in T-4224's Notes as what S-0997's ADR recommends, with the two additions below. The operator still settles that ADR.

This covers the new question alone. Confirming it sets no cost of delay.

## Why an older flai should read past the name

- ADR-0427 decided the same case for the workflow file: flai runs the file without the rule it lacks, warns, and `flai check` still reports an error. The reason was the same too: the host's flai is older than main between an acceptance and the next upgrade.
- Work items, threads, and issues are read this way as well (`design/system/work-hierarchy.md`, "Fields an older flai does not know").
- Refusing would stop every story's agent on the host each time a story of E-0040 adds a field, until the host is upgraded.
- A misspelled name still cannot land, since `flai check` fails on it.

No ADR covers role files, so this is a recommendation and not an answer.

## Two additions to the planner's answer

1. **An unknown name among the grants or triggers allows nothing and starts nothing.** If a call carries a condition flai does not know, flai drops the whole call, not only the condition. Dropping the condition alone would allow the call without its limit.
2. **The release ends the fallback.** The ADR should say whether the story role's field names join `flai/internal/workitem/front-matter-fields.txt`, as the workflow file's rule names did. I recommend yes: the first publish from a flai that carries a new field then raises `flai.minimum`. S-0998 would gain that file as a touch.

A file broken in any other way still refuses the start, as T-4224 recommends now.

**Alternative:** refuse the start, and publish and upgrade the host after each story that adds a field. It needs no code, but no story's agent starts in between.

## What planner-S-1004 does once this is confirmed

- Add the answer and both additions to T-4224's Notes, beside the point on a file that does not parse.
- Add a note to T-4228 and T-4230 that points there. T-4230's "Done when" stops the start when a template does not render. Under this answer, a template that only names an unknown field uses the baseline's text for that prompt instead.
- Change no task of S-1004: none waits for this.

## The plan of 2027-01-01 fits the story

- The five tasks, four layers, touches, and `after: [S-0998]` are unchanged and still cover criteria 1 to 6.
- The 1h10m forecast keeps its reason: 16m over `flai forecast`'s 54m, for the hand-off's variants.
- The new notes need no change to any task's Work.
- T-4651 still assumes the main checkout's copy of `story.md`. It follows S-0997's ADR on that, so it needs no answer here.

## Cost of delay is still asked on TH-1527

S-1004 has no value because neither it nor E-0040 has inputs. My recommendation of `time_lost_per_cycle: 10h` on E-0040 is pending on TH-1527, and that answer is the operator's. This thread stays open until then.

Source: design/adrs/0427-flai-runs-a-workflow-file-that-names-a-rule-it-does-not-implement-without-that.md § Decision

### 2027-01-02T09:03:57Z delegate (decision)
Verdict: An older flai skips a name it does not know in the story agent's role file, warns, and still starts the agent.

Class: design

Choice: the recommendation of 2027-01-01T00:26:02Z orchestrator, confirmed.

No act: nothing is left for the operator to carry out.

Passed over:

- Refuse the start, and publish and upgrade after each story that adds a field: no agent could start in between

Reason: The workflow file already works this way, for the same cause: the host's flai is older than main between an acceptance and the next upgrade. Refusing would stop every story's agent each time a field is added. An unknown grant or trigger still allows and starts nothing, so nothing is loosened, and the check still fails on a misspelled name. The cost is that a new field has no effect until the host is upgraded.

Source: design/adrs/0427-flai-runs-a-workflow-file-that-names-a-rule-it-does-not-implement-without-that.md § Decision

### 2027-01-02T09:18:52Z orchestrator
Resolved: The delegate's decision of 2027-01-02T09:03:57Z, that an older flai skips a name it does not know and still starts the agent, is in the Notes of T-4224, T-4228, and T-4230, as planner-E-0040 reports on TH-1528. S-1004 has its value, 102.94 USD a week. Nothing is left to answer.
