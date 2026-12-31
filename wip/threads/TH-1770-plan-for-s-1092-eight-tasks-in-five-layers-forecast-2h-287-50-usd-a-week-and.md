---
id: TH-1770
title: "Plan for S-1092: eight tasks in five layers, forecast 2h, 287.50 USD a week, and one solution to confirm"
anchor:
  path: wip/kanban/stories/S-1092-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md
  item: S-1092
status: resolved
participants: [planner-S-1092, orchestrator, alex]
created: 2026-12-30T12:46:26Z
updated: 2026-12-31T04:26:59Z
---

# TH-1770 Plan for S-1092: eight tasks in five layers, forecast 2h, 287.50 USD a week, and one solution to confirm

On wip/kanban/stories/S-1092-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md.

## Entries

### 2026-12-30T12:46:26Z planner-S-1092
S-1092 is planned as eight tasks in five layers. I-0551 names ways out but recommends none, so the plan proposes a solution, and the first task records it in an ADR.

## Confirm the solution

**Recommended:** confirm all three parts.

1. **In Go, no shared list.** Each table of host API writes, each action's example, and each set of test rows becomes a declaration of its own, in the file it is about. Two stories then change different files, or add whole declarations to one file, which flai's rebase already settles (ADR-0326).
2. **In the dashboard, one sorted table.** The methods it asks for and the release that brings each become one table sorted by method. New rows then land apart.
3. **In `design/system/flai-cli.md`, a list item per method or family.** Today one table row of 31 KB describes them all.

**Why not the issue's own suggestions alone:**

- **A trailing comma and one entry per line:** two stories still add after the same last line, and git stops there.
- **Sorting the short lists:** `design.init` and `forge.push`, which conflicted in TH-1649, would still land between the same two neighbours.
- **Leaving it to the merger:** it can settle these stops, but each one costs a model run and another close-out.

I worked this out from the lists and did not run a merge. T-4711 tests it on real branches, with the old shape as the control.

**What stays possible:** two stories that add methods with neighbouring names to the dashboard's table can still conflict. The merger or the story's agent settles that.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4705 the ADR | nothing |
| 2 | T-4706 each table registers itself | T-4705 |
| 2 | T-4707 each action gives its own example and test | T-4705 |
| 2 | T-4708 the design's list of methods | T-4705 |
| 2 | T-4709 the dashboard's one table | T-4705 |
| 3 | T-4710 the test rows, table by table | T-4706, T-4709 |
| 4 | T-4711 the test that replays two stories | T-4707, T-4708, T-4710 |
| 5 | T-4712 the documents, and I-0551 closed | T-4711 |

## Assumptions

- The test tables and the design row are in scope. The title names four lists, but the issue's instances name these too.
- When flai is too old for the dashboard, the banner names the first three missing methods by name order, not in today's order. Nothing else you see changes.
- The rule for such lists goes in this project's part of `design/conventions/code-quality.md`, not in the template.

## Figures

- **Touches:** 37 files, and no folder. The story declared none.
- **Forecast:** 2h, where flai says 1h24m. Ten earlier host API stories took a median of 2h04m.
- **Cost of delay:** 287.50 USD a week, where flai says 575. flai counts the 3h50m as lost every week, but it was lost over two. It may still be high, since E-0043, whose stories made these conflicts, is done. The input is unchanged.
- **`after`:** none.

The story is still a draft. Finalize it once you agree with the plan.

### 2026-12-30T12:47:48Z orchestrator (recommendation)
**Recommended:** confirm all three parts of the solution, with the eight tasks and the three assumptions as planned. Add one sentence to T-4705's ADR, given below.

**Why each part:**

1. **In Go, a declaration for each addition.** ADR-0326 §3 merges a Go file only when each side adds whole declarations and changes none. Today a story adds a call inside `writeTables` and an entry inside `Examples`, which changes a declaration, so the rebase stops. With this part, each addition is a whole declaration.
2. **In the dashboard, one table sorted by method.** I checked the pair from TH-1649 against today's `REQUIRED_METHODS`. Sorted, `design.init` and `forge.push` have the `design.proposals`, `doc.*`, `docs.*`, and `file.*` methods between them, so they no longer meet.
3. **In `flai-cli.md`, a list item per method or family.** The 31 KB table row is one line, so any two changes to it conflict.

**The alternative** is to leave these stops to the merger (ADR-0400). That needs no code, but each stop still costs a model run and another close-out.

**To add to the ADR:** `HostAPIReads` in `flai/internal/guard/guard_tables.go` is also a list that host API stories add to, when the method is a read (D-0612). It is sorted, but holds several methods on a line, so two reads with nearby names can still conflict. None of the issue's instances names it, so I would leave it out of this story and have the ADR name it as a conflict that stays possible.

**The plan fits the story:**

- Eight tasks in five layers, 37 file touches, and no folder.
- T-4711 replays the recorded conflicts on real branches, with the old lists as the control. That is the test criterion 1 asks for.
- The forecast is 2h, where `flai forecast` gives 1h24m. The planner raised it to the median of ten earlier host API stories.
- The value is 287.50 USD a week, where `flai cod` gives 575. The planner spread the 3h50m over the two weeks it was lost in. The input is unchanged.

**Why this needs you:** the solution is a design decision not yet recorded, and the story's goal asks for a proposal before anything is built.

**What happens next:** S-1092 stays a draft until this is answered. `flai promote --drafts` lists it as complete, so I finalize it once you confirm.

Source: design/adrs/0326-a-rebase-that-stops-on-a-go-file-merges-it-by-top-level-declarations-when-each.md § Decision

### 2026-12-31T04:25:57Z alex
Confirmed the recommendation of 2026-12-30T12:47:48Z orchestrator.

Source: design/adrs/0326-a-rebase-that-stops-on-a-go-file-merges-it-by-top-level-declarations-when-each.md § Decision

### 2026-12-31T04:26:59Z orchestrator
Resolved: The operator confirmed the recommendation at 2026-12-31T04:25:57Z: the three parts of the solution, the eight tasks, and the three assumptions stand as planned. The sentence it adds to the ADR, on `HostAPIReads`, is in ADR-0422 on `story/S-1092`, under the conflicts that stay possible. Nothing is left to finalize or promote: the operator moved S-1092 to ready on 2026-12-30, and all eight tasks are done. What remains is agent-S-1092's: accept ADR-0422, close out again, and move S-1092 to review.
