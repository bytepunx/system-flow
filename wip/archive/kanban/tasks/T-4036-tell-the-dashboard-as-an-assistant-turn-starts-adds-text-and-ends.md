---
id: T-4036
type: task
nature: feature
title: Tell the dashboard as an assistant turn starts, adds text, and ends
status: done
parent: S-0954
owner: alex
created: 2026-12-11T19:16:15Z
updated: 2026-12-13T01:56:17Z
transitions:
  - to: ready
    at: 2026-12-13T01:20:53Z
    by: agent-S-0954
  - to: in-progress
    at: 2026-12-13T01:20:53Z
    by: agent-S-0954
  - to: done
    at: 2026-12-13T01:56:17Z
    by: agent-S-0954
stream: S-0954
tags: [cli]
touches: [flai/internal/serve/assistantwatch.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/serve.go]
usage:
  source: log
  seconds: 2124
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1221
      output: 19206
      cache_read: 2853640
      cache_write: 197068
      cost: 2.0954
---
# T-4036 Tell the dashboard as an assistant turn starts, adds text, and ends

## Work

Write a watch in `flai/internal/serve/assistantwatch.go`, modelled on the job watch in `jobwatch.go` (ADR-0357 §2), that sends the dashboard the notification `assistant` as ADR-0374 §3 says: every second it reads the project's assistant runs in `agents.json` (`AgentState.Assistant`) and the stream-json log of each turn that runs, compares them with its last look, and notifies `{project, conversation, step}` with step `started`, `text` (carrying `text`, the assistant's text blocks the log holds so far, in order, only when that grew), and `ended`. Wire it in `serve.go` beside the job watch, with `r.client.Notify`. A turn started in a shell shows as well as one started in flai serve.

Not `notify.go`, which the planner named: it sends the operator's reminders off the dashboard, not dashboard notices.

## Done when

Tests cover the three steps, a turn seen only ended, text that grows and text that does not, and a log line that is not JSON, with no real harness, and `flai test` passes on `flai/internal/serve`.

## Notes
