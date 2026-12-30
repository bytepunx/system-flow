---
id: T-4688
type: task
nature: improvement
title: Close the story out in the new order, and record its close-outs and reviews with their times beside the Goal's table
status: done
parent: S-1090
owner: alex
created: 2026-12-30T07:50:24Z
updated: 2026-12-30T09:48:11Z
transitions:
  - to: ready
    at: 2026-12-30T09:42:03Z
    by: agent-S-1090
  - to: in-progress
    at: 2026-12-30T09:42:03Z
    by: agent-S-1090
  - to: done
    at: 2026-12-30T09:48:11Z
    by: agent-S-1090
stream: S-1090
tags: [cli]
touches: [wip/agents/S-1090.md]
after: [T-4685, T-4686, T-4687]
usage:
  source: log
  seconds: 368
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 382
      output: 22655
      cache_read: 1913738
      cache_write: 160731
      cost: 1.9547
    - model: claude-sonnet-5-6
      input: 60
      output: 27414
      cache_read: 2171387
      cache_write: 273298
      cost: 1.1746
---
# T-4688 Close the story out in the new order, and record its close-outs and reviews with their times beside the Goal's table

## Work

It waits for every other task, since it closes out the finished branch. It is the tried run that shows a review and a close-out at once.

The agent's own prompt and its verifier's definition may still be those of the flai that started it. Follow this story's conventions instead, and tell the verifier in its prompt what the new definition says.

- Commit everything, ask flai serve for the close-out with the MCP tool `verify`, and note the job's id and the commit. Then launch the verifier in the foreground with that commit and each criterion.
- When the review is back, hold `wait_for_events` until `verified`. Note whether the event was already there, and that `flai guard` let the wait through.
- Fix what both found in one commit, close out again, and have the fix reviewed as the ADR bounds it.
- Record in the narrative's `## Decisions`, with `flai stream state`, one table. For each close-out: job, commit, start, end, verdict. For each verifier run: what it read, start, end, findings. Beside it put the Goal's rows for S-1048, S-1081, and S-1085, and the time the two ran at once.

Commit nothing for this: the narrative is in the main checkout, so the passing close-out stays the run at the branch's head. Close the task with `item_move` to `done`, not `task_done`, whose sync could move the head the reviews cover.

If the first round is run in the old order by mistake, or no review ran beside a close-out, say so. Do not tick the criterion on the two running at once from a run that did not show it.

## Done when

- The narrative holds the table, with times read from flai serve's log and the session, and shows one review and one close-out whose times overlap.
- It says how the agent waited for both, and that no call was refused, or which was.
- A close-out that stopped and a review that found something are in the table too, not only the passing ones.
- The last close-out passed at the branch's head, and the reviews in the table together cover the change at that head.

## Notes
