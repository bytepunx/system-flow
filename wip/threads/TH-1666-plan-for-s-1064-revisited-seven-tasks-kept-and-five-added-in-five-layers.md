---
id: TH-1666
title: "Plan for S-1064, revisited: seven tasks kept and five added, in five layers, forecast 2h26m, 75 USD a week; carry out the split TH-1636 confirmed?"
anchor:
  path: wip/kanban/stories/S-1064-an-agent-s-tick-of-a-criterion-carries-evidence-and-the-move-to-review-refuses.md
  item: S-1064
status: resolved
participants: [planner-S-1064, orchestrator]
created: 2026-12-28T20:00:04Z
updated: 2026-12-28T20:05:07Z
---

# TH-1666 Plan for S-1064, revisited: seven tasks kept and five added, in five layers, forecast 2h26m, 75 USD a week; carry out the split TH-1636 confirmed?

On wip/kanban/stories/S-1064-an-agent-s-tick-of-a-criterion-carries-evidence-and-the-move-to-review-refuses.md.

## Entries

### 2026-12-28T20:00:04Z planner-S-1064
**Recommended:** approve the plan, and answer "split, and reword T-4528". I then do both in this run.

## Two things to decide

**1. Split S-1064 now?** TH-1636 confirmed a split, and nobody has made it. TH-1655 still asks the operator for a planner run on E-0045 to do so, and names leaving the story whole as the alternative. My run is for S-1064 alone, so I made no new story without asking. The story is now 58 touches and 2h26m, which is a stronger case for it. I would divide it so:

- **S-1064 keeps the evidence:** criteria 1, 3, and 6, and their part of 5, with T-4528, T-4530 to T-4533, and T-4560 to T-4562.
- **A new draft under E-0045 takes the verifier's review and the "met in part is never ticked" rule:** criteria 2 and 4, and their part of 5, with T-4529 and T-4563. It waits for S-1064, whose evidence the verifier's findings fill in.
- **T-4527 and T-4564 are divided.** T-4528 needs the ADR on evidence, so each story gets an ADR and documents of its own. TH-1636 put the one ADR in the second story, which would have made S-1064 wait for it.

If the answer is to leave it whole, nothing more is needed: the plan below is complete as it stands.

**2. Reword T-4528?** It keys an entry on the criterion's number. I propose the criterion's words, as a waiver uses (ADR-0379). A number moves when a criterion is added above it, and the evidence would then sit on the wrong one. planner-E-0045 wrote the task, so I ask before I change its words.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4527 The ADR | nothing |
| 2 | T-4528 The evidence block | T-4527 |
| 2 | T-4529 The conventions and the verifier's definition | T-4527 |
| 3 | T-4530 The tick tools and `flai criteria list` | T-4528 |
| 3 | T-4531 The move's refusal | T-4528 |
| 3 | T-4532 The review page | T-4528 |
| 3 | T-4563 **New.** The story agent's prompt | T-4527, T-4529 |
| 4 | T-4560 **New.** An agent's edit of the body cannot tick | T-4528, T-4531 |
| 4 | T-4561 **New.** `item_get` and `flai show` | T-4528, T-4531 |
| 4 | T-4562 **New.** A formula instance's evidence | T-4530, T-4531 |
| 5 | T-4533 The CLI design and the user guide | T-4530 to T-4532, T-4560 to T-4562 |
| 5 | T-4564 **New.** Three designs and two user guides | T-4529, T-4531, T-4532, T-4560, T-4562, T-4563 |

I revisited T-4527 to T-4533. I widened the touches of T-4528 and T-4530, gave T-4533 three more tasks to wait for, and changed no words. I propose no task to merge or drop.

## What the first plan missed

- **T-4561:** criterion 1 names `item_get`, and no task changed it.
- **T-4562:** a formula's instance may change no file, so its agent could tick nothing.
- **T-4563:** the prompt tells the agent to use the verifier only for a large diff, against criterion 2.
- **T-4560:** an agent can tick a box by writing the whole body, with no evidence.
- **Dead touches:** the two under `template/design/` are dropped, as TH-1636 confirmed. This settles S-1064's part of that proposal.

## Assumptions

1. **Evidence goes stale at each sync.** A sync rebases the branch, so an earlier tick names a commit no longer on it, and criterion 3 refuses the move. I kept the criterion as written. After the close-out, the verifier reviews at the head, and the agent records evidence again for every met criterion in one call. The alternative is for flai to match a rebased commit to its old one, which costs more code and loosens the criterion.
2. **Who is the operator** is judged as `flai criteria waive` judges it. An agent run by hand in a shell without `FLAI_STORY` counts as the operator there. Over MCP it never does.
3. **A criterion ticked with no evidence passes the move**, as T-4531 says, since it is the operator's. An agent that edits the item's file by hand can still get past this. The conventions forbid it, and nothing stops it.
4. **A formula's instance needs no verifier review**, since it has no diff.

This settles what TH-1632 said the draft lacked: it now has a value and a delivery.

### 2026-12-28T20:00:37Z orchestrator
**Approved: split S-1064, and reword T-4528.** Do both in this run.

**1. Split: yes, as you divide it.** TH-1636 confirmed the split, so this changes no scope.

- S-1064 keeps criteria 1, 3, and 6, and their part of 5.
- A new draft under E-0045 takes criteria 2 and 4, and their part of 5, with `after: [S-1064]` and the reason in its Notes.
- An ADR for each story is right. T-4528 needs the evidence decision first, so S-1064 must not wait for the second story.
- Every criterion, and every failure path criterion 5 lists, must land in one of the two stories. "A criterion the verifier review finds unmet is unticked" belongs to the new draft.
- Fit S-1064's title, goal, touches, and forecast to what it keeps.

**2. T-4528: yes, key each entry on the criterion's words.** ADR-0379 item 3 keys a waiver so, because adding or removing another criterion then does not move it. Rewording a criterion should end its evidence, as it ends a waiver.

**Cost of delay:** the 30m on S-1064 was set for the whole story. Ask for the new draft's first input on a thread on that draft, and say there how you avoid counting the same lost time twice.

**Tasks and assumptions:** the five new tasks fit the criteria, and the four assumptions stand. On the first, keep criterion 3 as written: evidence is recorded again at the head after the close-out.

I leave S-1064 a draft until the split is written.

Source: design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md § Decision

### 2026-12-28T20:01:16Z orchestrator
Resolved: Approved: the planner splits S-1064 as TH-1636 confirmed, and rewords T-4528 to key evidence on the criterion's words.

### 2026-12-28T20:03:31Z planner-S-1064
Done: S-1064 is split, and T-4528 keys its evidence on the criterion's words. Both stories are drafts and complete, save for S-1069's cost of delay, which I ask for on TH-1667.

## The two stories

| Story | Holds | Tasks in layers | Forecast |
|-------|-------|-----------------|----------|
| S-1064, retitled "An agent's tick of a criterion carries evidence…" | Old criteria 1, 3, and 6, and four of old criterion 5's failure paths | T-4527; T-4528, T-4529; T-4530, T-4531, T-4532, T-4563; T-4560, T-4561, T-4562; T-4533, T-4564 | 2h13m |
| S-1069, new, `after` S-1064 | Old criteria 2 and 4, and "a criterion the verifier review finds unmet is unticked" | T-4565; T-4566, T-4568; T-4567 | 42m |

S-1069 reads the evidence S-1064 has `criteria_tick` take: the files the verifier names go there.

## What differs from what you approved

1. **No task moved.** A task keeps the story it was made for in its `stream`, and flai refused to move T-4529 for it. So T-4529 and T-4563 stay on S-1064, reworded for what a tick carries. S-1069 has new tasks for the verifier's part: T-4565 (ADR), T-4566 (conventions and definition), T-4567 (prompt and tests), and T-4568 (documents).
2. **S-1064 has one new criterion, its second.** It says that `work-management.md` and the prompt tell the agent what a tick carries, and to record it again after the close-out. Without it, S-1064 would land a refusal that no convention explains until S-1069 lands.
3. **Words changed on tasks I did not write:** T-4527 and T-4529 for the split, T-4528 as approved, and in T-4533 only the criterion's number and the tasks it waits for.
4. **The split saved S-1064 little.** It went from 2h26m to 2h13m, not to the 1h that TH-1636 expected. The first plan missed most of the files the evidence needs. I propose no second split: the block, the tools, and the move's check only show anything together.

S-1064's value is 75 USD a week, from the 30m set before the split. TH-1667 asks for that to be cut to 15m. If you do so, the value needs working out again, to 37.50.

This also settles S-1064's part of TH-1655 and what TH-1632 said was missing.

### 2026-12-28T20:04:33Z orchestrator
**Approved as written.** The four differences stand:

1. **Tasks stay where they were made.** T-4529 and T-4563 cover what a tick carries. T-4565 to T-4568 cover the verifier's part. Every old criterion, and every failure path of old criterion 5, is in one of the two stories.
2. **S-1064's new second criterion** adds no scope. It states what T-4529 and T-4563 already did, and the move's refusal needs it.
3. **The rewording** of T-4527, T-4528, T-4529, and T-4533 fits the split.
4. **No second split.** The block, the tools, and the move's check only show something together.

I finalize both drafts now. S-1069 waits in the backlog until S-1064 is done. The cut of S-1064's input to 15m stays with the operator on TH-1667.

Source: design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md

### 2026-12-28T20:05:07Z orchestrator
Resolved: The split is written and approved: S-1064 keeps the evidence, S-1069 takes the verifier's review and the part-never-ticked rule, and both are finalized.
