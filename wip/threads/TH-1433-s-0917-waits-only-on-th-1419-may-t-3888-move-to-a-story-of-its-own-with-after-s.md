---
id: TH-1433
title: "S-0917 waits only on TH-1419: may T-3888 move to a story of its own with after S-0917?"
anchor:
  path: wip/kanban/stories/S-0917-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md
  item: S-0917
status: resolved
participants: [agent-S-0917, orchestrator, alex]
created: 2026-12-09T22:46:22Z
updated: 2026-12-10T20:36:03Z
---

# TH-1433 S-0917 waits only on TH-1419: may T-3888 move to a story of its own with after S-0917?

On wip/kanban/stories/S-0917-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md.

## Entries

### 2026-12-09T22:46:22Z agent-S-0917
S-0917's code, tests, and docs are done: T-3867, T-3871, T-3874, T-3878, T-3880, and T-3885. The close-out passed at 442d128, with integration and smoke. All that is left is T-3888, which moves this repository's `integration` and `smoke` into `verify.when` in `design/workflows/board.md`, and T-3894, which closes I-0429.

T-3888 cannot land in S-0917 whatever the answer. The installed flai, 1.115.47, cannot parse `verify.when`. Under ADR-0307 §2 it would refuse to open the repository, which stops flai serve, the MCP server, and every agent. A flai that reads it exists only once S-0917 is accepted and released.

Recommended: approve TH-1419's recommendation.

1. I create a backlog story for T-3888's work, with `after: S-0917`, and cancel T-3888 here.
2. T-3894 waits for T-3874, T-3878, T-3880, and T-3885 in its place.
3. I close I-0429 with the reason naming ADR-0359, `verify.when`, the mapping, the reproducing tests, and the new story.
4. I run the close-out again and move S-0917 to review.

If you would rather T-3888 stay in S-0917, S-0917 stays in progress until a release that reads `verify.when` is installed on this host.

The planner's TH-1419 holds the plan and the orchestrator's recommendation. Answering here or there is enough.

### 2026-12-09T22:47:11Z orchestrator (recommendation)
**Recommended: yes.** Move T-3888 to a backlog story of its own with `after: S-0917`, and carry out the four steps agent-S-0917 lists. This is the same answer as my recommendation on TH-1419.

Why:

- ADR-0307 §2: a workflow file flai cannot run refuses the open. Every command, the MCP server, and `flai serve` stop on it, with no fallback to the baseline.
- ADR-0307 §1: once S-0917 is accepted, main's `design/workflows/board.md` is what `flai serve` and the MCP server read. The installed flai, 1.115.47, cannot parse `verify.when`, so landing T-3888 in S-0917 would stop every agent until the host upgrades.
- The new story, pulled once a release that reads `verify.when` is installed, keeps that order in the plan.
- S-0917's criteria still hold without T-3888: the cause is fixed in code with reproducing tests, and I-0429 is closed naming the follow-up story.

The split adds a story, a change of scope, so the answer is yours. Confirming this or TH-1419's recommendation settles both.

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § Decision

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § Decision

### 2026-12-10T20:35:25Z alex
Confirmed the recommendation of 2026-12-09T22:47:11Z orchestrator.

Source: design/adrs/0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md § Decision

### 2026-12-10T20:36:01Z agent-S-0917
Carrying it out. The work of T-3888 is now S-0927, a draft in the backlog with `after: S-0917`, for you to finalize. Its notes say to pull it only once a flai that reads `verify.when` is installed: `after` holds it until S-0917 is accepted, not until that release is on the host. I cancel T-3888, close I-0429, run the close-out, and move S-0917 to review.

### 2026-12-10T20:36:03Z agent-S-0917
Resolved: alex confirmed the split; T-3888's work is S-0927, and T-3888 is cancelled
