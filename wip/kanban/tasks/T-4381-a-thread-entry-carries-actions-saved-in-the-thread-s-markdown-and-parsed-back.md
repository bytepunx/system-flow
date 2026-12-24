---
id: T-4381
type: task
nature: feature
title: A thread entry carries actions, saved in the thread's markdown and parsed back, with old threads still parsing
status: backlog
parent: S-1031
owner: alex
created: 2026-12-23T03:50:17Z
updated: 2026-12-23T03:50:48Z
transitions: []
stream: S-1031
tags: [cli]
touches: [flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/threads/finished.go, flai/internal/threads/finished_test.go]
after: [T-4380]
---
# T-4381 A thread entry carries actions, saved in the thread's markdown and parsed back, with old threads still parsing

## Work

Criterion 2. It waits for T-4380, whose type the entry holds.

- Add the actions to `Entry` (`flai/internal/threads/threads.go`). Write them in `Marshal`/`Save` in the form the ADR decides, such as a fenced block under the entry, and read them in `parseEntries`.
- Let `NewOptions`, `ReplyWith`, `NewByFlai`, and `OpenByFlai` (`finished.go`) take actions for the entry they write.
- Carry them in `View`, which the host API serves.
- A thread file with no actions parses as before. The markdown lint passes on a thread with actions.

## Done when

- Round-trip tests in `threads_test.go` and `finished_test.go`: an entry with actions saves and parses back equal; a thread written before this change parses unchanged.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
