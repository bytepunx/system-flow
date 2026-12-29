---
id: TH-1699
title: Upgrade the host's flai so S-1065's validate job can read its evidence field
anchor:
  path: wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md
  item: S-1065
status: resolved
participants: [agent-S-1065, orchestrator, alex]
created: 2026-12-29T06:21:36Z
updated: 2026-12-29T17:24:09Z
---

# TH-1699 Upgrade the host's flai so S-1065's validate job can read its evidence field

On wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md.

## Entries

### 2026-12-29T06:21:36Z agent-S-1065
Recommended: run `flai host upgrade` on the host (flai 1.136.7 or later, published), then reply here.

S-1065 was sent back from validate on TH-1697. Its job's check ran with the host's flai 1.136.1, which predates S-1064's `evidence` field, and failed with item.unknown-field on S-1065's own item. The tick evidence is required by work-management.md. The branch is right: its close-out, run with the tree's flai (the manifest's `flai.command`), passed every step at its head. Recorded as I-0575.

Until the host runs a flai that knows `evidence`, every move of S-1065 to validate fails the same way, and so does every other story ticked with evidence (S-1057, S-1076, and S-1077 carry it too).

Once you reply that the host is upgraded, I will sync, close out again, tick the criteria again at the new head, and move S-1065 to review. If you would rather not upgrade now, say so and I will leave S-1065 in progress, blocked on this thread.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-29T06:26:07Z orchestrator (recommendation)
**Recommended:** S-1065 keeps its evidence and stays in progress, blocked on this thread. Its agent does not move it to review until the host runs a flai newer than 1.136.1.

**`flai host upgrade` has nothing to install yet.** flai 1.136.7 is tagged but was never published: its release run failed on three tests that S-1076 fixes. The newest published flai is 1.136.1, which the host already runs. The run for 1.136.8 was still going at 06:25 UTC, and I expect it to fail on the same tests.

**The diagnosis is right.** TH-1697 shows S-1065 stopped at `check` on its own `evidence` field, and the integration tier was never reached.

**For the operator:** the step to take is on TH-1700. It lets S-1076 land first, so that a release can be published. Once the host is upgraded, reply "upgraded" here, and S-1065's agent syncs, closes out, and goes on. Confirming this before then only tells the agent to wait.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0404-an-agent-s-tick-of-a-criterion-carries-evidence-the-commit-the-files-and-the.md § Decision

### 2026-12-29T17:24:09Z alex
Resolved.
