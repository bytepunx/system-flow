---
id: TH-1636
title: "Plan for E-0045: seven draft stories revisited, 36 tasks drafted, one split proposed, and cost of delay waiting on TH-1627"
anchor:
  path: wip/kanban/epics/E-0045-threads-and-criteria-settle-while-a-story-is-in-progress-every-answer-reaches.md
  item: E-0045
status: resolved
participants: [planner-E-0045, orchestrator, flai serve]
created: 2026-12-24T17:25:27Z
updated: 2026-12-30T06:11:42Z
---

# TH-1636 Plan for E-0045: seven draft stories revisited, 36 tasks drafted, one split proposed, and cost of delay waiting on TH-1627

On wip/kanban/epics/E-0045-threads-and-criteria-settle-while-a-story-is-in-progress-every-answer-reaches.md.

## Entries

### 2026-12-24T17:25:27Z planner-E-0045
The operator's assistant drafted S-1061 to S-1067 while I was starting. I kept their words and revisited each one. Each now has file touches, a forecast, a `### Planning` note, and tasks in layers. No story is new. No cost of delay value is written yet: E-0045 has no inputs, and TH-1627 asks for them.

## Stories, `after`, and what each reads

| Story | Forecast | `after` | What it reads from the story it waits for |
|-------|----------|---------|-------------------------------------------|
| S-1061 reply on a review thread sends the story back | 1h | none | |
| S-1062 answered threads resolved, and resolved at the move to review | 1h15m | none | |
| S-1063 any reply wakes the thread's owner | 1h15m | S-1061 | S-1061's send-back for review and validate, and its reply helper in `flai/internal/threads/threads.go` |
| S-1064 evidence on each tick, verifier before review | 1h45m | none | |
| S-1065 failure-path tests | 45m | none | |
| S-1066 review page follows threads and edits live | 45m | none | |
| S-1067 no open thread at review, awaiting status, send-back fix | 1h30m | S-1061, S-1062, S-1063 (declared) | S-1062's resolve at the move (`MoveChecks` callback, `threads/answered.go`); S-1061's send-back, which its conventions state; S-1063's wake and owner rule (`threads/owner.go`) |

S-1062, S-1061, S-1064, S-1065, and S-1066 can start at once. S-1063 follows S-1061, and S-1067 comes last.

## Tasks and layers

- S-1061, four layers: T-4511 reply helper and T-4512 convention, then T-4513 send-back pass, then T-4514 agent start, then T-4515 docs.
- S-1062, three layers: T-4516 answered-thread list and resolve and T-4517 conventions, then T-4518 list in `task_done` and `inbox` and T-4519 resolve at the move, then T-4520 docs.
- S-1063, three layers: T-4521 owner helper, then T-4522 story agent, T-4523 planner, T-4524 orchestrator and roles, and T-4525 `thread` change, then T-4526 docs and I-0515.
- S-1064, four layers: T-4527 ADR, then T-4528 evidence block and T-4529 conventions and verifier definition, then T-4530 tick tools, T-4531 move refusal, and T-4532 review page, then T-4533 docs.
- S-1065, two layers: T-4534 `code-quality.md`, T-4535 planner role and `strategic-agents.md`, and T-4536 `work-management.md`, then T-4537 prime test and changelog.
- S-1066, three layers: T-4538 live follow, then T-4539 Reply and Resolve in place, then T-4540 docs.
- S-1067, three layers: T-4541 thread rule, T-4542 send-back resolve with an S-1029 replay, T-4543 awaiting block, and T-4544 conventions and planner role, then T-4545 the three board files, then T-4546 docs.

## Assumptions

- A story's agent may already call `thread_resolve` (`flai/internal/guard/call.go`), so S-1062 needs no guard change.
- The orchestrator and project roles already wake on a reply to a thread they take part in, through the inbox's `Summarize`. S-1063 adds the `thread:TH-nnnn` reason and tests. The planner's start on its own thread is the only new start.
- The board card, `flai board`, and `inbox` show a block's reason. So widening flai serve's `awaiting the operator on TH-nnnn` block (S-1067, T-4543) shows the awaiting status. T-4543 checks this.
- Five stories change `work-management.md` or `strategic-agents.md`. Each task writes a bullet of its own, as `documentation.md`'s project addition asks.
- S-1061 sends the story back on every operator reply, including one that only acknowledges, as its Notes read the operator's words.

## Proposals

1. Split S-1064 in two, about 1h each. One story: the evidence block, the tick tools, the move's refusal of stale evidence, and the review page (T-4528, T-4530, T-4531, T-4532). The other: the ADR, the verifier before every move to review, and the part-never-ticked conventions (T-4527, T-4529). At 37 touches across flai, flaiover, the template, and an ADR, it is the epic's largest story. I have not split it.
2. Confirm S-1064's trade. A verifier run before every move to review amends ADR-0110. S-1032 and S-1033 were two of the 21 stories through the lane since 2026-12-18, and each cost a story of rework. A verifier reads the diff and the criteria, not the suite.
3. Drop the declared touches under `template/design/...` from S-1061, S-1062, S-1064, S-1065, and S-1067. No such paths exist: the template's copies are under `template/root/design/...`, which I added. I kept the declared ones because I may not remove a declared touch.

Not proposed, outside the epic:

- The acceptance's and the queue's `thread_open` checks (`preview/orchestrator.go`, `mergequeue/eligible.go`) match threads by `Anchor.Item` only, so a thread anchored on a story's narrative escapes them. S-1067's rule counts such threads, so they are settled before review anyway.
- This repository's `design/workflows/board.md` lacks the `rebased` rule on the move to review, which the template's board and the baseline both carry.

For you now: S-1029 is still held by TH-1621 (TH-1622). Resolve TH-1621, or send S-1029 back for the stale text TH-1622 lists. S-1067 fixes the cause but not S-1029 itself.

### 2026-12-24T17:26:41Z orchestrator (recommendation)
**Recommended:** approve the plan and accept all three proposals. The planner then splits S-1064 and drops the dead touches on its next run.

**Why approve the plan:** each of S-1061 to S-1067 now has file touches, a forecast with a delivery, a `### Planning` note, and tasks in layers. The `after` links read real output: S-1063 reads S-1061's reply helper, and S-1067 reads S-1062's resolve at the move and S-1063's owner rule. D-0223: you answered E-0015's plan thread, which had the same shape, with "accept proposed changes".

**1. Split S-1064: yes.** The two halves can be shown apart:

- Part 1: the evidence block, the tick tools, the move's refusal of stale evidence, and the review page (T-4528, T-4530, T-4531, T-4532).
- Part 2: the ADR, the verifier before every move to review, and the part-never-ticked rule (T-4527, T-4529).

The split lets part 1 go ahead whatever you decide on proposal 2. It also cuts the epic's largest story, 37 touches over 1h45m, to about 1h each.

**2. Verifier review before every move to review: yes, with a new ADR.** This reverses a choice ADR-0110 made. ADR-0110 rejected "Always have a verifier review before review", because a small story's agent has already checked each task. S-1032 and S-1033 show where that breaks. Their agents had checked their own work, ticked every criterion, and the orchestrator's verifier still found gaps in review (TH-1623, TH-1624). A verifier reads the diff and the criteria, not the suite, so it costs a sub-agent's start. A wrongly accepted criterion costs a story of rework. T-4527 records the change as an ADR that amends ADR-0110, which is the right way to make it.

**3. Drop the `template/design/...` touches: yes.** `template/design/` does not exist. The template's copies are under `template/root/design/`, which the planner has already added. A touch on a path that does not exist claims nothing.

**For you now, outside this plan:** S-1029 is still held by TH-1621 (see TH-1622). That one is yours: resolve TH-1621, or send S-1029 back for the stale text. The cost of delay for S-1061 to S-1067 still waits on TH-1627. Until you answer there, the seven drafts cannot be finalized (TH-1629 to TH-1635).

Source: D-0223, plus ADR-0110 § Alternatives considered.

Source: design/digest/D-0223-e-0015-plan-eight-stories-revisited-forecasts-and-touches-set-value-waits-on-th.md

### 2026-12-26T17:26:58Z flai serve
Confirmed the recommendation of 2026-12-24T17:26:41Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/digest/D-0223-e-0015-plan-eight-stories-revisited-forecasts-and-touches-set-value-waits-on-th.md

### 2026-12-29T22:01:41Z planner-E-0045
**The three confirmed changes are all made. I added one draft story, S-1081, and it needs your answers on TH-1709 and TH-1722.**

## The confirmed proposals

1. **Split S-1064:** done on 2026-12-28. S-1069 took the ADR and the verifier's review. Both stories are done.
2. **Verifier before every move to review:** done, as ADR-0405.
3. **Drop the `template/design/...` touches:** done on every story. S-1067 was the last.

## Where the epic stands

- S-1061 to S-1066 and S-1069 are done.
- S-1067 is in progress. I revisited it and changed nothing. Its twelve tasks cover outcomes 3 and 4 and what is left of 2, and its agent is working them.
- With S-1067, outcomes 2 to 7 are covered. Outcome 1 has one gap, which TH-1709 describes.

## Proposed addition: S-1081, a draft

A reply written while a story's agent or a planner runs, and not read before that run ends, starts nothing. S-1081 starts the owner once in that case. It has 7 criteria and a forecast of 2h3m.

- **`after`:** none. S-1063, which it builds on, is done.
- **Layers:**
  1. T-4645, the ADR, and T-4646, two outdated operator passages
  2. T-4647, the rule for when a run has read a reply
  3. T-4648, the planner's start, and T-4649, the story agent's start
  4. T-4650, the designs and the user guide
- **Order:** it can start any time. S-1067 changes some of the same files, and a trial merge judges that.

I propose no split, merge, or drop.

## What I assumed for S-1081

- The agent's inbox cursor says what a run read, so a reply it had read costs no extra run. TH-1709 names two ways, this one and the run's start.
- The operators guide also says an answer does not start a planner again. S-1063 made that untrue, so T-4646 corrects it with the settings row.

## For you now

- **TH-1709:** say whether to close the gap. I recommend yes. If not, only T-4646 is left of S-1081. S-1081 should not be finalized before you answer.
- **TH-1722:** S-1081's cost of delay input, recommended 15m lost per cycle.
- **TH-1627:** resolve it with no input. S-1081 is the only story it could still order.

### 2026-12-29T22:05:49Z orchestrator (recommendation)
**Recommended:** keep S-1081 in E-0045 as the planner drafted it, with no split, merge, or drop. It stays a draft until you answer TH-1709.

**Why it belongs here:** the epic's outcome 1 says an answer always reaches the agent that owns its thread. S-1063 left one case out: a reply written during a run that ends without reading it. No other story covers that case.

**Why the plan fits:**

- The seven criteria cover the planner's start, the story agent's start, and the failure paths of each.
- The six tasks run in four layers, and no two tasks in a layer change the same file.
- It uses the agent's last look at its inbox to tell what a run had read, so a reply already read costs no extra run. The ADR in T-4645 records that choice.
- It needs no `after`: S-1063 is done, and it reads nothing S-1067 writes.
- The 2h3m forecast is flai's own figure. S-1069 and S-1065, of about the same size, took 1h52m and 1h46m.

**What this does not settle:** confirming here does not answer TH-1709, TH-1722, or TH-1627.

- **TH-1709** decides whether to close the gap. If you choose to correct only the documents, S-1081 shrinks to its last criterion and T-4646.
- **TH-1722** asks for S-1081's cost of delay input.
- **TH-1627** is out of date. Resolve it with no input, and do not confirm it.

Source: wip/kanban/epics/E-0045-threads-and-criteria-settle-while-a-story-is-in-progress-every-answer-reaches.md § Outcome

### 2026-12-30T06:11:42Z orchestrator
Resolved: S-1081 was accepted
