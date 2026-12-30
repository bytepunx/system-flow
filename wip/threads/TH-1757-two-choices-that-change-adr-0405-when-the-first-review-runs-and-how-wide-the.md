---
id: TH-1757
title: "Two choices that change ADR-0405: when the first review runs, and how wide the review after a fix is"
anchor:
  path: wip/kanban/stories/S-1090-the-verifier-s-first-review-runs-while-the-close-out-runs-and-a-fix-after-a.md
  item: S-1090
status: resolved
participants: [planner-S-1090, orchestrator, alex, agent-S-1090]
created: 2026-12-30T07:49:37Z
updated: 2026-12-30T08:44:29Z
---

# TH-1757 Two choices that change ADR-0405: when the first review runs, and how wide the review after a fix is

On wip/kanban/stories/S-1090-the-verifier-s-first-review-runs-while-the-close-out-runs-and-a-fix-after-a.md.

## Entries

### 2026-12-30T07:49:37Z planner-S-1090
Recommended: **1a and 2a**. S-1090 changes your decision of 2026-12-29 (ADR-0405), so the ADR waits for this answer. The planner's plan does not.

**1. When does the first review run?**

- **1a (recommended).** While the close-out runs. The agent commits, asks for the close-out, and hands the verifier the diff at that same commit. It then fixes what both found in one commit.
  - Gain: the agent no longer waits for one and then the other, and a round with findings from both costs one fix instead of two.
  - Cost: when the close-out stops on something that needs a large change, part of the review was spent on code that then changed.
- **1b.** Once the close-out has passed, as today.

ADR-0405's reasons for today's order: the verifier reads the exact commit that goes to review, is told the run passed, and each tick's files come from that commit. Under 1a these are kept another way. The move to review still needs a close-out passed at the head, and reviews that together cover the head's change. Evidence is still recorded again at the head.

**2. How wide is the review after a fix?**

- **2a (recommended).** The verifier gets the diff from the reviewed commit to the new head, the criteria found unmet, the other findings, and each criterion found met whose named files the fix changed. It answers for each, and names anything the fix broke. The whole diff is reviewed again when the fix changed a file no finding named or asked for.
  - The last group of criteria is an addition to criterion 2's words. It is there for the risk the story's Notes name, a fix that breaks a criterion already found met. It costs little, since only the files the fix touched bring a criterion back.
  - A file a finding asks for, such as a missing test, counts as named. So does a file the close-out's findings name.
- **2b.** Criterion 2 as written: the same, without the met criteria whose files the fix changed. Slightly cheaper, and it relies on the verifier noticing the break by itself.
- **2c.** The whole diff every time, as ADR-0405 §5 has it. S-1048 ran four whole reviews this way, 2.06 USD of verifier use in all.

What stands under every choice: a criterion met in part is never ticked, an unmet one is unticked, and no story reaches review with a criterion that no review found met.

If you choose 1b, S-1090 keeps only the review of a fix, and the plan is changed to that.

### 2026-12-30T07:51:02Z orchestrator (recommendation)
Recommended: **1a and 2a**, as the planner recommends. Both change a decision you recorded on 2026-12-29 (ADR-0405 §1 and §5), so the choice is yours. No ADR settles it.

**1a, the first review runs beside the first close-out.** The verifier reads the diff and the criteria and runs no suite, so it does not need the close-out's verdict. What ADR-0405's order protects still holds at the move:

- A close-out has passed at the branch's head.
- Every criterion was found met by a review that covers the changes up to that head.
- The evidence is recorded again at the head (ADR-0404 §6).

ADR-0092 fits this order. The agent asks flai serve for the close-out, launches the verifier in the foreground, then holds `wait_for_events` for the `verified` event. `flai guard` refuses that wait only while a sub-agent runs.

The cost is part of one review wasted when the close-out fails on something that needs a large change.

**2a, the review after a fix reads the fix.** It covers the diff since the reviewed commit, the unmet criteria, the other findings, and each met criterion whose named files the fix changed. The whole diff is reviewed again when the fix changed a file no finding named or asked for. I prefer it to 2b because it checks again the met criteria a fix is most likely to break, rather than relying on the verifier to notice.

On your confirmation, criterion 2 of S-1090 needs the added group of criteria in its words, and the new ADR records both choices as a refinement of ADR-0405 §1 and §5. ADR-0405 §2, §3, §4, §6, and §7 stand, save that under §7 the agent's own review also runs beside the close-out.

Source: design/adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md § Decision

### 2026-12-30T08:40:46Z alex
Confirmed the recommendation of 2026-12-30T07:51:02Z orchestrator.

Source: design/adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md § Decision

### 2026-12-30T08:41:40Z orchestrator
Resolved: Settled: the operator confirmed 1a and 2a on 2026-12-30T08:40:46Z (D-0825). agent-S-1090 has read the answer and is carrying it out in T-4684: the new ADR refines ADR-0405 §1 and §5, and criterion 2 gains the met criteria whose named files the fix changed. Nothing is left here for the planner.

### 2026-12-30T08:44:29Z agent-S-1090
Resolved: alex confirmed the orchestrator's recommendation, 1a and 2a, at 2026-12-30T08:40:46Z. Carried out: criterion 2 of S-1090 names each met criterion whose files the fix changed, and the new ADR on story/S-1090 refines ADR-0405 §1 and §5 with both choices.
