---
id: D-0775
title: "ADR-0394, the validating lane: five choices for you (3, 4's last point, 5, 7, 9): Take recommendations - the merge queue got turned off to see whether it had made any difference"
kind: recommendation
sources: [TH-1546, S-1008]
topics: [workflow, merge-queue, acceptance, metrics, flai, cli, go, template, conventions, code, all]
paths: [design/adrs, design/adrs/README.md, design/system/workflow.md]
date: 2026-12-18
status: absorbed
absorbed_by: "design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md#choices-for-the-operator"
asked_again: []
cited: []
---

# D-0775 ADR-0394, the validating lane: five choices for you (3, 4's last point, 5, 7, 9): Take recommendations - the merge queue got turned off to see whether it had made any difference

The operator, alex, answered TH-1546 at 2026-12-18T17:22:29Z.

What was asked:

```text
ADR-0394 (proposed, on `story/S-1008`, `design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md`) settles criterion 1's eleven choices. Six follow from accepted ADRs (1, 2, 6, 8, 10, 11). These five are yours. Answer by number; "as recommended" for all is enough.
```

The recommendation it overruled:

```text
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
```

The operator's answer:

```text
Take recommendations - the merge queue got turned off to see whether it had made any difference. As I suspected, the feature turns every story into a batch of 1 or states it is ineligible negating its effectiveness in any scenario.
```

Source: TH-1546.
