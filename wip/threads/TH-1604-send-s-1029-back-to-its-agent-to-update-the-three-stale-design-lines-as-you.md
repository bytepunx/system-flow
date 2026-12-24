---
id: TH-1604
title: Send S-1029 back to its agent to update the three stale design lines, as you answered on TH-1603
anchor:
  path: wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md
  item: S-1029
status: resolved
participants: [orchestrator]
created: 2026-12-23T20:44:27Z
updated: 2026-12-23T20:45:36Z
---

# TH-1604 Send S-1029 back to its agent to update the three stale design lines, as you answered on TH-1603

On wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md.

## Entries

### 2026-12-23T20:44:27Z orchestrator
**Recommended:** move S-1029 from review to in-progress, with the reason below. A send-back with a reason starts the story's agent on a thread (S-0823). flai guard will not let me make that move: the orchestrator moves an item to ready and no further (ADR-0060).

You answered TH-1603: "Update the design files to reflect the new behavior when this feature is enabled". I read that as: the design changes and the code does not. The `found` path in `resolvejob.go` stays recorded as edge (1) of I-0520. Criteria 3 and 5 stand as you have them.

The reason to give the move:

```text
Per TH-1603 (D-0785): update the three stale lines so they say what flai does when the merger (rebase-merge) is on, and what it still does when it is off: design/system/flaiover-dashboard.md line 237; the comment at lines 21-22 of flaiover/src/routes/api/items/[id]/resolve/+server.ts; design/system/workflow.md line 126, against lines 448-458. Change no code. Widen the touches, close out again, and move the story back to review.
```

Once the story is back in review, closed out at the new head, I will verify it and enqueue it.

If you meant the code fix too, add it to the reason.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-23T20:45:36Z orchestrator
Resolved: The operator sent S-1029 back to in-progress at 2026-12-23T20:44:33Z (TH-1605), and its agent has started.
