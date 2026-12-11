---
id: T-4036
type: task
nature: feature
title: Tell the dashboard as an assistant turn starts, adds text, and ends
status: backlog
parent: S-0954
owner: alex
created: 2026-12-11T19:16:15Z
updated: 2026-12-11T19:16:24Z
transitions: []
stream: S-0954
tags: [cli]
touches: [flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/notify.go, flai/internal/serve/notify_test.go]
---
# T-4036 Tell the dashboard as an assistant turn starts, adds text, and ends

## Work

In `flai/internal/serve/assistant.go`, send the dashboard a notice through `notify.go` when a turn starts, each time it appends text to the reply (coalesced to at most a few a second), and when it ends, each with the conversation's id and the turn's state. First layer, beside T-4037, with no file in common.

## Done when

Tests cover the three notices and their coalescing with a fake harness, and `flai test` passes on `flai/internal/serve`.

## Notes
