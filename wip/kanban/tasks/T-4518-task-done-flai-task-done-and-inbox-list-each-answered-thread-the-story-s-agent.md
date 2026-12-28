---
id: T-4518
type: task
nature: improvement
title: task_done, flai task done, and inbox list each answered thread the story's agent opened, with a line saying to resolve it
status: done
parent: S-1062
owner: alex
created: 2026-12-24T17:18:59Z
updated: 2026-12-28T21:11:08Z
transitions:
  - to: ready
    at: 2026-12-28T20:24:09Z
    by: agent-S-1062
  - to: in-progress
    at: 2026-12-28T20:24:09Z
    by: agent-S-1062
  - to: done
    at: 2026-12-28T21:11:08Z
    by: agent-S-1062
stream: S-1062
tags: [cli]
touches: [flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/inbox_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/task_done.go, flai/cmd/task_done_test.go, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go]
after: [T-4516]
usage:
  source: log
  seconds: 2819
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 439
      output: 34773
      cache_read: 6513770
      cache_write: 377819
      cost: 4.1756
---
# T-4518 task_done, flai task done, and inbox list each answered thread the story's agent opened, with a line saying to resolve it

## Work

Criterion 2. It waits for T-4516, whose list it shows.

- Give the inbox (`flai/internal/inbox/inbox.go`) a list of the threads T-4516 finds for the session's own story, each with its ID, title, the answer's author and time, and the line "resolve it once the answer is carried out".
- Pass it on wherever an inbox is printed: the MCP `task_done` answer (`flai/internal/mcpserver/task.go`), `flai task done` (`flai/internal/taskdone/taskdone.go`, `flai/cmd/task_done.go`), and the MCP `inbox`. Keep `task_done`'s whole answer within 40,000 bytes of JSON (ADR-0179).

## Done when

- Tests cover the success path: an answered thread is listed in each of the three. They also cover the failure paths:
  - a thread the agent wrote on after the answer is not listed
  - a resolved thread is not listed
  - another story's thread is not listed
  - an empty list adds nothing to the answer
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
