---
id: T-4029
type: task
nature: feature
title: Keep the assistant's conversations in flai serve's state folder per project, with their messages, session, and read mark
status: in-progress
parent: S-0953
owner: alex
created: 2026-12-11T19:15:47Z
updated: 2026-12-12T22:58:36Z
transitions:
  - to: ready
    at: 2026-12-12T22:58:36Z
    by: agent-S-0953
  - to: in-progress
    at: 2026-12-12T22:58:36Z
    by: agent-S-0953
stream: S-0953
tags: [cli]
touches: [flai/internal/assistant/store.go, flai/internal/assistant/store_test.go]
after: [T-4027]
---
# T-4029 Keep the assistant's conversations in flai serve's state folder per project, with their messages, session, and read mark

## Work

Write `flai/internal/assistant/store.go`: one file per conversation under `flai serve`'s state folder for the project, with its id, title (from the first message), messages (author, text, time), the harness session it resumes, the time the operator last read it, and whether a turn runs; list newest activity first, append a message, mark read, and delete; each write atomic and under a lock per conversation. Waits for T-4027, whose storage it implements; runs beside T-4028, with no file in common.

## Done when

`store_test.go` covers create, append, list order, read mark, delete, and two writers at once, and `flai test` passes on `flai/internal/assistant`.

## Notes
