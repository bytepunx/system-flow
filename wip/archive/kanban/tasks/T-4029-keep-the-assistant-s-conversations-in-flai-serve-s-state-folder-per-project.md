---
id: T-4029
type: task
nature: feature
title: Keep the assistant's conversations in flai serve's state folder per project, with their messages, session, and read mark
status: done
parent: S-0953
owner: alex
created: 2026-12-11T19:15:47Z
updated: 2026-12-12T23:51:45Z
transitions:
  - to: ready
    at: 2026-12-12T22:58:36Z
    by: agent-S-0953
  - to: in-progress
    at: 2026-12-12T22:58:36Z
    by: agent-S-0953
  - to: done
    at: 2026-12-12T23:51:44Z
    by: agent-S-0953
stream: S-0953
tags: [cli]
touches: [flai/internal/assistant/store.go, flai/internal/assistant/store_test.go, design/workflows/roles/README.md, flai/cmd/serve_harness_test.go, flai/internal/agentimage/status_test.go, flai/internal/config/usedby.go, flai/internal/config/usedby_test.go, flai/internal/hostapi/hostapi_test.go, flai/internal/manifest/manifest_test.go, flai/internal/metrics/testdata/good/design/workflows/roles/assistant.md, flai/internal/statsread/statsread.go, flai/internal/workitem/activity.go, flai/internal/workitem/activity_test.go, template/root/design/workflows/roles/README.md]
after: [T-4027]
usage:
  source: log
  seconds: 3188
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 138
      output: 14997
      cache_read: 2661359
      cache_write: 121108
      cost: 1.5041
---
# T-4029 Keep the assistant's conversations in flai serve's state folder per project, with their messages, session, and read mark

## Work

Write `flai/internal/assistant/store.go`: one file per conversation under `flai serve`'s state folder for the project, with its id, title (from the first message), messages (author, text, time), the harness session it resumes, the time the operator last read it, and whether a turn runs; list newest activity first, append a message, mark read, and delete; each write atomic and under a lock per conversation. Waits for T-4027, whose storage it implements; runs beside T-4028, with no file in common.

## Done when

`store_test.go` covers create, append, list order, read mark, delete, and two writers at once, and `flai test` passes on `flai/internal/assistant`.

## Notes
