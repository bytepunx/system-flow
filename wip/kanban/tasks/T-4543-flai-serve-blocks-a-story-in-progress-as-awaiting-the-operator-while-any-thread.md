---
id: T-4543
type: task
nature: remediation
title: flai serve blocks a story in progress as awaiting the operator while any thread on it awaits the operator, whoever opened it
status: backlog
parent: S-1067
owner: alex
created: 2026-12-24T17:24:17Z
updated: 2026-12-24T17:24:17Z
transitions: []
stream: S-1067
tags: [cli]
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_test.go]
---
# T-4543 flai serve blocks a story in progress as awaiting the operator while any thread on it awaits the operator, whoever opened it

## Work

Criteria 2 and 5, the awaiting status. It waits for nothing and shares no path with T-4541 or T-4542.

- Widen `blockAsked` (`flai/internal/serve/agents_launch.go`). A story in progress is blocked with `awaiting the operator on TH-nnnn` while any thread on it or its tasks awaits the operator, whoever opened it, not only when its agent ended asking. Release the block, as `unblockAsked` and `releaseAsked` do, once no thread on it awaits the operator.
- Keep the story in progress. A block flai serve wrote is its own to release. A block the agent wrote with `flai block` stays the agent's.
- Check that the board card, the story's page, `flai board`, and `inbox` show the block's reason. Say in the task's Notes where each one reads it.

## Done when

- Tests in `agents_test.go` cover the success path: a thread the orchestrator opened to the operator blocks the story with the reason, and the operator's answer releases it. They also cover the failure paths:
  - a thread that awaits the agent blocks nothing
  - a block the agent wrote is kept when the thread is answered
  - a story not in progress is not blocked
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
