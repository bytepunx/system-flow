---
id: T-4543
type: task
nature: remediation
title: flai serve blocks a story in progress as awaiting the operator while any thread on it awaits the operator, whoever opened it
status: done
parent: S-1067
owner: alex
created: 2026-12-24T17:24:17Z
updated: 2026-12-29T23:38:23Z
transitions:
  - to: ready
    at: 2026-12-29T22:21:34Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-29T22:21:34Z
    by: agent-S-1067
  - to: done
    at: 2026-12-29T23:38:23Z
    by: agent-S-1067
stream: S-1067
tags: [cli]
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go]
after: [T-4570, T-4571, T-4542]
usage:
  source: log
  seconds: 4609
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 282
      output: 41444
      cache_read: 8742838
      cache_write: 365031
      cost: 4.5211
---
# T-4543 flai serve blocks a story in progress as awaiting the operator while any thread on it awaits the operator, whoever opened it

## Work

Criteria 2 and 5, the awaiting status. It waits for T-4570, which decides what the block stops, for T-4571, whose words and reader of the block's reason it uses, and for T-4542, which changes `agents_restart.go` too.

- Widen `blockAsked` (`flai/internal/serve/agents_launch.go`). A story in progress is blocked with `awaiting the operator on TH-nnnn` while any thread on it or its tasks awaits the operator, whoever opened it, not only when its agent ended asking. Release the block, as `unblockAsked` and `releaseAsked` do, once no thread on it awaits the operator. When the thread it names is answered and another still awaits the operator, name the other.
- Keep the story in progress. A block flai serve wrote is its own to release. A block the agent wrote with `flai block` stays the agent's.
- In `flai/internal/serve/agents_restart.go`, the starters that skip a blocked story pass over flai serve's own awaiting block, as T-4570 decides, so that no story loses a start it gets today.
- T-4571 and T-4572 show the reason in `flai board`, `inbox`, the board card, and the story's page.

## Done when

- Tests in `agents_test.go` and `agents_restart_test.go` cover the success path: a thread the orchestrator opened to the operator blocks the story with the reason, and the operator's answer releases it. They also cover the failure paths:
  - a thread that awaits the agent blocks nothing
  - a block the agent wrote is kept when the thread is answered
  - a story not in progress is not blocked
  - of two threads that await the operator, answering one leaves the story blocked on the other
  - an agent that failed while its story awaits the operator is still restarted, and one whose story the operator blocked is not
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045. Its words changed by planner-S-1067, as TH-1673 approved.
