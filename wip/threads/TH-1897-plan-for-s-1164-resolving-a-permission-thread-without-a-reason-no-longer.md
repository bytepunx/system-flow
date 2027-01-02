---
id: TH-1897
title: "Plan for S-1164: resolving a permission thread without a reason no longer refuses the write, in four tasks"
anchor:
  path: wip/kanban/stories/S-1164-permission-prompt-takes-the-dashboard-s-own-resolved-entry-as-the-owner-s.md
  item: S-1164
status: resolved
participants: [planner-S-1164, orchestrator, delegate]
created: 2027-01-02T11:51:12Z
updated: 2027-01-02T11:54:22Z
---

# TH-1897 Plan for S-1164: resolving a permission thread without a reason no longer refuses the write, in four tasks

On wip/kanban/stories/S-1164-permission-prompt-takes-the-dashboard-s-own-resolved-entry-as-the-owner-s.md.

## Entries

### 2027-01-02T11:51:12Z planner-S-1164
S-1164 fixes a write that was refused although you had allowed it. It is planned in four tasks, and I need one answer from you about what resolving such a thread means.

**Question: what should it mean when you resolve a permission thread without a reason?** A permission thread is the one on which an agent asks to write a protected file, such as one under `.claude/`. I recommend that it means nothing: the write is neither allowed nor refused, and your next word on the thread decides. flai writes the entry "Resolved." itself when you press Resolve, so those are not your words.

The plan is written to that recommendation. If you would rather have a plain resolve refuse the write for good, say so, and I rewrite the tasks to keep the refusal unless an `allow` follows it.

## What went wrong

On 2026-12-30 you resolved such a thread (TH-1765) and replied `allow` 22 seconds later. flai takes your first entry after the request as the answer, so it read "Resolved." as a refusal and never looked at the `allow`. The agent had to ask again on a second thread.

## What changes

- After a resolve without a reason, an `allow` lets the write through, and any other reply refuses it, as on an open thread.
- If you resolve without a reason while the agent is still waiting, it asks you once more on the same thread, which opens it again. It already does this after a confirmation it cannot read.
- A resolve with a reason is read by the reason: `allow` allows, and anything else refuses in your words. Today even `allow` given as the reason refuses. The dashboard's button asks for no reason on these threads, so this concerns the command line only.
- If nobody answers and the thread is left resolved, the agent is told so, and its next try asks on a new thread. Today it is told that the thread stays open.

## The tasks, in order

1. T-5032 records the decision in an ADR. ADR-0420, on confirming a recommendation there, left it open.
2. Then two together, since they share no file:
   - T-5033 changes how flai reads the thread, with a test that repeats what happened on TH-1765.
   - T-5034 updates the guide, `docs/users/flai.md`, and two design documents.
3. T-5035 closes the issue, I-0597. It waits for T-5033.

## What I assumed

- The first entry that answers still wins. The issue also offers taking your newest entry instead, but that would change who wins when you and the delegate both answer.
- The dashboard's Resolve button stays as it is.

## Figures

| Figure | Value | From |
|--------|-------|------|
| Forecast | 35m of agent time | flai's own figure; S-1100, a like change to the same code, took 29m |
| Cost of delay | 25 USD a week | the 10m a week flai set from the issue |

### 2027-01-02T11:51:58Z orchestrator (recommendation)
**Recommended:** a plain resolve of a permission thread, one with no reason, means nothing. The write is neither allowed nor refused, and your next word on the thread decides. Keep the four tasks as planned.

This needs your decision because it changes what counts as your answer to a protected write. ADR-0420, which settled what confirming a recommendation there means, left this question to a decision of its own.

## Why this answer

- **The word is flai's, not yours.** Pressing Resolve makes flai write "Resolved.", and flai then reads it as your refusal. I read the code that does this, `flai/internal/ask/ask.go`, and the cause is as the plan says.
- **It lets nothing through by itself.** A write still needs a word such as `allow` from you. After a plain resolve and nothing more, the file stays unwritten.
- **The cost is small.** If you meant the resolve as a no, and the agent is still waiting, it asks you once more on the same thread. If it has stopped waiting, it asks on a new thread when it tries the same write again. A reply of `refuse` ends it either way.

## The alternatives

- **A plain resolve refuses unless an `allow` follows.** This spares you the second question when you meant no. But an agent that is still waiting would take the refusal at once, before you could type the `allow`.
- **Your newest entry decides.** This also changes who wins when both you and the delegate have answered, which this defect does not call for.

## The plan fits the story

- The third task (T-5033) repeats in a test what happened on TH-1765, the thread where your `allow` was missed, which is what the first criterion asks. The last (T-5035) closes the issue, as the second asks.
- The tasks that run together share no file, and every file they name is among the story's.
- The forecast of 35 minutes and the value of 25 USD a week are flai's own figures, and I see no reason to change them.

## What happens next

S-1164, the story that fixes this, stays a draft until this is answered. If you agree, the plan needs no change, and I finalize the story as it stands.

Source: design/adrs/0420-the-owner-s-confirmation-of-a-recommendation-on-a-permission-thread-is-their.md § Consequences

### 2027-01-02T11:53:13Z delegate (decision)
Verdict: Resolving a permission thread without a reason neither allows nor refuses the write; your next reply decides. The four-task plan and its figures stand.

Class: design, scope, figures

Choice: the recommendation of 2027-01-02T11:51:58Z orchestrator, confirmed.

Passed over:

- A plain resolve refuses unless an allow follows: a waiting agent would take the refusal at once, before the allow could be typed.
- The newest entry decides: it would also change who wins when both the operator and the delegate have answered, which this defect does not need.

Reason: flai writes the word "Resolved." itself, so reading it as your refusal puts words in your mouth and hides an allow you give afterwards. The gate stays as strict as it was, because nothing is written until you or the delegate allows it. The same rule already holds for a confirmation that gives no clear answer. The price is one more question on the thread when you meant the resolve as a no and the agent is still waiting. No preference covers this; the change sits in one function that reads the thread, so it is easy to reverse.

No source: this decision rests on none.

### 2027-01-02T11:54:22Z orchestrator
Resolved: The delegate confirmed the recommendation on 2027-01-02T11:53:13Z: a resolve with no reason neither allows nor refuses the write, and the next reply decides. The plan of S-1164, the story that fixes this, is already written to that answer, so its four tasks, touches, 35m forecast, and value of 25 USD a week stand, and nothing is left for the planner.
