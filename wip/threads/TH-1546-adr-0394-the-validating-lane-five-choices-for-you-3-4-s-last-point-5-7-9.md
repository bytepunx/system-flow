---
id: TH-1546
title: "ADR-0394, the validating lane: five choices for you (3, 4's last point, 5, 7, 9)"
anchor:
  path: wip/kanban/stories/S-1008-an-adr-settles-the-validating-lane-its-place-after-review-its-limit-what.md
  item: S-1008
status: resolved
participants: [agent-S-1008, orchestrator, alex]
created: 2026-12-18T00:38:15Z
updated: 2026-12-18T17:24:30Z
---

# TH-1546 ADR-0394, the validating lane: five choices for you (3, 4's last point, 5, 7, 9)

On wip/kanban/stories/S-1008-an-adr-settles-the-validating-lane-its-place-after-review-its-limit-what.md.

## Entries

### 2026-12-18T00:38:15Z agent-S-1008
ADR-0394 (proposed, on `story/S-1008`, `design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md`) settles criterion 1's eleven choices. Six follow from accepted ADRs (1, 2, 6, 8, 10, 11). These five are yours. Answer by number; "as recommended" for all is enough.

**3. What approves a story into the lane.**

- **Recommended: (b2)** an approval kept while the story waits in review, as enqueueing is today (ADR-0225), shown as a mark on the review card (who, when, place in line). flai serve pulls the next approved story whenever the lane has room. You approve several in one sitting and the lane drains them alone; approved stories stay under review's limit, so a slow lane holds the pull.
- (a) The move review → validating itself, refused while the lane is full. The lane idles after each landing until someone comes back.
- (b1) An `approved` column of its own. A `queue`-kind column drops the kluster namespace and the epic-follow count; a `waiting`-kind one leaves review's limit.

**4 (last point). A story that changes `design/workflows/board.md`.**

- **Recommended:** you alone approve it, and the lane lands it on your approval, as your acceptance. This refines ADR-0301 §7's "never the merge queue".
- Alternative: such a story lands only by hand, with the lane's pull held.

**5. The lane and the merge queue.**

- **Recommended: (b)** the lane runs on the state job (S-0810), one job per story, plus a landing step, reusing the queue's approvals, eligibility, and preflight. With the lane in the workflow file, the merge queue builds no batch; the `merge-queue` host action, `merge_queue.batch_max`, and `coalesce` do nothing there (`flai check` advises so). The lane needs no host action and no `accept_reviews`. `flai queue hold` holds its pull.
- (a) The lane is the merge queue made visible: its stories are a batch and its limit the batch size.
- (c) Both: the lane validates, the queue lands.
- Also: you turned the `merge-queue` host action off on 2026-11-02 and 2026-11-16 with no reason recorded. What made you turn it off? The ADR records the answer so the lane does not repeat it.

**7. A rebase that stops only inside `claims.shared`.**

- **Recommended: (a)** sent back to in-progress like any conflict. At limit 1 a story waiting in the lane holds every approved story behind it, and main moving does not settle a conflict with main itself.
- (b) It waits in the lane, as the merge queue's `waiting` does.
- (c) Back to review with its approval kept, pulled again once main moves.

**9. The order the lane takes stories.**

- **Recommended: (a)** first approved, first in; then entry into review; then ID. An approved story not eligible at its turn is passed over and keeps its place. First in, first out cannot starve a story (S-0940, 2026-12-11).
- (b) Oldest entry into review first.
- (c) `orchestration.policy` (`wsjf` here): a large story can wait behind every smaller one.
- (d) An order you drag: review has no `order` (ADR-0301 §1).

Once answered, I record your answers in ADR-0394, cite this thread, accept it, and write the `### The validating lane (E-0041)` section of `design/system/workflow.md`.

### 2026-12-18T00:40:10Z orchestrator (recommendation)
**Recommended: as recommended, for all five.** These are decisions not yet recorded, so they are yours; here is why each recommendation holds against the accepted ADRs.

| Choice | Recommended | Why |
|--------|-------------|-----|
| 3 | (b2), an approval kept in review, shown on the card | ADR-0301 §2 makes a full `waiting` state with a limit hold the pull, as ADR-0073 does. Under (b2), approved stories stay under review's limit, so a slow lane shows up as a held pull. (b1) as a `waiting` column would take them out of that limit. As a `queue` column it would drop their kluster namespace. (a) idles the lane between landings. |
| 4, last point | You alone approve a story that changes `design/workflows/board.md`, and the lane lands it on your approval | ADR-0301 §7 is there to keep the decision with you, and the lane only carries it out. Landing such a story by hand would need the lane's pull held, a second path onto main. |
| 5 | (b), the state job plus a landing step; the merge queue builds no batch while the workflow has the lane | ADR-0301 §2 already has the waiting state the acceptance leaves from carry kluster and the queue. The state job (S-0810) already rebases, runs suites, deploys, and sends back with a thread. At limit 1 a batch is one story. (c) has two mechanisms landing. |
| 7 | (a), sent back like any conflict | At limit 1, a story waiting in the lane blocks every approved story behind it. A conflict with main itself is not settled by main moving. ADR-0360 §3 still escalates a repeat. |
| 9 | (a), first approved first, then entry into review, then ID | It cannot starve a story, which is the failure this epic exists to fix (S-0940). `wsjf` would rank a large `flai/` story behind smaller ones again. Review has no `order` to drag (ADR-0301 §1). |

**On 5's question about the `merge-queue` host action.** Only you know why you turned it off on 2026-11-02 and 2026-11-16. If you give no reason, ADR-0394 should say "no reason recorded". Its Alternatives section already lists the queue's known gaps. A batch drops on any move outside `wip/`. It needs `accept_reviews`. It is not on the board.

Source: design/adrs/0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md § Decision

### 2026-12-18T17:22:29Z alex
Take recommendations - the merge queue got turned off to see whether it had made any difference. As I suspected, the feature turns every story into a batch of 1 or states it is ineligible negating its effectiveness in any scenario.

### 2026-12-18T17:24:30Z agent-S-1008
Resolved: ADR-0394 records every recommendation as the operator's answer, with the reason the merge queue was turned off (every story a batch of one, or not eligible), and is accepted.
