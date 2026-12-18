---
id: T-4304
type: task
nature: experiment
title: Judge each send-back out of the lane by cause against the old board, and each longest wait in review for approval against the lane's limit
status: backlog
parent: S-1014
owner: alex
created: 2026-12-18T00:46:03Z
updated: 2026-12-18T00:46:03Z
transitions: []
stream: S-1014
tags: [cli]
touches: [design/experiments/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the-validating-lane.md]
after: [T-4303]
---
# T-4304 Judge each send-back out of the lane by cause against the old board, and each longest wait in review for approval against the lane's limit

## Work

Answer criterion 3 in `## Results`, under a heading of its own, from the same `flai stats --json` run as T-4303 and the stories it names.

- **Send-backs out of the lane.** List each story the lane sent back in the after weeks, from `items[].rework.sent_back`, with its cause, the send-back reason in its Notes, and the job's log. For each, say whether it would have landed under the old board: a `conflict` or a `suite` failure that the old acceptance's `verify_behind_main` (ADR-0303, ADR-0342 §4) would also have caught counts as no; one that only the lane's whole run at main's head caught counts as yes, a defect the old board would have let onto main.
- **Waits in review for approval.** List the longest waits in review in the after weeks, from `waiting.longest[]` with kind `review`, and for each say what it waited on: the operator's or the orchestrator's approval, or a free place in the lane. Say whether the lane's limit, not the approvals, was the constraint, with the hours of each.

Waits for T-4303: it reads that run, and both write `## Results`.

## Done when

- `## Results` lists every send-back out of the lane in the after weeks with its cause and the yes or no, and the longest review waits with what each waited on.
- It says in one sentence whether the limit or the approvals constrained the flow.

## Notes
