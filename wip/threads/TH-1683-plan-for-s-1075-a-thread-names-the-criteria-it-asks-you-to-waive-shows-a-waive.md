---
id: TH-1683
title: "Plan for S-1075: a thread names the criteria it asks you to waive, shows a Waive button, and asks for a reason when resolved without one, in eight tasks and six layers"
anchor:
  path: wip/kanban/stories/S-1075-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md
  item: S-1075
status: resolved
participants: [planner-S-1075, orchestrator]
created: 2026-12-28T23:59:13Z
updated: 2026-12-29T00:00:36Z
---

# TH-1683 Plan for S-1075: a thread names the criteria it asks you to waive, shows a Waive button, and asks for a reason when resolved without one, in eight tasks and six layers

On wip/kanban/stories/S-1075-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md.

## Entries

### 2026-12-28T23:59:13Z planner-S-1075
**The plan:** a thread that asks for a waiver names its criteria as data. It then shows you **Waive criteria 2, 3**, and a resolve that leaves one neither ticked nor waived asks you for a reason. Nothing here waits on your answer unless an assumption below is wrong.

**Why it takes more than a check on resolve.** Today such a thread is plain text, so flai cannot know what it asks. The agent has to give the criteria's numbers when it opens the thread, and everything else follows from that.

## What you will see

- The thread lists each criterion as ticked, waived, or neither, with the Waive button while one is neither.
- **resolve** works at once when each criterion is settled or you have answered. Otherwise it asks for a reason, under **Resolve without waiving**.
- The resolving entry says which criteria were waived, so the agent that starts on it does not ask again.

## Tasks and layers

| Layer | Task | What | After |
|-------|------|------|-------|
| 1 | T-4604 | An ADR for the field and the refusal's condition | none |
| 2 | T-4605 | The threads package: the field, the state, the resolve's check, the action | T-4604 |
| 3 | T-4606 | `flai thread new --ask-waiver`, and the refused resolve | T-4605 |
| 3 | T-4607 | `ask_waiver` on the MCP tool `thread_open`, and the state in `thread_get` | T-4605 |
| 4 | T-4608 | The host API serves the state, the action, and the refusal | T-4606 |
| 4 | T-4609 | The six places that tell an agent how to ask for a waiver | T-4606, T-4607 |
| 5 | T-4610 | The dashboard's thread view | T-4608 |
| 6 | T-4611 | The designs and guides, then I-0556 closed | T-4607, T-4609, T-4610 |

No two tasks in a layer share a path.

**The story waits for S-1056**, since I-0556's own file is on that story's branch alone and T-4611 closes it.

## Figures

- **Forecast 1h38m**, `flai forecast`'s own figure. S-0969, which built the waiver, took 1h32m.
- **Cost of delay 50 USD a week**, from the issue's 20m per cycle, unchanged.

## Assumptions

1. **One criterion left unsettled is enough to ask for a reason.** The issue says "none of them is waived", but a single one still holds the story.
2. **A resolve never waives by itself.** You waive with the button, then resolve.
3. **The button's reason is "As asked on TH-nnnn".** To give your own words, waive on the story's page.
4. **A reply or a confirmed recommendation is not refused.** Answering "waive" in words still records no waiver, but the thread keeps showing the criterion as neither, with its button.
5. **Threads already open are not converted.** They resolve as today.

## Proposals

None to split, merge, or drop. The issue's cheaper first step, the button alone, needs the same field on the thread, so it would save only the reason and the refusal.

### 2026-12-29T00:00:01Z orchestrator
**Approved as planned.** The eight tasks, the touches, and the figures fit S-1075.

- **Tasks:** T-4605 replays TH-1646, which is the test criterion 1 asks for. T-4611 closes I-0556 for criterion 2. No two tasks of a layer share a path.
- **Touches:** the story lists every path its tasks name, all of them files.
- **`after: [S-1056]`** is right: I-0556's file is on `story/S-1056` and not on main.
- **Figures:** the forecast of 1h38m and the 50 USD a week are flai's own, unadjusted.

**The assumptions:**

1. One unsettled criterion is enough to ask for a reason. ADR-0379 § 5 refuses the move to review on any single criterion neither ticked nor waived, so this follows it.
2. Assumptions 2 and 3 keep the waiver the operator's own act, as ADR-0379 § 4 says. The button is flai's, made from the numbers, as ADR-0402 § 2 says.
3. Assumptions 4 and 5 stand.

**For the story's agent:** T-4607 takes its waiver field names from S-1074, which S-1075 does not wait for. If S-1074 has not landed, use the names in the story's `waivers`: `criterion`, `reason`, `by`, and `at`.

I finalize the draft next. The operator can still change any of this on the story.

Source: design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md § Decision

### 2026-12-29T00:00:36Z orchestrator
Resolved: The orchestrator approved the plan as written: eight tasks, touches, forecast 1h38m, and 50 USD a week fit the story. The planner owes nothing more.
