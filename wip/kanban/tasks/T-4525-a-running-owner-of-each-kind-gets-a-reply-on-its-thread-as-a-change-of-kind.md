---
id: T-4525
type: task
nature: improvement
title: A running owner of each kind gets a reply on its thread as a change of kind thread
status: backlog
parent: S-1063
owner: alex
created: 2026-12-24T17:20:08Z
updated: 2026-12-28T19:46:46Z
transitions: []
stream: S-1063
tags: [cli]
touches: [flai/internal/inbox/threadevents.go, flai/internal/inbox/threadevents_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go]
after: [T-4521]
---
# T-4525 A running owner of each kind gets a reply on its thread as a change of kind thread

## Work

Criterion 2. It waits for T-4521, whose owner rule the change follows.

- In `flai/internal/inbox/threadevents.go`, make the `thread` change follow T-4521's owner rule: a reply on a thread reaches its owner's `wait_for_events` and `inbox` as a change of kind `thread`. That is the story's agent for a thread on its story, else the opener.
- Change nothing for those it reaches today but where the owner rule differs. Say so in the task's Notes.

## Done when

- Tests in `threadevents_test.go` hold for each kind of owner: the story's agent, the orchestrator, a planner, and a project role. Each gets the change for a reply on its thread. None gets it for its own entry or for a pending recommendation.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
