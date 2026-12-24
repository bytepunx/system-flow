---
id: T-4374
type: task
nature: improvement
title: The lane's entry rebase hands a conflict to the merger or the story's agent, and sends the story back only when neither can settle it
status: done
parent: S-1029
owner: alex
created: 2026-12-23T03:38:53Z
updated: 2026-12-23T05:51:33Z
transitions:
  - to: ready
    at: 2026-12-23T05:06:50Z
    by: agent-S-1029
  - to: in-progress
    at: 2026-12-23T05:06:50Z
    by: agent-S-1029
  - to: done
    at: 2026-12-23T05:51:32Z
    by: agent-S-1029
stream: S-1029
tags: [cli]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/cmd/accept.go, flai/cmd/accept_conflict_test.go, flai/cmd/accept_stop.go, flai/cmd/root.go, flai/internal/closeout/closeout.go, flai/internal/hostapi/lane.go, flai/internal/hostapi/lane_test.go, flai/internal/serve/resolvejob.go]
after: [T-4373]
usage:
  source: log
  seconds: 2682
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 816
      output: 91474
      cache_read: 19868221
      cache_write: 723078
      cost: 9.7557
---
# T-4374 The lane's entry rebase hands a conflict to the merger or the story's agent, and sends the story back only when neither can settle it

## Work

Criterion 5. It waits for T-4373, whose agent start for a story in review it reuses, and so, through T-4373, for T-4371's merger path and lane hold.

- In the normal case the story is current by the time the lane pulls it, through T-4370's rebase. The lane's restart rule for a main that moved since stays as it is.
- In `flai/internal/serve/statejob.go`, `runRebase` and `settle` send the story back along the lane's `send-back` on a conflict, with the merge recorded while the merger can run (ADR-0400 §5's lane row). Change it as the ADR from T-4369 decides. While the merger or the story's agent can take the conflict, return the story to review by the workflow's transition with no effect (`laneReturned`, `flai/internal/serve/lane_land.go`), keep its approval, free the lane's room, and hand the conflict on as T-4371 and T-4373 do. Journal it as `lane.returned` with the cause.
- `flai accept --lane`'s own rebase that stops (`flai/cmd/accept.go`) sends the story back today, and the lane reads the send-back (`laneSentBack`). Make it do the same as the state job.
- Keep the send-back only as the fallback, for a conflict neither the merger nor the agent can take.

## Done when

- A `statejob_test.go` test shows a lane entry whose rebase stops: the story returns to review with its approval kept, the merge is recorded or its agent's thread opened, and the lane's room is freed. No send-back, and no thread to the operator.
- A test in `accept_conflict_test.go` or `lane_land_test.go` shows the same for `flai accept --lane`'s own stop.
- A test shows the send-back still happens when neither can take the conflict.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1029.
