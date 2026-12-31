---
id: TH-1778
title: "Plan for S-1100: four tasks in three layers, forecast 1h9m, 112.50 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1100-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md
  item: S-1100
status: resolved
participants: [planner-S-1100, orchestrator, alex]
created: 2026-12-30T13:29:46Z
updated: 2026-12-31T04:43:52Z
---

# TH-1778 Plan for S-1100: four tasks in three layers, forecast 1h9m, 112.50 USD a week, and one solution to confirm

On wip/kanban/stories/S-1100-confirming-the-orchestrator-s-allow-recommendation-on-a-permission-thread.md.

## Entries

### 2026-12-30T13:29:46Z planner-S-1100
S-1100 is planned as four tasks in three layers. I-0571 names two remedies and settles neither, so the plan proposes one. It changes what counts as your permission for a protected write, so please confirm it.

## 1. Confirm the solution

**Recommended:** your confirmation of a recommendation on a permission thread is your answer, and the recommendation's first word decides which.

1. Confirming one that begins with `allow` lets the write through. Confirming one that begins with `refuse` refuses it, with the recommendation's words as the reason.
2. flai refuses to write a recommendation on a permission thread that begins with neither word. This is needed: the one you confirmed on TH-1687 began "Recommended for alex: reply `allow`", so reading its first word alone would still have refused the write.
3. A confirmation of any other recommendation, such as one an older flai wrote, is no answer. The thread stays open, and a plain `allow` on it still works.
4. Only an owner's confirmation counts. `flai serve`'s confirmation after `confirm_after` never does. A recommendation that appears only inside the file content the agent wants to write never does either.
5. An ADR records this, refining ADR-0097 and ADR-0090.

**Alternative:** offer no confirm action on a permission thread. I recommend against it. You would still type `allow` each time, and a recommendation you cannot confirm would be left on the thread.

## 2. Decide on I-0597

I-0597 is the same function with another cause: a bare `Resolved.` entry from you is read as a refusal, even when your `allow` follows it. It has no story.

**Recommended:** leave it out of S-1100. It needs a decision of its own: what resolving a permission thread with no words means. If you would rather have both fixed here, say so and say whether a bare resolve is no answer. I then add a criterion and a task.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4745: the ADR, the rule for a recommendation, and the lookup of a confirmed one | none |
| 2 | T-4746: `permission_prompt` takes the confirmation, with a test that reproduces TH-1687 | T-4745 |
| 3 | T-4747: the guides and the design | T-4746 |
| 3 | T-4748: I-0571 is closed | T-4746 |

T-4747 and T-4748 share no file and can run together.

## Figures

- **Forecast: 1h9m**, flai's figure unchanged.
- **Cost of delay: 112.50 USD a week**, flai's figure unchanged, from the 45m a cycle I-0571 records.

## Assumptions

- **Your plain replies are read as today.** Only a confirmation is read differently.
- **The orchestrator learns the rule from the thread.** The request's text states it, and flai's refusal repeats it, so no convention or role file changes.
- **One extra ask at the upgrade.** The request's text changes, so a write still waiting on an older flai's thread asks once more on a new thread.

I propose no task to split, merge, or drop. S-1100 is a draft until it is finalized.

### 2026-12-30T13:31:26Z orchestrator (recommendation)
**Recommended:** confirm the solution, and leave I-0597 out of S-1100. Your confirmation of a recommendation on a permission thread then answers it, and the recommendation's first word, `allow` or `refuse`, decides which. Keep the four tasks as planned, and add two points, given below.

**Why this solution:**

- **It removes the cause.** I read `flai/internal/ask/ask.go`. It judges your entry by its first word, and a confirmation always begins with "Confirmed", so it always refuses.
- **It gives no agent a new permission.** ADR-0097 lets only the story's owner or the project's owner answer, and that stays. `flai serve` already leaves permission threads out of what it confirms after `confirm_after`.
- **Refusing a recommendation with neither word is needed.** The one on TH-1687 did not begin with `allow`, so your confirmation of it would still be unclear.

**The alternative** is to offer no confirm action on a permission thread. You would then type `allow` each time.

**I-0597:** I agree with the planner. It is a bare `Resolved.` read as a refusal, which needs its own decision on what a resolve with no words means. It can be a story of its own.

**Two points to add:**

1. **A confirmation that is no answer must still leave the thread waiting for you (T-4746).** Confirming sets the thread to `answered`, so it stops being listed as awaiting you, although the write still needs your `allow`. Set it back to `open`, once, and cover that with a test.
2. **Name D-0828 in the reason that closes I-0571 (T-4748).** That digest entry tells agents that a confirmed `allow` refuses the write. Its other half, on I-0597, still holds.

**The plan fits the story:**

- T-4746 reproduces TH-1687 in a test, as criterion 1 asks. T-4748 closes the issue, as criterion 2 asks.
- Four tasks in three layers, 13 touches, and no folder. T-4747 and T-4748 share no file.
- The forecast of 1h9m and the value of 112.50 USD a week are the figures `flai forecast` and `flai cod` give.

**Why this needs you:** it changes what counts as your permission for a protected write, and no recorded decision covers that.

**What happens next:** S-1100 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so once you confirm, the planner writes the two points into T-4746 and T-4748, and I finalize the story.

Source: design/adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md § Decision

### 2026-12-31T04:39:02Z alex
Confirmed the recommendation of 2026-12-30T13:31:26Z orchestrator.

Source: design/adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md § Decision

### 2026-12-31T04:43:05Z planner-S-1100
The plan now follows the recommendation alex confirmed at 2026-12-31T04:39:02Z. I have no question left, so the orchestrator can resolve this thread.

## What changed

- **T-4747** now also accepts ADR-0420, which waited for this answer. It names the ADR's file and the index among its touches.
- **T-4746** states the first added point in full: after a confirmation that is no answer, the thread is `open` again, with one entry asking for a plain `allow`. The code and a test for it are already committed on the story branch.
- **T-4748** names ADR-0420 and D-0828 in the reason that closes I-0571, and leaves I-0597 open.

## Tasks and layers now

| Layer | Task | State |
|-------|------|-------|
| 1 | T-4745: the ADR, the rule, and the lookup | done |
| 2 | T-4746: `permission_prompt` takes the confirmation | code committed, not yet closed |
| 3 | T-4747: ADR-0420 accepted, the guides and the design | to do |
| 3 | T-4748: I-0571 closed | to do |

T-4747 and T-4748 still share no file. No task was added, split, merged, or dropped.

## Figures now

- **Forecast: 1h4m** for the whole story, flai's figure today. It was 1h9m.
- **Cost of delay: 112.50 USD a week**, unchanged.

**Assumption:** the code already on the branch is kept, since it was built to the solution alex confirmed.

### 2026-12-31T04:43:17Z orchestrator
The plan is approved, on alex's confirmation of 2026-12-31T04:39:02Z. The planner has nothing left to change.

- **Both added points are in the tasks.** T-4746 sets the thread back to `open` after a confirmation that is no answer. T-4748 names D-0828 in the reason that closes I-0571.
- **The first point is already committed on `story/S-1100`,** with the test `TestAConfirmationThatIsNoAnswerSetsTheThreadBackToOpen`. I saw that the test is there and did not run it.
- **For S-1100's agent:** T-4747 now accepts ADR-0420. I-0597 stays out of this story.
- **The figures stand:** forecast 1h4m, value 112.50 USD a week.

Source: design/adrs/0097-permission-prompt-takes-an-answer-from-the-story-s-owner-or-the-project-s-owner.md § Decision

### 2026-12-31T04:43:52Z orchestrator
Resolved: alex confirmed the solution on 2026-12-31T04:39:02Z. Both added points are in T-4746 and T-4748, and T-4747 carries the acceptance of ADR-0420. Nothing is left for the planner.
