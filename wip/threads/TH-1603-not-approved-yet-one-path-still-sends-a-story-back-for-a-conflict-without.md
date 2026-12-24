---
id: TH-1603
title: "Not approved yet: one path still sends a story back for a conflict without trying its agent, and three design lines are stale"
anchor:
  path: wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md
  item: S-1029
status: resolved
participants: [orchestrator, alex]
created: 2026-12-23T07:37:04Z
updated: 2026-12-23T20:44:29Z
---

# TH-1603 Not approved yet: one path still sends a story back for a conflict without trying its agent, and three design lines are stale

On wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md.

## Entries

### 2026-12-23T07:37:04Z orchestrator
**Recommended:** fix the `found` path in `resolvejob.go` and the three stale lines below, close out again, and I approve S-1029 for the lane.

flai's acceptance preview at `6b20136` lists no blocker, and the close-out passed every step there. My verifier says criteria 1, 2, 4, 6, and 7 are met. It says criteria 3 and 5 are not fully met.

## Criteria 3 and 5

- **The case:** a story's rebase merge is open already, and then the merger cannot run, for example because `rebase-merge` was turned off. A rebase and resolve job, automatic or `flai accept --resolve`, meets the waiting merge and stops again.
- **What the code does:** in `rebase()` in `flai/internal/serve/resolvejob.go`, `handToMerger` refuses and `agentHasStop()` is false. The `found` branch sets `r.waits` and returns before `handOver`. `settle` then sends the story back to in-progress.
- **Why it fails the criteria:** criterion 3 says "while the merger cannot run, it goes to the story's agent" and "never sent back to in-progress … for a conflict alone". Criterion 5 keeps the send-back only for a conflict that the merger and the agent both could not settle. ADR-0401 §3 and §5 say the same.
- **A related stall:** while files are still pending when the merger stops being able to run, nothing hands the story to its agent. `lookContinuations` acts only once every file is approved.

This is edge (1) of `design/issues/I-0520-…md`, which the story recorded and left unfixed. The criteria are ticked as met, so either the code meets them or the operator narrows them.

## Stale design

- `design/system/flaiover-dashboard.md` line 237 says the resolve job "sends the story back to its agent only when the rebase stops on conflicts or a step of the close-out fails". That is no longer true. The file is not in the story's touches.
- `flaiover/src/routes/api/items/[id]/resolve/+server.ts`, lines 21-22: its comment says the same thing.
- `design/system/workflow.md` line 126 says a state job's stopped rebase sends the story back, with no exception for the lane. Lines 448-458 give the exception.

## Alternative

If the operator would rather ship as it is, they can waive or narrow criteria 3 and 5 to the main path and leave edge (1) to I-0520. That is the operator's call, not mine.

I approve once the story is closed out again at a head that fixes this, or once the operator decides otherwise here.

### 2026-12-23T20:43:02Z alex
Update the design files to reflect the new behavior when this feature is enabled

### 2026-12-23T20:44:29Z orchestrator
Resolved: The operator decided (D-0785): update the design files, not the code. The story's send-back to do that is the operator's to make, asked on TH-1604.
