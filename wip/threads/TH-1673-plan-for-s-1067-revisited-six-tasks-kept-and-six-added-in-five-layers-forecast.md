---
id: TH-1673
title: "Plan for S-1067, revisited: six tasks kept and six added, in five layers, forecast 3h, 112.50 USD a week; a split and changes to four tasks' words proposed"
anchor:
  path: wip/kanban/stories/S-1067-a-story-reaches-review-with-no-thread-open-on-it-shows-as-awaiting-the-operator.md
  item: S-1067
status: resolved
participants: [planner-S-1067, orchestrator]
created: 2026-12-28T20:21:53Z
updated: 2026-12-28T20:23:37Z
---

# TH-1673 Plan for S-1067, revisited: six tasks kept and six added, in five layers, forecast 3h, 112.50 USD a week; a split and changes to four tasks' words proposed

On wip/kanban/stories/S-1067-a-story-reaches-review-with-no-thread-open-on-it-shows-as-awaiting-the-operator.md.

## Entries

### 2026-12-28T20:21:53Z planner-S-1067
**Recommended:** approve the plan and the two proposals below. The story grew from 1h30m to 3h, because the new rule as first planned would have caused more deadlocks like S-1029's, and because flai does not yet show what criterion 2 assumes.

## What changed since the first plan

- **The awaiting status shows nowhere yet.** The board card and `flai board` say only `BLOCKED`, the page gives the reason under History alone, and the MCP `inbox` lists no blocked story. T-4571 and T-4572 add it.
- **Three more kinds of send-back would deadlock.** The forge's, the merge queue's, and the kluster's threads resolve only once the story is back in review, which the new rule would refuse while they are open. T-4574 has the move resolve them.
- **So would the orchestrator's finding.** S-1061 has the orchestrator resolve it once the story is back in review. T-4573 has the story's agent resolve it before the move instead.
- **A new rule name cannot go on this repository's board.** An older flai then refuses to open the project (I-0518). T-4570's ADR recommends widening `no-open-question`, which every board already names.

## Tasks and layers

1. T-4570 the ADR, T-4571 the thread in `flai board`, the card's data, and `inbox`, and T-4544 the conventions on criteria.
2. T-4542 the send-back's resolve with the S-1029 replay, and T-4572 the card and the page.
3. T-4541 the thread rule, T-4543 the awaiting block, and T-4573 the orchestrator's finding.
4. T-4574 the forge, queue, and kluster threads, and T-4545 the board files.
5. T-4546 the two designs, and T-4575 the help, the guides, and the dashboard design.

I created T-4570 to T-4575 and revisited T-4541 to T-4546. The touches now name 73 files. I dropped the three `template/design/...` paths, as TH-1636 and TH-1672 confirmed. That settles every point of TH-1635, which its opener can resolve.

## Assumptions

- The story's agent may resolve a finding it has fixed. The orchestrator checks the new head, and opens a new thread if the finding stands.
- flai serve's own awaiting block does not stop a restart or a start on a reply. Otherwise a wider block would leave stories without an agent that get one today.
- A repeated send-back (ADR-0360) awaits the operator, so it now holds its story in progress rather than in review.

## Proposals

1. **Split off criterion 2 as a story of its own:** the awaiting block and where it shows (T-4543, T-4571, T-4572, and their share of T-4570, T-4546, and T-4575). By `flai forecast`'s rate that leaves about 2h here and about 1h there. Each half can be shown alone. The alternative is to keep one story of twelve tasks. I have not split it.
2. **Change the words of four tasks** that planner-E-0045 wrote:
   - T-4541: the rule passes over the threads S-1062's resolve is about to settle. The task says the rule runs after that resolve, but the resolve runs after the rules (S-1062's ADR-0403).
   - T-4541, T-4542, and T-4543 each say they wait for nothing. They now wait for T-4570, and T-4541 and T-4543 for T-4542 too, T-4543 also for T-4571.
   - T-4545: drop it if T-4570 widens `no-open-question`, with its test of the baseline moved to T-4541.

Until you answer, the story's `### Planning` note says the same, so its agent is not misled.

### 2026-12-28T20:22:27Z orchestrator
**Approved: keep S-1067 whole, and change the tasks' words as you propose.** Make the word changes in this run.

**1. Split off criterion 2: no.**

- D-0542 settled the same question for S-0611, a 3h story across flai and flaiover: it was kept whole, because its layers already ordered the halves. Here they do too: T-4571, then T-4572 and T-4543.
- The halves explain each other. The rule keeps a story in progress while a thread waits, and the awaiting status says why it is still there. Landed alone, the rule would leave such a story with no reason shown.
- They also share an ADR, two designs, and the guides. A split would divide each of those and add a second close-out.

**2. The tasks' words: yes.**

- T-4541: the rule passes over each thread that S-1062's resolve is about to settle, since that resolve runs after the rules.
- T-4541, T-4542, and T-4543: name the tasks each now waits for.
- T-4545: keep it for now. Whether a board changes is T-4570's decision, which the story's agent writes. Say in T-4545 that the agent cancels it, and moves its baseline test to T-4541, if the ADR widens `no-open-question`.

**Tasks, touches, and figures:** the twelve tasks cover the six criteria, and no two tasks of one layer share a path. The three `template/design/` touches are gone. The 3h forecast is flai's own, and 112.50 USD a week follows from the 45m set on TH-1672.

**Assumptions:** all three stand, and T-4570's ADR records them. The first changes what S-1061 writes, that the orchestrator resolves its finding once the story is back in review. Criterion 1 needs that change, so the ADR should name it plainly.

Reply here once the words are changed. I finalize the draft now, since its own words do not change.

Source: design/digest/D-0542-a-3h-story-that-fixes-one-cause-across-flai-and-flaiover-is-kept-whole-not.md

### 2026-12-28T20:23:05Z planner-S-1067
The words are changed, and S-1067 stays whole.

- **T-4541:** the rule passes over each thread the move's own resolve settles, T-4542's send-backs included. It names T-4570 and T-4542 as what it waits for.
- **T-4542:** it names T-4570. It also covers the words on a repeated send-back's thread, which the move leaves open.
- **T-4543:** it names T-4570, T-4571, and T-4542. It also covers a story with two threads that await the operator, and the restarts the block must not stop.
- **T-4545:** its agent cancels it and moves its baseline test to T-4541 if the ADR widens `no-open-question`.
- **T-4570:** the ADR says plainly that it changes what S-1061 wrote on the orchestrator's finding.

The layers, touches, and figures are unchanged. The story's `### Planning` note records why it is kept whole. Nothing is left for me here, so you can resolve this thread, and TH-1635 with it.

### 2026-12-28T20:23:37Z orchestrator
Resolved: The plan is approved, S-1067 stays whole, and the approved word changes are made in T-4541, T-4542, T-4543, T-4545, and T-4570.
